//go:build ignore

#include <linux/bpf.h>
#include <linux/in.h>
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_endian.h>

struct vip_key {
    __u32 vip_addr;
    __u16 vip_port;
    __u16 pad;
};

struct backend_val {
    __u32 backend_addr;
    __u16 backend_port;
    __u16 pad;
};

struct {
    __uint(type, BPF_MAP_TYPE_HASH);
    __uint(max_entries, 1024);
    __type(key, struct vip_key);
    __type(value, struct backend_val);
} vip_backends_map SEC(".maps");

SEC("cgroup/connect4")
int redirect_vip_connect4(struct bpf_sock_addr *ctx) {
    struct vip_key key = {
        .vip_addr = ctx->user_ip4,
        .vip_port = (__u16)ctx->user_port,
        .pad = 0,
    };

    struct backend_val *backend = bpf_map_lookup_elem(&vip_backends_map, &key);
    if (!backend) {
        return 1;
    }

    ctx->user_ip4 = backend->backend_addr;
    ctx->user_port = (__u32)backend->backend_port;
    return 1;
}

char _license[] SEC("license") = "GPL";
