# RB-05: ublk / io_uring Storage Tail Latency & NVMe Throttling
**Lifecycle Phase:** Userspace Block Storage

## Symptoms
- `state-db` Postgres p99 write latency exceeds `5ms` or `ublk list` shows stalled I/O queues.

## Diagnosis
1. **Capture CPU Flamegraph:** Profile the Rust storage reactor for 10 seconds with `sudo perf record -F 99 -g -p $(pidof ublk-engine) -- sleep 10` and render an SVG to `docs/benchmarks/flamegraphs/ublk-hotpath.svg`.
2. **Core Affinity Check:** Run `taskset -pc $(pidof ublk-engine)` to verify the reactor has not drifted onto Intel E-cores (`12-19`).
3. **CoW Delta Fragmentation:** Check delta file size (`ls -lh /var/lib/microvm/deltas/`) and NVMe temperature (`sudo nvme smart-log /dev/nvme0n1`).

## Remediation
1. Re-pin `ublk-engine` to isolated P-core `0`: `sudo taskset -pc 0 $(pidof ublk-engine)`.
2. Compact oversized CoW delta files by taking a clean Firecracker snapshot, merging delta blocks into a new base image offline, and rotating the delta extent.