# Post 10 — Wednesday Night, January 20, 2027
**Attach:** Full architecture diagram + final benchmark summary card + GitHub repo link.

---

33 days ago, I started with 3 Dell OptiPlex 7010 Micros on a desk and a goal: build a bare-metal microVM orchestrator from first principles—zero cloud spend, zero Kubernetes bloat.

Today microvm-fabric is wrapped, benchmarked, and open-sourced:
- **Zero-Touch Provisioning:** ProxyDHCP + Ubuntu Autoinstall + two-layer Terraform/Ansible + automated io/thermal burn-in gates.
- **Compute & Storage:** Go BFD bin-packer + Firecracker VMM ([MEASURED_RESTORE_MS]ms snapshot restore) + Rust ublk/io_uring CoW block storage ([MEASURED_UBLK_IOPS] IOPS).
- **Kernel Networking & Telemetry:** Sidecar-less eBPF sock_addr/	c VIP routing over WireGuard + VictoriaMetrics/ClickHouse streaming under 512MB RAM.
- **Engineering Rigor:** 4 RFCs, 10 -race unit tests, and 9 end-to-end operational runbooks.

Explore the code, RFCs, flamegraphs, and runbooks here: https://github.com/youpwe-dla/microvm-fabric

#SystemsEngineering #BareMetal #Firecracker #eBPF #RustLang #GoLang #OpenSource