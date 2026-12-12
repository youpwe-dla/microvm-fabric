# RFC-002: Sidecar-Less eBPF Routing over WireGuard Mesh
- **Status:** Accepted (MVP)
- **Summary:** Uses `cgroup/connect4` (`bpf_sock_addr`) and `tc` eBPF programs to translate service VIPs (`10.96.0.0/16`) directly into microVM TAP endpoints over an encrypted `wg0` mesh (`MTU 1420`), eliminating `iptables` chain growth and per-VM Envoy sidecars.
- **Error Boundaries & Monitoring:** `BPF_MAP_TYPE_RINGBUF` samples packet metadata into Vector/VictoriaMetrics; fallback health checks evict stale VIP map entries within 5s.
