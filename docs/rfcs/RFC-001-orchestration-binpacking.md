# RFC-001: Bare-Metal Control Plane, Burn-In & BFD Bin-Packing Scheduler
- **Status:** Accepted (MVP)
- **Target Hardware:** 3x Dell OptiPlex 7010 Micro (Intel 13th Gen i5 6P+8E, 16GB RAM, 256GB NVMe)
- **Summary:** Replaces heavy Kubernetes/ArgoCD control planes with a single Go gRPC control plane, pull-based GitOps reconciler, automated hardware burn-in gate (`fio` + KVM + thermal check), and Best-Fit Decreasing (BFD) bin-packer respecting Intel P-core vs. E-core boundaries.
- **10x / 100x Evolution:** Shard state into cell-based Raft groups at 50+ nodes; move from static manifests to event-driven gRPC scheduling queues at 500+ nodes.
