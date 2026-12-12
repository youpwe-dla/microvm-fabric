# microvm-fabric

[![microvm-fabric CI](https://github.com)](https://github.com)

3-node bare-metal Firecracker microVM orchestrator with eBPF sidecar-less routing, WireGuard L3 mesh, and Rust `io_uring`/`ublk` userspace block storage on Intel 13th Gen hybrid hosts (Dell OptiPlex 7010 Micro).

## Architecture & Engineering Documentation
- **RFCs / ERDs:** [`docs/rfcs/`](docs/rfcs/) (`RFC-001` Orchestration & BFD Bin-Packing, `RFC-002` eBPF Sidecar-Less Routing, `RFC-003` Rust `ublk`/`io_uring` Storage, `RFC-004` Telemetry Streaming)
- **Testing & Verification:** [`docs/testing/unit-test-strategy.md`](docs/testing/unit-test-strategy.md) — Failure-mode justification for all 10 Go (`-race`) and Rust unit tests
- **Operational Runbooks:** [`docs/runbooks/`](docs/runbooks/) (`RB-01` KVM/Jailer, `RB-02` eBPF/WireGuard MTU, `RB-03` `ublk` Tail Latency, `RB-04` 16GB OOM Guardrails)
