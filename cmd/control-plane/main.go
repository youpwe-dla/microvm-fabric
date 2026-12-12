package main

import (
"fmt"
"log"
"net/http"
"sync"

"github.com/youpwe-dla/microvm-fabric/internal/scheduler"
)

type ControlPlane struct {
mu    sync.Mutex
nodes []*scheduler.NodeCapacity
}

func main() {
cp := &ControlPlane{
nodes: []*scheduler.NodeCapacity{
{Name: "node-01", FreePCores: 10, FreeECores: 6, FreeMemoryMB: 12288, FreeNVMeGB: 190, BurnInPassed: true},
{Name: "node-02", FreePCores: 12, FreeECores: 8, FreeMemoryMB: 14336, FreeNVMeGB: 210, BurnInPassed: true},
{Name: "node-03", FreePCores: 12, FreeECores: 8, FreeMemoryMB: 14336, FreeNVMeGB: 210, BurnInPassed: true},
},
}

http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(http.StatusOK)
_, _ = w.Write([]byte("ok"))
})

http.HandleFunc("/schedule/demo", func(w http.ResponseWriter, r *http.Request) {
cp.mu.Lock()
defer cp.mu.Unlock()

node, err := scheduler.ScheduleBFD(cp.nodes, scheduler.WorkloadSpec{
Name:        "edge-gateway",
VCPU:        1,
MemoryMB:    256,
NVMeGB:      5,
CoreClass:   "p-core",
AntiAffinit: true,
})
if err != nil {
http.Error(w, err.Error(), http.StatusConflict)
return
}
_, _ = fmt.Fprintf(w, "scheduled edge-gateway onto %s (remaining RAM: %d MB)\n", node.Name, node.FreeMemoryMB)
})

log.Println("microvm-fabric control-plane listening on :8090")
log.Fatal(http.ListenAndServe(":8090", nil))
}
