# Post 01 — Sunday Night, December 20, 2026
**Attach:** Photo of the 3 stacked Dell OptiPlex 7010 Micros + topology diagram.

---

Over the next 4 weeks, I'm turning 3 Dell OptiPlex 7010 Micros (42 total cores, 48GB RAM, 768GB NVMe) into a bare-metal Firecracker microVM orchestrator from scratch—no Kubernetes, no managed cloud abstractions.

Tonight was Day 1 bring-up, and the goal was zero-touch datacenter provisioning:
1. Seeded 
ode-01 with Ubuntu 24.04 LTS.
2. Stood up dnsmasq in ProxyDHCP + TFTP mode alongside 
ginx serving a Subiquity utoinstall cloud-init payload (so it coexists cleanly with my home router's DHCP leases).
3. Pressed the power buttons on 
ode-02 and 
ode-03 with zero monitors, keyboards, or USB sticks attached—both network-booted, wiped NVMe, imported my SSH keys, and joined an encrypted MTU 1420 WireGuard mesh automatically.

Next up on Wednesday night: isolating Intel 13th Gen P-cores vs. E-cores with systemd cgroup v2 slices so host daemons never steal cycles from Firecracker VMMs.

Code, RFCs, and runbooks are open-source here: https://github.com/youpwe-dla/microvm-fabric

#SystemsEngineering #BareMetal #Firecracker #Linux #Infrastructure #BuildInPublic