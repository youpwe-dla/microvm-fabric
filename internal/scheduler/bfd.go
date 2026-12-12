package scheduler

import (
"errors"
"sort"
)

type NodeCapacity struct {
Name         string
FreePCores   int
FreeECores   int
FreeMemoryMB int
FreeNVMeGB   int
RunningSvcs  map[string]int
BurnInPassed bool
}

type WorkloadSpec struct {
Name        string
VCPU        int
MemoryMB    int
NVMeGB      int
CoreClass   string
AntiAffinit bool
}

func ScheduleBFD(nodes []*NodeCapacity, spec WorkloadSpec) (*NodeCapacity, error) {
var candidates []*NodeCapacity

for _, n := range nodes {
if !n.BurnInPassed {
continue
}
if spec.AntiAffinit && n.RunningSvcs[spec.Name] > 0 {
continue
}
if n.FreeMemoryMB < spec.MemoryMB || n.FreeNVMeGB < spec.NVMeGB {
continue
}
if spec.CoreClass == "p-core" && n.FreePCores < spec.VCPU {
continue
}
if spec.CoreClass == "e-core" && n.FreeECores < spec.VCPU {
continue
}
candidates = append(candidates, n)
}

if len(candidates) == 0 {
return nil, errors.New("no eligible node satisfies burn-in, anti-affinity, or resource constraints")
}

sort.Slice(candidates, func(i, j int) bool {
slackI := float64(candidates[i].FreeMemoryMB-spec.MemoryMB)/16384.0 +
float64(candidates[i].FreePCores-spec.VCPU)/12.0
slackJ := float64(candidates[j].FreeMemoryMB-spec.MemoryMB)/16384.0 +
float64(candidates[j].FreePCores-spec.VCPU)/12.0
return slackI < slackJ
})

chosen := candidates[0]
chosen.FreeMemoryMB -= spec.MemoryMB
chosen.FreeNVMeGB -= spec.NVMeGB
if spec.CoreClass == "p-core" {
chosen.FreePCores -= spec.VCPU
} else {
chosen.FreeECores -= spec.VCPU
}
if chosen.RunningSvcs == nil {
chosen.RunningSvcs = make(map[string]int)
}
chosen.RunningSvcs[spec.Name]++

return chosen, nil
}
