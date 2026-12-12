package firecracker

import (
"encoding/json"
"net"
"net/http"
"os"
"path/filepath"
"testing"
)

func startMockFirecrackerSocket(t *testing.T, handler http.HandlerFunc) string {
t.Helper()
sockPath := filepath.Join(t.TempDir(), "fc.sock")
ln, err := net.Listen("unix", sockPath)
if err != nil {
t.Fatalf("listen unix socket: %v", err)
}
srv := &http.Server{Handler: handler}
go func() {
_ = srv.Serve(ln)
}()
t.Cleanup(func() {
_ = srv.Close()
_ = os.Remove(sockPath)
})
return sockPath
}

func TestManager_CreateSnapshotSequence(t *testing.T) {
var calls []string
var snapPayload map[string]string

sockPath := startMockFirecrackerSocket(t, func(w http.ResponseWriter, r *http.Request) {
calls = append(calls, r.Method+" "+r.URL.Path)
if r.URL.Path == "/snapshot/create" {
_ = json.NewDecoder(r.Body).Decode(&snapPayload)
}
w.WriteHeader(http.StatusNoContent)
})

mgr := NewManager(sockPath)
if err := mgr.CreateSnapshot("/var/lib/fc/vm.state", "/var/lib/fc/vm.mem"); err != nil {
t.Fatalf("CreateSnapshot failed: %v", err)
}

if len(calls) != 2 || calls[0] != "PUT /vm" || calls[1] != "PUT /snapshot/create" {
t.Fatalf("unexpected Firecracker API call order: %v", calls)
}
if snapPayload["snapshot_type"] != "Full" || snapPayload["mem_file_path"] != "/var/lib/fc/vm.mem" {
t.Fatalf("unexpected snapshot payload: %+v", snapPayload)
}
}

func TestManager_SurfacesVMMRejection(t *testing.T) {
sockPath := startMockFirecrackerSocket(t, func(w http.ResponseWriter, r *http.Request) {
http.Error(w, "invalid machine config", http.StatusBadRequest)
})

mgr := NewManager(sockPath)
if err := mgr.CreateSnapshot("/tmp/s", "/tmp/m"); err == nil {
t.Fatalf("expected error when Firecracker socket returns HTTP 400")
}
}
