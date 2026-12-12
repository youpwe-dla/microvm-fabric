# RB-07: eBPF Ring-Buffer Drops & fabricctl Log Stream Stalls
**Lifecycle Phase:** Observability & Real-Time Streaming

## Symptoms
- `telemetry_ringbuf` dropped-event counter increments under traffic spikes, or `fabricctl logs -f` hangs/disconnects.

## Diagnosis
1. **Vector Agent Health:** Check `journalctl -u vector -n 50` and verify Vector is pinned to E-cores (`12-19`).
2. **Ring-Buffer Saturation:** Inspect `bpf_ringbuf_reserve` failure counters in VictoriaMetrics (`ebpf_ringbuf_drops_total`).
3. **gRPC Stream Health:** Verify `control-plane` gRPC port is reachable over `wg0` (`10.200.0.11`).

## Remediation
1. Increase the eBPF sampling bitmask in `internal/ebpf/bpf_tc_router.c` from `63` (1-in-64 packets) to `255` (1-in-256 packets) during synthetic `wrk` benchmarks so ring-buffer consumers never backpressure packet forwarding.
2. Enable gRPC keepalive pings (`Time: 15s`, `Timeout: 5s`) on `StreamWorkloadLogs` so idle serial consoles do not time out across intermediate NAT/firewall states.