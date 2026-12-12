# Sprint 3 Work Folder (Jan 04 – Jan 11, 2027)
**Focus:** Sidecar-Less eBPF Routing, Envoy Ingress & Low-Memory Telemetry

## TODO Checklist
- [ ] Attach `bpf_sock_addr.o` (`cgroup/connect4`) and `bpf_tc_router.o` on all 3 nodes via `internal/ebpf/loader.go`.
- [ ] Populate `vip_backends_map` (`10.96.10.1-3`) and verify cross-node microVM routing over `wg0`.
- [ ] Deploy memory-capped VictoriaMetrics (`10%` RAM) + ClickHouse (`300MB` cap) + Vector on `node-01`.
- [ ] Capture `perf` + `bpftrace` SVG flamegraphs under `wrk` load into `docs/benchmarks/flamegraphs/`.
- [ ] Publish LinkedIn **Post 06** (Wed, Jan 06) and **Post 07** (Sun, Jan 10).

## Captured Benchmarks
- Intra-cluster VIP p99 latency (`ms`): `[RECORD_HERE]`
- Telemetry stack total RAM on `node-01` (`MB`): `[RECORD_HERE]`