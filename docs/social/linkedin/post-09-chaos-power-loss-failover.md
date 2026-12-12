# Post 09 — Sunday Night, January 17, 2027
**Attach:** Split-screen terminal showing `node-02` heartbeat loss, eBPF VIP map eviction, and `state-db` restoring on `node-03`.

---

Architecture diagrams don't prove resilience—pulling a physical power cord does.

Tonight I ran our live chaos test on `microvm-fabric` while running a continuous `wrk` load test against `order-service-stack` (`edge-gateway` -> `order-api` -> `state-db`):
1. Unplugged `node-02` from the power strip.
2. Within `[MEASURED_DETECT_SEC]s`, the Go control plane detected missed heartbeats and evicted `node-02` backends from `vip_backends_map` across healthy nodes.
3. The BFD scheduler restored `state-db` from its latest NVMe snapshot onto `node-03` in `[MEASURED_FAILOVER_SEC]s`, while BIOS `AC Recovery: Power On` brought `node-02` back into the cluster automatically once power returned.

Wednesday night: final retrospective, full benchmark table, and open-source walkthrough.

#ChaosEngineering #SRE #HighAvailability #DistributedSystems #BareMetal #Firecracker