# Post 05 — Sunday Night, January 03, 2027
**Attach:** Diagram of the Best-Fit Decreasing (BFD) bin-packing algorithm + `control-plane` placement logs.

---

Running a full Kubernetes control plane + etcd + ArgoCD on 16GB bare-metal nodes burns 3–4GB of RAM before a single workload boots.

For `microvm-fabric`, I built a lightweight pull-based GitOps reconciler and a Best-Fit Decreasing (BFD) bin-packing scheduler in Go:
- Polls `deploy/manifests/` every 15s and converges actual Firecracker VMM state against desired YAML state.
- Scores nodes across four constraints: Intel `p-core` vs. `e-core` pools, `cgroup v2` RAM slack, NVMe blocks, and replica anti-affinity so `edge-gateway` instances never co-locate on a single physical host.
- Entire control plane + telemetry stack runs under `[MEASURED_CP_RAM_MB]MB` on `node-01`, leaving >90% of cluster RAM for microVMs.

Wednesday night: ditching `iptables` and per-VM sidecars for eBPF `cgroup/connect4` VIP routing over WireGuard.

#DistributedSystems #GoLang #GitOps #BareMetal #SystemsArchitecture #Infrastructure