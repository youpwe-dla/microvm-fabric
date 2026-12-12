package ebpf

import (
"encoding/binary"
"fmt"
"net"

"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/link"
)

type VIPKey struct {
VIPAddr uint32
VIPPort uint16
Pad     uint16
}

type BackendVal struct {
BackendAddr uint32
BackendPort uint16
Pad         uint16
}

func ipToUint32LE(ipStr string) (uint32, error) {
ip := net.ParseIP(ipStr).To4()
if ip == nil {
return 0, fmt.Errorf("invalid IPv4 address: %s", ipStr)
}
return binary.LittleEndian.Uint32(ip), nil
}

func htons(port uint16) uint16 {
return (port<<8)&0xff00 | (port>>8)&0x00ff
}

func AttachConnectRedirect(objPath, cgroupPath string) (*ebpf.Collection, link.Link, error) {
spec, err := ebpf.LoadCollectionSpec(objPath)
if err != nil {
return nil, nil, fmt.Errorf("load eBPF spec: %w", err)
}
coll, err := ebpf.NewCollection(spec)
if err != nil {
return nil, nil, fmt.Errorf("create eBPF collection: %w", err)
}

l, err := link.AttachCgroup(link.CgroupOptions{
Path:    cgroupPath,
Attach:  ebpf.AttachCGroupInet4Connect,
Program: coll.Programs["redirect_vip_connect4"],
})
if err != nil {
coll.Close()
return nil, nil, fmt.Errorf("attach cgroup connect4: %w", err)
}
return coll, l, nil
}

func UpsertVIPBackend(coll *ebpf.Collection, vipIP string, vipPort uint16, backendIP string, backendPort uint16) error {
vAddr, err := ipToUint32LE(vipIP)
if err != nil {
return err
}
bAddr, err := ipToUint32LE(backendIP)
if err != nil {
return err
}

key := VIPKey{VIPAddr: vAddr, VIPPort: htons(vipPort)}
val := BackendVal{BackendAddr: bAddr, BackendPort: htons(backendPort)}

return coll.Maps["vip_backends_map"].Put(&key, &val)
}


