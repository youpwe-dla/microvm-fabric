# Sprint 4 Work Folder (Jan 12 – Jan 20, 2027)
**Focus:** Rust `ublk`/`io_uring` Storage, Chaos Failover & Career Assets

## TODO Checklist
- [ ] Run `ublk-engine` (`storage-engine`) pinned to P-core 0 backing `state-db` CoW volumes.
- [ ] Benchmark `ublk` 4K random read/write IOPS and p99 latency (`target: <5ms`).
- [ ] Execute live power-pull chaos test on `node-02` and measure VIP eviction + snapshot failover time.
- [ ] Plug final measured benchmarks into resume bullets and Railway pre-interview architecture deck.
- [ ] Publish LinkedIn **Post 08** (Wed, Jan 13), **Post 09** (Sun, Jan 17), and **Post 10** (Wed, Jan 20).

## Final Benchmark Summary
- `ublk` 4K IOPS / p99 latency: `[RECORD_HERE]`
- Node power-loss failover time (`s`): `[RECORD_HERE]`