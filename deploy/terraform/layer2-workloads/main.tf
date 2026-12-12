variable "stack_name" {
  type    = string
  default = "order-service-stack"
}

resource "local_file" "workload_manifest" {
  filename = "${path.module}/../../manifests/demo-stack.yaml"
  content  = <<-EOT
    apiVersion: fabric.youpwe.io/v1alpha1
    kind: MicroVMDeployment
    metadata:
      name: ${var.stack_name}
    spec:
      gitopsPollInterval: 15s
      services:
        - name: edge-gateway
          replicas: 2
          vcpu: 1
          memoryMB: 256
          nvmeGB: 5
          coreClass: p-core
          vip: 10.96.10.1:8080
        - name: state-db
          replicas: 1
          vcpu: 2
          memoryMB: 2048
          nvmeGB: 20
          coreClass: p-core
          vip: 10.96.10.3:5432
  EOT
}
