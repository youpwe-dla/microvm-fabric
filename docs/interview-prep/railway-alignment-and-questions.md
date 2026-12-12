# Railway Systems & Platform Engineering Interview Prep (`microvm-fabric`)

This document maps the 33-day `microvm-fabric` build (Dec 19, 2026 – Jan 20, 2027) directly to Railway's four Senior Infrastructure Engineer postings (**Compute**, **Observability**, **Baremetal Orchestration**, and **Platform**).

## 1. Role-to-Codebase Alignment Matrix

| Railway Role | Core JD Requirement | `microvm-fabric` Implementation |
|---|---|---|
| **Compute** | eBPF routing, `ublk`/`io_uring`, Firecracker VMM, `perf` flamegraphs, RFCs | `internal/ebpf/`, `storage-engine/src/main.rs`, `internal/firecracker/vmm.go`, `RFC-002`, `RFC-003` |
| **Observability** | High-throughput ingestion, real-time log streaming, low-RAM collectors | `bpf_tc_router.c` (`BPF_MAP_TYPE_RINGBUF`), memory-capped VictoriaMetrics + ClickHouse, `RFC-004` |
| **Baremetal Orchestration** | Hands-free PXE provisioning, hardware burn-in gates, bin-packing scheduler | `deploy/ansible/playbooks/pxe-autoinstall.yml`, `cmd/burnin-agent/`, `internal/scheduler/bfd.go` |
| **Platform** | Linux `cgroups v2` primitives, home-lab datacenter, runbooks, build-vs-buy | `site.yml` (`microvm.slice` P-core/E-core isolation), `docs/runbooks/RB-01`–`RB-09`, `internal/reconciler/` |

## 2. High-Signal Interview Questions & Answers

### Q1: Design a bare-metal workload orchestrator without Kubernetes. Walk through manifest-to-boot and node failure recovery.
- **Loop:** `deploy/manifests/demo-stack.yaml` -> level-triggered `reconciler.RunLoop` (15s poll) -> `scheduler.ScheduleBFD` (burn-in gate + P-core/E-core isolation + anti-affinity) -> `POST /v1/vms/launch` over WireGuard (`10.200.0.11-13`) -> `node-agent` -> Firecracker Unix socket (`StartMicroVM`).
- **Why Level-Triggered:** Automatically heals transient network/node drops on the next tick without lost webhook events, while using `<50MB` RAM vs. `3-4GB` for K3s/etcd/ArgoCD on 16GB hosts.
- **Failover (`RB-08`):** Heartbeat timeout evicts dead backend IPs from `vip_backends_map` and reschedules stateful microVMs from NVMe snapshots (`<150ms` restore).

### Q2: Why `cgroup/connect4` eBPF instead of Envoy sidecars or `iptables`?
- Intercepts `connect()` syscalls before packet construction and translates VIPs (`10.96.10.x`) in O(1) via `BPF_MAP_TYPE_HASH`, eliminating proxy hops, conntrack lock contention, and per-VM sidecar memory overhead.
- **Gotcha Solved (`RB-04`):** Aligned `MTU 1420` across both `wg0` and `tap*` devices to account for WireGuard's 80-byte ChaCha20-Poly1305 header inside a 1500-byte LAN frame.

### Q3: How do you isolate noisy neighbors on Intel 13th Gen hybrid CPUs and 16GB RAM hosts?
- **CPU:** Host daemons pinned to **E-cores (`12-19`)** via `CPUAffinity`; Firecracker VMMs and Rust `io_uring` reactor pinned to **P-cores (`0-11`)**.
- **Memory:** `microvm.slice` enforces `MemoryHigh=12G` (proactive reclaim) and `MemoryMax=13G` (hard ceiling), reserving 3GB for the host kernel and eBPF maps so the OOM-killer never terminates `node-agent` (`RB-06`).

### Q4: How do you stream telemetry and logs without saturating a 16GB bare-metal host?
- `bpf_tc_router.c` samples 1-in-64 packets into a lockless `BPF_MAP_TYPE_RINGBUF` (avoiding per-CPU `PERF_EVENT_ARRAY` memory duplication).
- Vector runs on E-cores and ships into VictoriaMetrics (`--memory.allowedPercent=10`) and ClickHouse (`300MB` cap) under a `512MB` total footprint (`RFC-004`).

### Q5: Why build a Rust `ublk` + `io_uring` Copy-on-Write block layer?
- `io_uring` shares ring buffers with the Linux kernel to batch async 4K NVMe I/O with minimal context switches, while `CowBlockStore` keeps golden OS images read-only and reuses LBA delta offsets on repeated database block overwrites (`storage-engine/src/main.rs`).