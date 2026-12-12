# RB-06: 16GB Host RAM Pressure & cgroup v2 OOM Prevention
**Lifecycle Phase:** Resource Governance & Stability

## Symptoms
- Kernel `dmesg -T` reports `Memory cgroup out of memory: Killed process ... (firecracker)` or VictoriaMetrics/ClickHouse restarts on `node-01`.

## Diagnosis
1. **Check Slice Consumption:** `cat /sys/fs/cgroup/microvm.slice/memory.current` and `cat /sys/fs/cgroup/microvm.slice/memory.events`.
2. **Inspect Telemetry Footprint (`node-01`):** `systemctl status victoriametrics clickhouse-server` and `ps aux --sort=-%mem | head -n 10`.

## Remediation
1. Verify `/etc/systemd/system/microvm.slice` enforces `MemoryHigh=12G` and `MemoryMax=13G` so 3GB remains strictly reserved for host kernel, eBPF maps, and Envoy.
2. Confirm ClickHouse `max_server_memory_usage` is capped at `314572800` (300MB) and VictoriaMetrics uses `--memory.allowedPercent=10` with `--retentionPeriod=3d`.
3. Rebalance microVMs across `node-02` and `node-03` via the BFD scheduler if `node-01` control-plane overhead leaves `<11GB` for guest VMs.