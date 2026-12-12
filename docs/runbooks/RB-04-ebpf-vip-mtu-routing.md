# RB-04: eBPF VIP Routing & WireGuard MTU Blackholing
**Lifecycle Phase:** Kernel Data Plane & Service-to-Service Networking

## Symptoms
- Service VIPs (`10.96.10.x`) refuse connections (`Connection refused`) or establish TCP handshakes (`SYN`/`SYN-ACK`) but hang on HTTP/gRPC payloads `>1400` bytes.

## Diagnosis
1. **eBPF Map Inspection:** Dump active kernel VIP entries: `sudo bpftool map dump name vip_backends_map`.
2. **Cgroup Attachment:** Confirm `redirect_vip_connect4` is attached to `/sys/fs/cgroup`: `sudo bpftool cgroup tree`.
3. **Path MTU Check:** Run `ip link show wg0` and `ip -d link show tap0` to check for `1500` vs `1420` mismatches.

## Remediation
1. **MTU Alignment:** Set `MTU 1420` across `wg0` and every microVM `tap*` interface (`sudo ip link set dev tap0 mtu 1420`) so WireGuard's 80-byte encapsulation header fits inside a 1500-byte LAN frame without fragmentation.
2. **Stale Backend Eviction:** Restart `node-agent` (or call `UpsertVIPBackend`) to purge dead microVM TAP IPs from `vip_backends_map`.