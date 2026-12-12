# Post 02 — Wednesday Night, December 23, 2026
**Attach:** Screenshot of `systemctl show microvm.slice` + `htop` showing workloads pinned to CPUs 0–11.

---

Consumer hybrid CPUs (like the 13th Gen Intel i5 inside my Dell OptiPlex 7010 Micro cluster) have a hidden trap for bare-metal virtualization: 6 Performance cores (CPUs 0–11) + 8 Efficient cores (CPUs 12–19).

Left to default Linux scheduling, a latency-sensitive Firecracker vCPU thread or `io_uring` storage poller can get migrated onto a lower-clocked E-core while a log shipper hogs a P-core.

Here is how I partitioned the silicon across all 3 nodes via Ansible + `cgroup v2`:
- `ecore-pin.conf` (`CPUAffinity=12-19`): Pins host `systemd` services, WireGuard, Vector, and metrics exporters strictly to E-cores.
- `microvm.slice` (`AllowedCPUs=0-11`, `MemoryHigh=12G`, `MemoryMax=13G`): Reserves P-cores exclusively for Firecracker microVMs and enforces proactive memory reclaim before the Linux OOM-killer can ever touch host daemons on a 16GB machine.
- Best-Fit Decreasing (BFD) scheduler in Go: Scores nodes by `coreClass` (`p-core` vs. `e-core`), RAM slack, NVMe blocks, and replica anti-affinity before placing a workload.

Sunday night: two-layer Terraform state isolation and automated `fio` + thermal hardware burn-in gates.

#LinuxKernel #SystemsEngineering #Virtualization #GoLang #BareMetal #PerformanceEngineering