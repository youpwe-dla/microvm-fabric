package main

import (
"encoding/json"
"flag"
"log"
"net/http"
"os"
"sync"

"github.com/youpwe-dla/microvm-fabric/internal/ebpf"
"github.com/youpwe-dla/microvm-fabric/internal/firecracker"
)

type NodeAgent struct {
mu       sync.Mutex
hostname string
active   map[string]firecracker.VMConfig
}

func main() {
listenAddr := flag.String("listen", ":8091", "node-agent HTTP/control bind address")
ebpfObj := flag.String("ebpf-obj", "/opt/microvm-fabric/bin/bpf_sock_addr.o", "path to compiled eBPF connect4 ELF")
flag.Parse()

host, _ := os.Hostname()
agent := &NodeAgent{
hostname: host,
active:   make(map[string]firecracker.VMConfig),
}

// Best-effort attach eBPF VIP redirector when running on Linux bare-metal host
if _, err := os.Stat(*ebpfObj); err == nil {
if coll, lnk, err := ebpf.AttachConnectRedirect(*ebpfObj, "/sys/fs/cgroup"); err == nil {
defer coll.Close()
defer lnk.Close()
log.Printf("node-agent (%s): attached eBPF cgroup/connect4 VIP redirector", host)
}
}

http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(http.StatusOK)
_, _ = w.Write([]byte("ok"))
})

http.HandleFunc("/v1/vms/launch", func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost {
http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
return
}
var cfg firecracker.VMConfig
if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
http.Error(w, err.Error(), http.StatusBadRequest)
return
}
mgr := firecracker.NewManager(cfg.SocketPath)
if _, err := mgr.StartMicroVM(r.Context(), cfg); err != nil {
http.Error(w, err.Error(), http.StatusInternalServerError)
return
}
agent.mu.Lock()
agent.active[cfg.ID] = cfg
agent.mu.Unlock()

w.WriteHeader(http.StatusCreated)
_ = json.NewEncoder(w).Encode(map[string]string{"status": "running", "vm_id": cfg.ID, "node": agent.hostname})
})

log.Printf("microvm-fabric node-agent (%s) listening on %s", host, *listenAddr)
log.Fatal(http.ListenAndServe(*listenAddr, nil))
}