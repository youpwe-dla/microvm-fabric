package reconciler

import (
"bufio"
"context"
"fmt"
"os"
"strconv"
"strings"
"time"
)

type DesiredService struct {
Name      string
Replicas  int
VCPU      int
MemoryMB  int
NVMeGB    int
CoreClass string
VIP       string
}

// ParseManifest reads deploy/manifests/demo-stack.yaml without external YAML library overhead.
func ParseManifest(path string) ([]DesiredService, error) {
f, err := os.Open(path)
if err != nil {
return nil, fmt.Errorf("open manifest: %w", err)
}
defer f.Close()

var services []DesiredService
var cur *DesiredService

scanner := bufio.NewScanner(f)
for scanner.Scan() {
line := strings.TrimSpace(scanner.Text())
switch {
case strings.HasPrefix(line, "- name:"):
if cur != nil {
services = append(services, *cur)
}
cur = &DesiredService{Name: strings.TrimSpace(strings.TrimPrefix(line, "- name:"))}
case cur != nil && strings.HasPrefix(line, "replicas:"):
cur.Replicas, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "replicas:")))
case cur != nil && strings.HasPrefix(line, "vcpu:"):
cur.VCPU, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "vcpu:")))
case cur != nil && strings.HasPrefix(line, "memoryMB:"):
cur.MemoryMB, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "memoryMB:")))
case cur != nil && strings.HasPrefix(line, "nvmeGB:"):
cur.NVMeGB, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "nvmeGB:")))
case cur != nil && strings.HasPrefix(line, "coreClass:"):
cur.CoreClass = strings.TrimSpace(strings.TrimPrefix(line, "coreClass:"))
case cur != nil && strings.HasPrefix(line, "vip:"):
cur.VIP = strings.TrimSpace(strings.TrimPrefix(line, "vip:"))
}
}
if cur != nil {
services = append(services, *cur)
}
return services, scanner.Err()
}

// RunLoop polls the GitOps manifest on interval and invokes applyFn whenever desired state is evaluated.
func RunLoop(ctx context.Context, manifestPath string, interval time.Duration, applyFn func([]DesiredService) error) error {
ticker := time.NewTicker(interval)
defer ticker.Stop()

for {
svcs, err := ParseManifest(manifestPath)
if err == nil {
_ = applyFn(svcs)
}
select {
case <-ctx.Done():
return ctx.Err()
case <-ticker.C:
}
}
}