//go:build ignore

#include <linux/bpf.h>
#include <linux/pkt_cls.h>
#include <linux/if_ether.h>
#include <linux/ip.h>
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_endian.h>

struct net_event {
    __u32 src_ip;
    __u32 dst_ip;
    __u32 bytes;
    __u32 action;
};

struct {
    __uint(type, BPF_MAP_TYPE_RINGBUF);
    __uint(max_entries, 256 * 1024);
} telemetry_ringbuf SEC(".maps");

SEC("tc")
int tc_ingress_monitor(struct __sk_buff *skb) {
    void *data_end = (void *)(long)skb->data_end;
    void *data = (void *)(long)skb->data;

    struct ethhdr *eth = data;
    if ((void *)(eth + 1) > data_end) {
        return TC_ACT_OK;
    }
    if (eth->h_proto != bpf_htons(ETH_P_IP)) {
        return TC_ACT_OK;
    }

    struct iphdr *ip = (void *)(eth + 1);
    if ((void *)(ip + 1) > data_end) {
        return TC_ACT_OK;
    }

    if ((bpf_get_prandom_u32() & 63) == 0) {
        struct net_event *ev = bpf_ringbuf_reserve(&telemetry_ringbuf, sizeof(*ev), 0);
        if (ev) {
            ev->src_ip = ip->saddr;
            ev->dst_ip = ip->daddr;
            ev->bytes = skb->len;
            ev->action = TC_ACT_OK;
            bpf_ringbuf_submit(ev, 0);
        }
    }
    return TC_ACT_OK;
}

char _license[] SEC("license") = "GPL";
