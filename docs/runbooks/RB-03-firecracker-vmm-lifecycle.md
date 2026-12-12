# RB-03: Firecracker Jailer, TAP Device & Snapshot Failures
**Lifecycle Phase:** MicroVM Runtime & Execution

## Symptoms
- `node-agent` logs `firecracker /actions returned status 400` or `Device or resource busy` when creating `tap*` interfaces.
- Snapshot restore exceeds `150ms` or fails with `Invalid snapshot`.

## Diagnosis
1. **Stale Sockets & TAPs:** Check leftover Unix sockets (`ls -l /run/microvm/*.sock`) and orphaned network devices (`ip tuntap show`).
2. **CPU Pinning:** Verify Firecracker processes are bound to P-cores (`0-11`): `taskset -pc $(pgrep firecracker)`.
3. **Kernel/Rootfs Compatibility:** Confirm the guest `vmlinux` uncompressed ELF matches the host architecture (`x86_64`) and the rootfs image is not already mounted read-write by another VM.

## Remediation
1. Clean up leaked resources from crashed VMs via `sudo rm -f /run/microvm/<vm-id>.sock` and `sudo ip link del tap-<vm-id>`.
2. For snapshot failures, ensure `CreateSnapshot` pauses the vCPU (`PUT /vm {"state":"Paused"}`) before writing `vm.state` and `vm.mem`, and verify the destination node has identical vCPU count and memory size.