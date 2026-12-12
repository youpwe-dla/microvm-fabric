package main

import (
"sync"
"testing"

"github.com/youpwe-dla/microvm-fabric/internal/reconciler"
"github.com/youpwe-dla/microvm-fabric/internal/scheduler"
)

func TestControlPlane_ConcurrentScheduling(t *testing.T) {
cp := &ControlPlane{
nodes: []*scheduler.NodeCapacity{
{Name: "node-01", FreePCores: 12, FreeECores: 8, FreeMemoryMB: 12288, FreeNVMeGB: 200, BurnInPassed: true},
{Name: "node-02", FreePCores: 12, FreeECores: 8, FreeMemoryMB: 12288, FreeNVMeGB: 200, BurnInPassed: true},
},
placed: make(map[string]string),
}

var wg sync.WaitGroup
for i := 0; i < 6; i++ {
wg.Add(1)
go func() {
defer wg.Done()
cp.mu.Lock()
defer cp.mu.Unlock()
_, _ = scheduler.ScheduleBFD(cp.nodes, scheduler.WorkloadSpec{
Name:      "worker-vm",
VCPU:      1,
MemoryMB:  256,
NVMeGB:    5,
CoreClass: "p-core",
})
}()
}
wg.Wait()

totalFreeRAM := cp.nodes[0].FreeMemoryMB + cp.nodes[1].FreeMemoryMB
wantFreeRAM := (12288 * 2) - (6 * 256)
if totalFreeRAM != wantFreeRAM {
t.Fatalf("totalFreeRAM = %d, want %d", totalFreeRAM, wantFreeRAM)
}
}

func TestControlPlane_IdempotentReconciliation(t *testing.T) {
cp := &ControlPlane{
nodes: []*scheduler.NodeCapacity{
{Name: "node-01", FreePCores: 10, FreeECores: 6, FreeMemoryMB: 12288, FreeNVMeGB: 190, BurnInPassed: true},
{Name: "node-02", FreePCores: 12, FreeECores: 8, FreeMemoryMB: 14336, FreeNVMeGB: 210, BurnInPassed: true},
},
placed: make(map[string]string),
}

desired := []reconciler.DesiredService{
{Name: "edge-gateway", Replicas: 2, VCPU: 1, MemoryMB: 256, NVMeGB: 5, CoreClass: "p-core"},
}

_ = cp.reconcileServices(desired)
_ = cp.reconcileServices(desired) // Second tick must be a no-op

if len(cp.placed) != 2 {
t.Fatalf("expected 2 placed replicas, got %d", len(cp.placed))
}
if cp.placed["edge-gateway-0"] == cp.placed["edge-gateway-1"] {
t.Fatalf("expected anti-affinity across distinct nodes, both placed on %s", cp.placed["edge-gateway-0"])
}
}