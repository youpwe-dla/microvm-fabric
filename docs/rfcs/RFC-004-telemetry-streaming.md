# RFC-004: Low-Overhead Telemetry Ingestion & Real-Time gRPC Streaming
- **Status:** Accepted (MVP)
- **Summary:** Streams eBPF ring-buffer metrics, Firecracker serial logs, and `ublk` IOPS via Vector into memory-capped VictoriaMetrics and ClickHouse instances on `node-01` (<512MB RAM footprint), exposed via server-streaming gRPC (`fabricctl logs -f`).
