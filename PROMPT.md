# Session Kickoff & Project Summary Prompts (microvm-fabric)

## 1. Day-1 Kickoff / Resume Prompt (Saturday, December 19, 2026)
> We are resuming `microvm-fabric` (https://github.com/youpwe-dla/microvm-fabric), our 3-node bare-metal Firecracker microVM orchestrator on 3x Dell OptiPlex 7010 Micros (Intel 13th Gen i5 6P+8E, 16GB RAM, 256GB NVMe each) wired to a Spectrum SBE1V1K router (`192.168.1.101-103`, WireGuard mesh `10.200.0.11-13`).
>
> The repo already has two-layer Terraform, zero-touch PXE + Ubuntu Autoinstall Ansible playbooks, a Go control plane with a pull-based GitOps reconciler + BFD bin-packer + `burnin-agent`, Firecracker Unix-socket VMM manager, eBPF `sock_addr`/`tc` programs, a Rust `ublk`/`io_uring` CoW block engine, 4 RFCs, 9 runbooks, 12 unit tests, and green GitHub Actions CI.
>
> Today is Day 1 of Sprint 1 (`docs/sprints/sprint-01/TODO.md`). Let's walk through Phase 1/2 bring-up on `node-01` and verify `pxe-autoinstall.yml`.

## 2. Portfolio & Interview Elevator Pitch
> I built `microvm-fabric` from scratch on 3 bare-metal Dell OptiPlex 7010 Micros (42 cores, 48GB RAM, 768GB NVMe) to replicate a zero-touch cloud compute and observability platform at  cloud spend:
> - **Zero-Touch Provisioning:** ProxyDHCP + Ubuntu Autoinstall + two-layer Terraform/Ansible + automated `fio`/thermal hardware burn-in gates.
> - **Compute & Storage:** Pull-based Go GitOps reconciler + Best-Fit Decreasing bin-packer (isolating Intel P-cores for microVMs and E-cores for host daemons) + Firecracker VMM (`<150ms` snapshots) + Rust `ublk`/`io_uring` Copy-on-Write block storage.
> - **Networking & Observability:** Sidecar-less eBPF `cgroup/connect4` VIP routing over an `MTU 1420` WireGuard mesh + eBPF ring-buffer telemetry into memory-capped VictoriaMetrics and ClickHouse under 512MB RAM.