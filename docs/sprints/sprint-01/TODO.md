# Sprint 1 Work Folder (Dec 19 – Dec 26, 2026)
**Focus:** Zero-Touch Bare-Metal Bring-Up, Mesh & Hardware Burn-In

## TODO Checklist
- [ ] Configure router static DHCP reservations (`192.168.1.101-103`) and Dell BIOS (`VT-x`, `VT-d`, `AC Recovery: Power On`, `PXE Boot`).
- [ ] Install Ubuntu 24.04.1 LTS on seed node (`node-01`) and apply `deploy/terraform/layer1-cluster`.
- [ ] Run `deploy/ansible/playbooks/pxe-autoinstall.yml` on `node-01` and power on `node-02` & `node-03` hands-free.
- [ ] Run `deploy/ansible/playbooks/site.yml` across all 3 nodes to lock in P-core/E-core pinning and `wg0` mesh (`MTU 1420`).
- [ ] Build binaries (`make build`) and run `sudo /tmp/burnin-agent` on all 3 nodes (`"passed": true`).
- [ ] Publish LinkedIn **Post 01** (Sun, Dec 20) and **Post 02** (Wed, Dec 23).

## Captured Artifacts & Notes
- `node-01` burn-in IOPS / Temp: `[RECORD_HERE]`
- `node-02` burn-in IOPS / Temp: `[RECORD_HERE]`
- `node-03` burn-in IOPS / Temp: `[RECORD_HERE]`