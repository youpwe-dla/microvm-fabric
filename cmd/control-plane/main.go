package main

import (
"bytes"
"context"
"encoding/json"
"flag"
"fmt"
"log"
"net/http"
"os"
"sync"
"time"

"github.com/youpwe-dla/microvm-fabric/internal/reconciler"
"github.com/youpwe-dla/microvm-fabric/internal/scheduler"
)

type ControlPlane struct {
mu       sync.Mutex
nodes    []*scheduler.NodeCapacity
nodeAddrs map[string]string
placed   map[string]string // replicaID -> nodeName
httpCli  *http.Client
}

type launchRequest struct {
ID          string `json:"ID"`
SocketPath  string `json:"SocketPath"`
KernelPath  string `json:"KernelPath"`
RootfsPath  string `json:"RootfsPath"`
TapDev      string `json:"TapDev"`
VCPUCount   int    `json:"VCPUCount"`
MemSizeMiB  int    `json:"MemSizeMiB"`
PinnedCores string `json:"PinnedCores"`
}

func (cp *ControlPlane) reconcileServices(svcs []reconciler.DesiredService) error {
cp.mu.Lock()
defer cp.mu.Unlock()

for _, svc := range svcs {
for r := 0; r < svc.Replicas; r++ {
replicaID := fmt.Sprintf("%s-%d", svc.Name, r)
if _, exists := cp.placed[replicaID]; exists {
continue
}

node, err := scheduler.ScheduleBFD(cp.nodes, scheduler.WorkloadSpec{
Name:        svc.Name,
VCPU:        svc.VCPU,
MemoryMB:    svc.MemoryMB,
NVMeGB:      svc.NVMeGB,
CoreClass:   svc.CoreClass,
AntiAffinit: svc.Replicas > 1,
})
if err != nil {
log.Printf("reconciler: unable to schedule %s: %v", replicaID, err)
continue
}

cp.placed[replicaID] = node.Name
log.Printf("reconciler: placed %s onto %s (remaining RAM: %d MB)", replicaID, node.Name, node.FreeMemoryMB)

if addr, ok := cp.nodeAddrs[node.Name]; ok && addr != "" {
go cp.dispatchToNodeAgent(addr, replicaID, svc)
}
}
}
return nil
}

func (cp *ControlPlane) dispatchToNodeAgent(agentAddr, replicaID string, svc reconciler.DesiredService) {
payload, _ := json.Marshal(launchRequest{
ID:          replicaID,
SocketPath:  fmt.Sprintf("/run/microvm/%s.sock", replicaID),
KernelPath:  "/var/lib/microvm/vmlinux.bin",
RootfsPath:  fmt.Sprintf("/var/lib/microvm/rootfs-%s.ext4", svc.Name),
TapDev:      fmt.Sprintf("tap-%s", replicaID),
VCPUCount:   svc.VCPU,
MemSizeMiB:  svc.MemoryMB,
PinnedCores: "0-11",
})
resp, err := cp.httpCli.Post(agentAddr+"/v1/vms/launch", "application/json", bytes.NewReader(payload))
if err != nil {
log.Printf("dispatch %s -> %s failed (will retry next tick): %v", replicaID, agentAddr, err)
return
}
_ = resp.Body.Close()
}

func main() {
listenAddr := flag.String("listen", ":8090", "control-plane HTTP bind address")
manifestPath := flag.String("manifest", "deploy/manifests/demo-stack.yaml", "path to GitOps deployment manifest")
pollInterval := flag.Duration("interval", 15*time.Second, "GitOps manifest reconciliation interval")
flag.Parse()

cp := &ControlPlane{
nodes: []*scheduler.NodeCapacity{
{Name: "node-01", FreePCores: 10, FreeECores: 6, FreeMemoryMB: 12288, FreeNVMeGB: 190, BurnInPassed: true},
{Name: "node-02", FreePCores: 12, FreeECores: 8, FreeMemoryMB: 14336, FreeNVMeGB: 210, BurnInPassed: true},
{Name: "node-03", FreePCores: 12, FreeECores: 8, FreeMemoryMB: 14336, FreeNVMeGB: 210, BurnInPassed: true},
},
nodeAddrs: map[string]string{
"node-01": "http://10.200.0.11:8091",
"node-02": "http://10.200.0.12:8091",
"node-03": "http://10.200.0.13:8091",
},
placed:  make(map[string]string),
httpCli: &http.Client{Timeout: 5 * time.Second},
}

if _, err := os.Stat(*manifestPath); err == nil {
go func() {
_ = reconciler.RunLoop(context.Background(), *manifestPath, *pollInterval, cp.reconcileServices)
}()
}

http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(http.StatusOK)
_, _ = w.Write([]byte("ok"))
})

http.HandleFunc("/v1/placements", func(w http.ResponseWriter, r *http.Request) {
cp.mu.Lock()
defer cp.mu.Unlock()
_ = json.NewEncoder(w).Encode(cp.placed)
})

log.Printf("microvm-fabric control-plane listening on %s (manifest=%s)", *listenAddr, *manifestPath)
log.Fatal(http.ListenAndServe(*listenAddr, nil))
}