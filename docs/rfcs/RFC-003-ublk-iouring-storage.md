# RFC-003: Userspace Copy-on-Write Block Storage via Linux ublk & io_uring
- **Status:** Accepted (MVP)
- **Summary:** Implements a Rust block storage reactor pinned to P-core 0 using Linux `ublk` and `io_uring` asynchronous NVMe I/O with 4KB Copy-on-Write delta extents and Firecracker full-state snapshots (`<150ms` restore).
- **10x / 100x Evolution:** Add async WAL replication across nodes at 10x; transition to disaggregated NVMe-over-TCP storage cells at 100x.
