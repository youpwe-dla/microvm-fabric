# Post 03 — Sunday Night, December 27, 2026
**Attach:** Terminal screenshot of `burnin-agent` JSON output + `terraform apply` plan.

---

In bare-metal infrastructure, treating cluster identity and application workloads in the same Terraform state file is a blast-radius trap: one bad `terraform destroy` on an app stack can rotate node keys and sever your overlay mesh.

Tonight I locked in two-layer IaC and automated hardware admission on my 3-node Dell OptiPlex microVM cluster:
1. `layer1-cluster`: Generates Curve25519 WireGuard keypairs, allocates static overlay IPs (`10.200.0.11-13`), and renders Ansible's `inventory.ini` with `0600` permissions.
2. `layer2-workloads`: Declares service replicas, vCPU/RAM quotas, and VIPs into YAML manifests watched by the control plane.
3. `burnin-agent` (Go): Before the scheduler ever places a microVM on a freshly booted node, it validates `/dev/kvm`, `/dev/ublk-control`, runs a 4K `io_uring` random-read `fio` check (`[MEASURED_IOPS]` IOPS), and verifies thermal headroom (`[MEASURED_TEMP_C]C`).

Wednesday night: booting Firecracker microVMs from Go and measuring sub-150ms full-memory snapshot restores.

#Terraform #Ansible #BareMetal #InfrastructureAsCode #SystemsEngineering #GoLang