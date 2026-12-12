package firecracker

import (
"bytes"
"context"
"encoding/json"
"fmt"
"net"
"net/http"
"os/exec"
"time"
)

type VMConfig struct {
ID          string
SocketPath  string
KernelPath  string
RootfsPath  string
TapDev      string
VCPUCount   int
MemSizeMiB  int
PinnedCores string
}

type Manager struct {
client *http.Client
}

func NewManager(socketPath string) *Manager {
return &Manager{
client: &http.Client{
Timeout: 5 * time.Second,
Transport: &http.Transport{
DialContext: func(_ context.Context, _, _ string) (net.Conn, error) {
return net.Dial("unix", socketPath)
},
},
},
}
}

func (m *Manager) putJSON(endpoint string, payload any) error {
body, err := json.Marshal(payload)
if err != nil {
return err
}
req, err := http.NewRequest(http.MethodPut, "http://localhost"+endpoint, bytes.NewReader(body))
if err != nil {
return err
}
req.Header.Set("Content-Type", "application/json")

resp, err := m.client.Do(req)
if err != nil {
return fmt.Errorf("firecracker %s request failed: %w", endpoint, err)
}
defer resp.Body.Close()
if resp.StatusCode >= 300 {
return fmt.Errorf("firecracker %s returned status %d", endpoint, resp.StatusCode)
}
return nil
}

func (m *Manager) StartMicroVM(ctx context.Context, cfg VMConfig) (*exec.Cmd, error) {
cmd := exec.CommandContext(ctx, "taskset", "-c", cfg.PinnedCores,
"firecracker", "--api-sock", cfg.SocketPath)
if err := cmd.Start(); err != nil {
return nil, fmt.Errorf("start firecracker process: %w", err)
}

time.Sleep(50 * time.Millisecond)

if err := m.putJSON("/machine-config", map[string]any{
"vcpu_count":   cfg.VCPUCount,
"mem_size_mib": cfg.MemSizeMiB,
"smt":          false,
}); err != nil {
return cmd, err
}

if err := m.putJSON("/boot-source", map[string]any{
"kernel_image_path": cfg.KernelPath,
"boot_args":         "console=ttyS0 reboot=k panic=1 pci=off",
}); err != nil {
return cmd, err
}

if err := m.putJSON("/drives/rootfs", map[string]any{
"drive_id":       "rootfs",
"path_on_host":   cfg.RootfsPath,
"is_root_device": true,
"is_read_only":   false,
}); err != nil {
return cmd, err
}

if err := m.putJSON("/network-interfaces/eth0", map[string]any{
"iface_id":      "eth0",
"host_dev_name": cfg.TapDev,
}); err != nil {
return cmd, err
}

err := m.putJSON("/actions", map[string]string{
"action_type": "InstanceStart",
})
return cmd, err
}

func (m *Manager) CreateSnapshot(vmStatePath, memFilePath string) error {
if err := m.putJSON("/vm", map[string]string{"state": "Paused"}); err != nil {
return err
}
return m.putJSON("/snapshot/create", map[string]string{
"snapshot_type": "Full",
"snapshot_path": vmStatePath,
"mem_file_path": memFilePath,
})
}
