# Sprint 3 Work Folder (Jan 04 – Jan 11, 2027)
**Focus:** Sidecar-Less eBPF Routing, Envoy Ingress & Low-Memory Telemetry

## Days 17–21 (Mon, Jan 04 – Fri, Jan 08): eBPF VIP Routing & Envoy Edge Ingress
- [ ] Attach `bpf_sock_addr.o` (`cgroup/connect4`) and `bpf_tc_router.o` on all 3 nodes via `internal/ebpf/loader.go`.
- [ ] Populate `vip_backends_map` (`10.96.10.1-3`) and verify cross-node microVM routing over `wg0`.
- [ ] Start Envoy edge proxy on `node-01:8080` using `deploy/envoy/envoy.yaml` routing `/api/` -> `order-api` (`:8081`) and `/` -> `edge-gateway` (`:8080`).
- [ ] Publish LinkedIn **Post 06** (Wed, Jan 06).

## Days 22–25 (Sat, Jan 09 – Mon, Jan 11): Sub-512MB Telemetry & Flamegraph Profiling
- [ ] Run `ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/playbooks/telemetry.yml` to deploy VictoriaMetrics (`10%` RAM cap) + ClickHouse (`300MB` cap) on `node-01` and Vector shippers (pinned to E-cores `12-19`) across all 3 nodes.
- [ ] Capture `perf` + `bpftrace` SVG flamegraphs under `wrk` load into `docs/benchmarks/flamegraphs/`.
- [ ] Publish LinkedIn **Post 07** (Sun, Jan 10).

## Captured Benchmarks
- Intra-cluster VIP p99 latency (`ms`): `[RECORD_HERE]`
- Telemetry stack total RAM on `node-01` (`MB`): `[RECORD_HERE]`