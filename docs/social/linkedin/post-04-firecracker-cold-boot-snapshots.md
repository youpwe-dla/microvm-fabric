# Post 04 — Wednesday Night, December 30, 2026
**Attach:** Terminal recording / screenshot of Firecracker cold boot + snapshot restore latency.

---

Containers share a host kernel; microVMs give every tenant workload its own minimal Linux kernel and stripped-down VirtIO device model without QEMU's multi-million-line attack surface.

Tonight I wired up the Firecracker VMM manager in Go over local Unix domain sockets:
- Boots headless microVMs pinned strictly to isolated Intel P-cores (`taskset -c 0-11`).
- Implements two-step full-state snapshots: pauses vCPU execution (`PUT /vm {"state":"Paused"}`) to quiesce VirtIO queues cleanly before serializing guest physical memory and device state (`PUT /snapshot/create`).
- Measured cold-to-warm snapshot restore time: `[MEASURED_RESTORE_MS]ms` — fast enough for scale-to-zero APIs and rapid stateful failover across nodes.

Sunday night: why I skipped Kubernetes + ArgoCD on 16GB bare-metal hosts and wrote a pull-based Go GitOps reconciler + BFD bin-packer.

#Firecracker #Virtualization #GoLang #CloudInfrastructure #SystemsEngineering #Linux