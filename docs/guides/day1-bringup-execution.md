# Day-1 Execution Guide: Zero-Touch Datacenter Bring-Up
**Target Date:** Saturday, December 19, 2026 (Sprint 1 Kickoff)  
**Hardware:** 3x Dell OptiPlex 7010 Micro (Intel 13th Gen i5 6P+8E, 16GB RAM, 256GB NVMe)

Designed to mimic hands-free datacenter provisioning: only the seed node (`node-01`) uses a USB ISO once; `node-02` and `node-03` boot headless over PXE (`ProxyDHCP` + `TFTP` + HTTP Subiquity `autoinstall`), wipe NVMe automatically, import your GitHub SSH keys, and converge via Terraform + Ansible.

## Phase 1: Physical Wiring & One-Time BIOS Prep (~20 mins)
1. **Rack & Label:** Label chassis `node-01` (Seed + Control + Edge + Telemetry), `node-02` (Worker), and `node-03` (Worker).
2. **Physical Cabling & Spectrum SBE1V1K Router DHCP Reservations (Zero Switch Needed):**
   - Plug **
ode-01** into **Ethernet 2.5G (Port 1)** -> reserve 192.168.1.101 in My Spectrum app
   - Plug **
ode-02** into **Ethernet 1G (Port 2)** -> reserve 192.168.1.102 in My Spectrum app
   - Plug **
ode-03** into **Ethernet 1G (Port 3)** -> reserve 192.168.1.103 in My Spectrum app
   - `node-01` -> `192.168.1.101`
   - `node-02` -> `192.168.1.102`
   - `node-03` -> `192.168.1.103`
3. **BIOS Settings (Set Once, Then Disconnect Monitor/Keyboard Forever):**
   - **Virtualization Support -> Intel Virtualization Technology & VT for Direct I/O:** `Enabled`
   - **Power Management -> AC Recovery:** `Power On`
   - **Boot Sequence:** USB first on `node-01`; **PXE / Network Boot** first on `node-02` and `node-03`.

## Phase 2: Seed Node (`node-01`) & Zero-Touch PXE Provisioning (`node-02`, `node-03`) (~25 mins)
1. **Bootstrap `node-01` (Seed Server):** Install Ubuntu 24.04.1 LTS Server via USB with OpenSSH enabled and `gh:youpwe-dla` SSH keys imported.
2. **Stand Up ProxyDHCP + HTTP Autoinstall Server on `node-01`:**
   ```bash
   git clone https://github.com ~/microvm-fabric
   cd ~/microvm-fabric
   terraform -chdir=deploy/terraform/layer1-cluster init
   terraform -chdir=deploy/terraform/layer1-cluster apply -auto-approve
   ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/playbooks/pxe-autoinstall.yml
   ```
3. **Hands-Free Power-On of `node-02` & `node-03`:** Press the power buttons on `node-02` and `node-03` with **no monitor, keyboard, or USB drives attached**. Both nodes network-boot from `node-01`, run unattended Ubuntu 24.04 NVMe installation, import your SSH key, and reboot into SSH-ready state (~6 minutes).

## Phase 3: Immutable Cluster Convergence & Hardware Burn-In Gate (~15 mins)
1. **Converge Kernel Modules, P-Core/E-Core Pinning, & WireGuard Mesh Across All 3 Nodes:**
   ```bash
   ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/playbooks/site.yml
   ```
2. **Build Go/Rust/eBPF Binaries & Run Automated Hardware Burn-In Gate:**
   ```bash
   make build
   for ip in 10.200.0.11 10.200.0.12 10.200.0.13; do
     scp bin/burnin-agent ubuntu@\$ip:/tmp/burnin-agent
     ssh ubuntu@\$ip "sudo /tmp/burnin-agent"
   done
   ```