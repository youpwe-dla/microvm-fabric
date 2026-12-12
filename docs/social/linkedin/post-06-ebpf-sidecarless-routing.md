# Post 06 — Wednesday Night, January 06, 2027
**Attach:** Packet-flow diagram comparing traditional sidecar/iptables hops vs. eBPF `cgroup/connect4` O(1) map lookup.

---

Why pay a per-VM sidecar memory tax or traverse O(N) `iptables` chains when the Linux kernel can rewrite service VIPs before a packet is even constructed?

Tonight I brought up the sidecar-less eBPF data plane across all 3 OptiPlex nodes:
- A `cgroup/connect4` eBPF program (`bpf_sock_addr.c`) intercepts `connect()` syscalls targeting virtual service IPs (`10.96.10.x`) and rewrites destination IP/port in O(1) via a `BPF_MAP_TYPE_HASH` lookup.
- Inter-node traffic traverses an encrypted `wg0` WireGuard mesh with `MTU 1420` aligned across both `wg0` and microVM `tap*` devices to prevent IP fragmentation.
- Measured p99 intra-cluster RPC latency: `[MEASURED_NET_P99_MS]ms`.

Sunday night: `perf` flamegraphs, eBPF ring-buffer sampling, and squeezing VictoriaMetrics + ClickHouse under 512MB RAM.

#eBPF #LinuxKernel #Networking #WireGuard #PerformanceEngineering #SystemsEngineering