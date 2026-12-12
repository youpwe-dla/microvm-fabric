# Operational Runbooks (`microvm-fabric`)

End-to-end troubleshooting and maintenance playbooks covering bare-metal lab bring-up, provisioning, kernel networking, userspace storage, telemetry, node failover, and cross-platform CI/build tooling across the 3-node Dell OptiPlex 7010 Micro cluster.

| ID | Lifecycle Phase | Title | Primary Symptom |
|---|---|---|---|
| **RB-01** | Lab Setup & Provisioning | [Bare-Metal BIOS, PXE Netboot & Ansible Failures](RB-01-lab-provisioning-pxe-ansible.md) | Node fails to PXE boot, SSH unreachable, or `/dev/kvm` missing |
| **RB-02** | Mesh & Control Plane | [WireGuard Overlay Mesh & Burn-In Gate Failures](RB-02-wireguard-mesh-burnin.md) | `wg0` handshake missing or `burnin-agent` marks node `NOT_READY` |
| **RB-03** | Hypervisor & Runtime | [Firecracker Jailer, TAP Device & Snapshot Failures](RB-03-firecracker-vmm-lifecycle.md) | MicroVM fails to start or `<150ms` snapshot restore errors |
| **RB-04** | Kernel Data Plane | [eBPF VIP Routing & WireGuard MTU Blackholing](RB-04-ebpf-vip-mtu-routing.md) | Service VIP `10.96.10.x` connects but stalls on large payloads |
| **RB-05** | Userspace Storage | [`ublk` / `io_uring` Tail Latency & NVMe Throttling](RB-05-ublk-storage-latency.md) | `state-db` p99 disk latency `>5ms` or `ublk` queue stall |
| **RB-06** | Memory & Resource Limits | [16GB Host RAM Pressure & `cgroup v2` OOM Prevention](RB-06-16gb-memory-oom-guardrails.md) | `Memory cgroup out of memory` in `dmesg` or telemetry restart |
| **RB-07** | Observability & Streams | [eBPF Ring-Buffer Drops & `fabricctl` Log Stream Stalls](RB-07-telemetry-ringbuf-streams.md) | Missing metrics in VictoriaMetrics or `fabricctl logs -f` disconnects |
| **RB-08** | Failover & Maintenance | [Node Power-Loss Failover, Draining & Kernel Upgrades](RB-08-node-failover-maintenance.md) | OptiPlex host offline or rolling maintenance without downtime |
| **RB-09** | Tooling, Source Control & CI | [Miscellaneous Build, Cross-Platform & CI Failures](RB-09-miscellaneous-build-tooling.md) | UTF-8 BOMs, `clang -target bpf` headers, `go.mod` syntax, or `cgo` errors |