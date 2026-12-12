# RB-02: WireGuard Overlay Mesh & Hardware Burn-In Gate Failures
**Lifecycle Phase:** Cluster Mesh & Node Admission

## Symptoms
- Nodes cannot ping each other over `10.200.0.11-13`.
- `burnin-agent` exits with status `1` (`"passed": false`), blocking the BFD scheduler from placing workloads on the node.

## Diagnosis
1. **WireGuard Handshake:** Run `sudo wg show wg0` on all 3 nodes. Check `latest handshake` and `transfer` counters.
2. **Burn-In Report:** Run `sudo ./bin/burnin-agent` manually and inspect `nvme_rand_iops`, `max_temp_c`, `kvm_available`, and `ublk_loaded`.

## Remediation
1. **Mesh Key Mismatch:** Verify UDP port `51820` is open (`sudo ufw allow 51820/udp`) and re-sync keys from `deploy/terraform/layer1-cluster` via Ansible.
2. **Low NVMe IOPS (`<20,000`):** Ensure `/tmp/burnin.dat` writes to the NVMe root filesystem rather than a `tmpfs` RAM disk or slow USB installer stick, and run `sudo fstrim -av`.
3. **High Thermal Reading (`>=90C`):** Clear dust from the OptiPlex micro heatsink fins and ensure at least 1 inch of rear exhaust clearance.