# Post 08 — Wednesday Night, January 13, 2027
**Attach:** Rust `io_uring` architecture snippet + `fio` IOPS/latency comparison chart.

---

Stateless microVMs are easy; running stateful databases on bare-metal microVMs without blowing through 256GB NVMe drives takes Copy-on-Write block storage.

Tonight I integrated our Rust storage daemon (`ublk-engine`) built on Linux 6.8+ `ublk` and `io_uring`:
- Shares memory-mapped Submission/Completion rings with the kernel to batch async 4KB NVMe reads/writes with minimal context switches.
- Routes writes to per-VM sparse delta extents while keeping golden OS base images strictly read-only—and reuses LBA offsets on hot database block overwrites.
- Pinned to isolated P-core 0 (`sched_setaffinity`), hitting `[MEASURED_UBLK_IOPS]` IOPS at `[MEASURED_UBLK_P99_MS]ms` p99 write latency.

Sunday night: chaos testing—pulling the power plug on `node-02` mid-workload.

#RustLang #LinuxKernel #Storage #io_uring #SystemsProgramming #Databases