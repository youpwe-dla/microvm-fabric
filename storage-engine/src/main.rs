use io_uring::{opcode, types, IoUring};
use std::collections::HashMap;
use std::fs::{File, OpenOptions};
use std::os::unix::io::AsRawFd;
use std::path::Path;

const BLOCK_SIZE: usize = 4096;
const RING_ENTRIES: u32 = 128;

pub struct CowBlockStore {
    base_file: File,
    delta_file: File,
    cow_map: HashMap<u64, u64>,
    next_delta_offset: u64,
    ring: IoUring,
}

impl CowBlockStore {
    pub fn open(base_path: &Path, delta_path: &Path) -> std::io::Result<Self> {
        let base_file = OpenOptions::new().read(true).open(base_path)?;
        let delta_file = OpenOptions::new()
            .read(true)
            .write(true)
            .create(true)
            .truncate(false)
            .open(delta_path)?;

        let ring = IoUring::new(RING_ENTRIES)?;
        Ok(Self {
            base_file,
            delta_file,
            cow_map: HashMap::new(),
            next_delta_offset: 0,
            ring,
        })
    }

    pub fn read_block(&mut self, lba: u64, buf: &mut [u8; BLOCK_SIZE]) -> std::io::Result<()> {
        let (fd, offset) = match self.cow_map.get(&lba) {
            Some(&delta_off) => (types::Fd(self.delta_file.as_raw_fd()), delta_off),
            None => (types::Fd(self.base_file.as_raw_fd()), lba * BLOCK_SIZE as u64),
        };

        let read_e = opcode::Read::new(fd, buf.as_mut_ptr(), BLOCK_SIZE as u32)
            .offset(offset)
            .build()
            .user_data(lba);

        unsafe {
            self.ring.submission().push(&read_e).map_err(|_| {
                std::io::Error::new(std::io::ErrorKind::Other, "io_uring SQ full")
            })?;
        }
        self.ring.submit_and_wait(1)?;

        if let Some(cqe) = self.ring.completion().next() {
            if cqe.result() < 0 {
                return Err(std::io::Error::from_raw_os_error(-cqe.result()));
            }
        }
        Ok(())
    }

    pub fn write_block_cow(&mut self, lba: u64, buf: &[u8; BLOCK_SIZE]) -> std::io::Result<()> {
        let target_offset = *self.cow_map.entry(lba).or_insert_with(|| {
            let off = self.next_delta_offset;
            self.next_delta_offset += BLOCK_SIZE as u64;
            off
        });

        let write_e = opcode::Write::new(
            types::Fd(self.delta_file.as_raw_fd()),
            buf.as_ptr(),
            BLOCK_SIZE as u32,
        )
        .offset(target_offset)
        .build()
        .user_data(lba);

        unsafe {
            self.ring.submission().push(&write_e).map_err(|_| {
                std::io::Error::new(std::io::ErrorKind::Other, "io_uring SQ full")
            })?;
        }
        self.ring.submit_and_wait(1)?;

        if let Some(cqe) = self.ring.completion().next() {
            if cqe.result() < 0 {
                return Err(std::io::Error::from_raw_os_error(-cqe.result()));
            }
        }
        Ok(())
    }
}

fn pin_to_pcore(core_id: usize) {
    unsafe {
        let mut set: libc::cpu_set_t = std::mem::zeroed();
        libc::CPU_SET(core_id, &mut set);
        libc::sched_setaffinity(0, std::mem::size_of::<libc::cpu_set_t>(), &set);
    }
}

fn main() {
    pin_to_pcore(0);
    let ublk_ctrl_present = Path::new("/dev/ublk-control").exists();
    println!(
        "ublk-engine reactor online (pinned=P-core-0, /dev/ublk-control={})",
        ublk_ctrl_present
    );
}
