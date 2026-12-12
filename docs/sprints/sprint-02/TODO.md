# Sprint 2 Work Folder (Dec 27, 2026 – Jan 03, 2027)
**Focus:** Go GitOps Reconciler, `node-agent` & Firecracker VMM Lifecycle

## TODO Checklist
- [ ] Apply `deploy/terraform/layer2-workloads` to render `deploy/manifests/demo-stack.yaml`.
- [ ] Run `control-plane` + `internal/reconciler/gitops.go` polling `demo-stack.yaml` every 15s and scheduling via `ScheduleBFD`.
- [ ] Start `cmd/node-agent` on all 3 nodes to boot Firecracker microVMs pinned to P-cores (`0-11`).
- [ ] Benchmark Firecracker full-state snapshot save & restore latency (`target: <150ms`).
- [ ] Publish LinkedIn **Post 03** (Sun, Dec 27), **Post 04** (Wed, Dec 30), and **Post 05** (Sun, Jan 03).

## Captured Benchmarks
- Cold boot to SSH/healthz (`ms`): `[RECORD_HERE]`
- Snapshot restore latency (`ms`): `[RECORD_HERE]`
- Control-plane RAM footprint (`MB`): `[RECORD_HERE]`