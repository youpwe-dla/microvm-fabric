package reconciler

import (
"os"
"path/filepath"
"testing"
)

func TestParseManifest(t *testing.T) {
yamlContent := `
apiVersion: fabric.youpwe.io/v1alpha1
kind: MicroVMDeployment
spec:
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
`
tmp := filepath.Join(t.TempDir(), "demo-stack.yaml")
if err := os.WriteFile(tmp, []byte(yamlContent), 0600); err != nil {
t.Fatal(err)
}

svcs, err := ParseManifest(tmp)
if err != nil {
t.Fatalf("ParseManifest failed: %v", err)
}
if len(svcs) != 2 || svcs[0].Name != "edge-gateway" || svcs[1].MemoryMB != 2048 {
t.Fatalf("unexpected parsed services: %+v", svcs)
}
}