# RB-01: Bare-Metal BIOS, PXE Netboot & Ansible Provisioning Failures
**Lifecycle Phase:** Lab Setup & Day-1 Bring-Up

## Symptoms
- New OptiPlex node fails to boot over Ethernet (`PXE-E53: No boot filename received`).
- `ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/playbooks/site.yml` fails with `UNREACHABLE` or `modprobe: FATAL: Module kvm_intel not found`.

## Diagnosis
1. **LAN & DHCP Reservation:** Verify physical link LEDs on the OptiPlex NIC and confirm router DHCP leases match `192.168.1.101-103` (`ping -c 3 192.168.1.102`).
2. **Hardware Virtualization:** Run `lscpu | grep -i virtualization` and `ls -l /dev/kvm`. If missing, Intel VT-x/VT-d is disabled in firmware.
3. **PXE TFTP/HTTP Server (`node-01`):** Check `systemctl status dnsmasq` and verify `/srv/tftp/pxelinux.cfg/default` points to the Ubuntu 24.04 kernel/initrd.

## Remediation
1. Connect monitor/keyboard once, reboot, and press `F2` to enter Dell BIOS:
   - Enable **Intel Virtualization Technology** and **VT for Direct I/O**.
   - Set **AC Recovery** to **Power On**.
   - Enable **PXE Boot** on the onboard NIC.
2. Re-run Layer 1 Terraform (`terraform apply`) to regenerate `inventory.ini` if IPs changed, then re-run `ansible-playbook`.