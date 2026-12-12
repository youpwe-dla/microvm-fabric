# RB-08: Node Power-Loss Failover, Draining & Rolling Kernel Upgrades
**Lifecycle Phase:** Ongoing Operations, Chaos Testing & Maintenance

## Symptoms
- An OptiPlex node loses power (or is unplugged during chaos testing), or a host requires an Ubuntu kernel/security update without dropping `order-service-stack` availability.

## Diagnosis
1. **Heartbeat & Lease Expiry:** Check `control-plane` logs for `node heartbeat missed > 10s` and inspect active microVM placements.
2. **Snapshot Freshness:** Verify the latest periodic Firecracker snapshot (`vm.state` + `vm.mem`) and CoW delta image exist on surviving nodes (`node-02` / `node-03`).

## Remediation
1. **Unplanned Node Failure (Failover):**
   - `control-plane` marks the dead node `UNHEALTHY`, evicts its backend IPs from `vip_backends_map` across healthy nodes, and invokes `ScheduleBFD` to restore stateful microVMs (`state-db`) from the latest snapshot on a surviving node.
2. **Planned Maintenance (Zero-Downtime Drain):**
   - Set `BurnInPassed = false` (drain flag) on the target node so no new microVMs are scheduled onto it.
   - Snapshot and migrate running microVMs to sibling nodes, update Envoy/eBPF VIP maps, apply `apt upgrade && reboot`, and run `./bin/burnin-agent` before re-enabling scheduling.