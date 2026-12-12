terraform {
  required_version = ">= 1.6.0"
  required_providers {
    wireguard = { source = "OJFord/wireguard", version = "~> 0.4.0" }
    local     = { source = "hashicorp/local", version = "~> 2.5.0" }
  }
}

variable "nodes" {
  type = map(object({
    lan_ip = string
    wg_ip  = string
    role   = string
  }))
  default = {
    node-01 = { lan_ip = "192.168.1.101", wg_ip = "10.200.0.11", role = "control-edge" }
    node-02 = { lan_ip = "192.168.1.102", wg_ip = "10.200.0.12", role = "worker" }
    node-03 = { lan_ip = "192.168.1.103", wg_ip = "10.200.0.13", role = "worker" }
  }
}

resource "wireguard_asymmetric_key" "node_keys" {
  for_each = var.nodes
}

resource "local_file" "ansible_inventory" {
  filename        = "${path.module}/../../ansible/inventory.ini"
  file_permission = "0600"
  content = join("\n", concat(
    ["[microvm_nodes]"],
    [for k, v in var.nodes : "${k} ansible_host=${v.lan_ip} wg_ip=${v.wg_ip} node_role=${v.role} wg_privkey=${wireguard_asymmetric_key.node_keys[k].private_key} wg_pubkey=${wireguard_asymmetric_key.node_keys[k].public_key}"],
    ["", "[microvm_nodes:vars]", "ansible_user=ubuntu", "ansible_python_interpreter=/usr/bin/python3"]
  ))
}
