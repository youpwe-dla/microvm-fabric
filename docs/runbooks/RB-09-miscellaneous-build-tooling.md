# RB-09: Miscellaneous Build, Cross-Platform & CI Tooling Failures
**Lifecycle Phase:** Cross-Platform Development, Source Control & CI/CD

This runbook records every tooling, encoding, compiler, and source-control issue encountered while bootstrapping `microvm-fabric` from a Windows workstation targeting Linux Ubuntu 24.04 bare-metal nodes and GitHub Actions runners.

---

## 1. GitHub CLI `gh repo create` Fails with `Name already exists`
- **Symptom:** `gh repo create youpwe-dla/microvm-fabric --push` aborts before cloning or pushing because the remote repository already exists on GitHub.
- **Root Cause:** `gh repo create` is non-idempotent when the target repository object already exists on GitHub's control plane.
- **Solution:** Clone the existing repository first (`gh repo clone youpwe-dla/microvm-fabric`), initialize `main` with `git checkout -B main`, and push via `git push -u origin main`.

## 2. Missing Local Go Toolchain on Windows Workstation (`go: The term 'go' is not recognized`)
- **Symptom:** Running `go mod init` on Windows fails because the Go SDK is not installed on the local workstation `PATH`.
- **Root Cause:** Local development is performed on Windows while compilation, race testing, and binary builds execute on Ubuntu 24.04 CI runners and bare-metal nodes.
- **Solution:** Author `go.mod` directly in the repository root and let GitHub Actions (`actions/setup-go@v5`) run `go mod tidy`, `go test -v -race ./...`, and binary compilation.

## 3. GNU `Makefile` Tab Separator Requirement (`missing separator`)
- **Symptom:** `make build` or `make ebpf` fails on Linux when recipe lines are indented with spaces instead of hard tab characters.
- **Root Cause:** GNU Make requires a literal ASCII `0x09` tab prefix on all recipe commands.
- **Solution:** Use explicit PowerShell `` `t `` tab escapes when generating `Makefile` programmatically.

## 4. `clang -target bpf` Missing `<asm/types.h>` on Ubuntu 24.04
- **Symptom:** `clang -O2 -g -target bpf -c internal/ebpf/bpf_sock_addr.c` fails with `fatal error: 'asm/types.h' file not found`.
- **Root Cause:** Targeting the `bpf` architecture drops the host's multiarch header include path (`/usr/include/x86_64-linux-gnu`), which `<linux/types.h>` depends on.
- **Solution:** Pass `-I/usr/include/$(uname -m)-linux-gnu` to `clang` in both `.github/workflows/ci.yml` and `Makefile`.

## 5. PowerShell `Out-File -Encoding utf8` UTF-8 BOM Breaking `go.mod`
- **Symptom:** GitHub Actions fails with `go: errors parsing go.mod: go.mod:1: unexpected input character '\ufeff'`.
- **Root Cause:** Windows PowerShell 5.1 prepends a 3-byte UTF-8 Byte Order Mark (`0xEF 0xBB 0xBF`) to files written with `Out-File -Encoding utf8`, which Go's strict `go.mod` lexer rejects.
- **Solution:** Write files using `[System.IO.File]::WriteAllText($path, $content, (New-Object System.Text.UTF8Encoding($false)))` to emit pure BOM-free UTF-8.

## 6. URL-Prefixed Go Module / Import Paths (`usage: require module/path v1.2.3`)
- **Symptom:** `go mod tidy` or `go test` fails with `usage: require module/path v1.2.3` or invalid import path errors when `https://` prefixes appear inside `go.mod` or `.go` `import` blocks.
- **Root Cause:** Go module and package identifiers are bare domain paths (`https://github.com`), never HTTP URLs.
- **Solution:** Strip `https://` prefixes from `go.mod` and `.go` import statements.

## 7. GitHub Actions `setup-go@v5` Warning When `go.sum` Is Absent
- **Symptom:** `Restore cache failed: Dependencies file is not found ... Supported file pattern: go.sum`.
- **Root Cause:** `actions/setup-go@v5` enables dependency caching by default and expects a committed `go.sum` lockfile.
- **Solution:** Set `cache: false` under `actions/setup-go@v5` in `.github/workflows/ci.yml` until `go.sum` is checked into version control.

## 8. Interactive `gh run watch` Hanging on Workflow Selection Prompt
- **Symptom:** Running `gh run watch --exit-status` immediately after `git push` pauses on an interactive `? Select a workflow run` menu.
- **Root Cause:** Multiple recent runs or unindexed trigger metadata prompt `gh` to ask for disambiguation.
- **Solution:** Query the exact latest run ID programmatically (`$runId = gh run list --limit 1 --json databaseId --jq '.[0].databaseId'`) and pass it to `gh run watch $runId --exit-status`.
## 9. Go Rejecting eBPF `.c` Files (`C source files not allowed when not using cgo or SWIG`)
- **Symptom:** `go mod tidy` or `go build` fails with `package github.com/youpwe-dla/microvm-fabric/internal/ebpf: C source files not allowed when not using cgo or SWIG: bpf_sock_addr.c bpf_tc_router.c`.
- **Root Cause:** The Go toolchain automatically treats `.c` files inside a Go package directory as `cgo` compilation units rather than standalone kernel-space eBPF programs compiled separately by `clang -target bpf`.
- **Solution:** Add `//go:build ignore` followed by a blank line at line 1 of `bpf_sock_addr.c` and `bpf_tc_router.c`. Because `//` is a valid C99 comment, `clang` compiles the eBPF bytecode normally while `go` excludes the `.c` files from `cgo` builds.