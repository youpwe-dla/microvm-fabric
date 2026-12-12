# Post 07 — Sunday Night, January 10, 2027
**Attach:** Before/after `perf` CPU flamegraph SVG + `fabricctl logs -f` live terminal stream.

---

You can't optimize what you don't measure at the syscall and packet level.

This weekend I wired up low-overhead observability across the cluster and profiled the data path with `perf` and `bpftrace`:
- `BPF_MAP_TYPE_RINGBUF`: Our `tc` eBPF ingress hook samples 1-in-64 packets into a lockless ring buffer without duplicating memory per CPU.
- Sub-512MB Telemetry Stack: Vector (pinned to E-cores) ships metrics and Firecracker serial logs into memory-capped VictoriaMetrics (`10%` RAM limit) and ClickHouse (`300MB` max) on `node-01`, exposed via server-streaming gRPC (`fabricctl logs -f`).
- Flamegraph bottleneck caught: `[DESCRIBE_BOTTLENECK_FOUND]` — cutting CPU overhead by `[MEASURED_CPU_DROP_PCT]%`.

Wednesday night: writing a Copy-on-Write userspace block device in Rust using Linux `ublk` and `io_uring`.

#Observability #eBPF #Flamegraphs #ClickHouse #PerformanceEngineering #Linux