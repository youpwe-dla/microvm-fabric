package main

import (
"sync"
"testing"

"github.com/youpwe-dla/microvm-fabric/internal/scheduler"
)

func TestControlPlane_ConcurrentScheduling(t *testing.T) {
cp := &ControlPlane{
nodes: []*scheduler.NodeCapacity{
{Name: "node-01", FreePCores: 12, FreeECores: 8, FreeMemoryMB: 12288, FreeNVMeGB: 200, BurnInPassed: true},
{Name: "node-02", FreePCores: 12, FreeECores: 8, FreeMemoryMB: 12288, FreeNVMeGB: 200, BurnInPassed: true},
},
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
