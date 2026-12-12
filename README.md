# microvm-fabric

[![microvm-fabric CI](https://github.com/youpwe-dla/microvm-fabric/actions/workflows/ci.yml/badge.svg)](https://github.com/youpwe-dla/microvm-fabric/actions/workflows/ci.yml)

3-node bare-metal Firecracker microVM orchestrator with eBPF sidecar-less routing, WireGuard L3 mesh, and Rust `io_uring`/`ublk` userspace block storage on Intel 13th Gen hybrid hosts (Dell OptiPlex 7010 Micro).

## Architecture & Engineering Documentation
- **RFCs / ERDs:** [`docs/rfcs/`](docs/rfcs/) (`RFC-001` Orchestration & BFD Bin-Packing, `RFC-002` eBPF Sidecar-Less Routing, `RFC-003` Rust `ublk`/`io_uring` Storage, `RFC-004` Telemetry Streaming)
- **Testing & Verification:** [`docs/testing/unit-test-strategy.md`](docs/testing/unit-test-strategy.md) — Failure-mode justification for all 12 Go (`-race`) and Rust unit tests
- **Operational Runbooks:** [`docs/runbooks/`](docs/runbooks/) (`RB-01` Lab/PXE/Ansible, `RB-02` WireGuard/Burn-In, `RB-03` Firecracker VMM, `RB-04` eBPF/MTU, `RB-05` `ublk` Storage, `RB-06` 16GB OOM Guardrails, `RB-07` Telemetry/Ringbuf, `RB-08` Failover & Maintenance, `RB-09` Build/Tooling/CI)
- **Build-in-Public Schedule:** [`docs/social/linkedin/`](docs/social/linkedin/) — 10-post Sunday/Wednesday night LinkedIn series (Dec 20 – Jan 20)
- **Sprint Work Folders & TODOs:** [`docs/sprints/`](docs/sprints/) — Per-sprint checklists & benchmark capture logs (`sprint-01` through `sprint-04`)
- **Interview & Architecture Prep:** [`docs/interview-prep/railway-alignment-and-questions.md`](docs/interview-prep/railway-alignment-and-questions.md) — Role mapping, milestone narrative, and deep-dive Q&A
