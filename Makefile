.PHONY: build ebpf test bench

ebpf:
	mkdir -p bin
	clang -O2 -g -target bpf -I/usr/include/$(uname -m)-linux-gnu -c internal/ebpf/bpf_sock_addr.c -o bin/bpf_sock_addr.o
	clang -O2 -g -target bpf -I/usr/include/$(uname -m)-linux-gnu -c internal/ebpf/bpf_tc_router.c -o bin/bpf_tc_router.o

build: ebpf
	go build -o bin/control-plane ./cmd/control-plane
	go build -o bin/burnin-agent ./cmd/burnin-agent
	go build -o bin/node-agent ./cmd/node-agent
	cd storage-engine && cargo build --release

test:
	go test -race ./...
	cd storage-engine && cargo test

bench:
	perf record -F 99 -a -g -- sleep 10
