# Relay Development Roadmap

## 6-Month Plan (Planned, not historical)

| Month | Focus | Deliverable | Proof of completion |
|-------|-------|-------------|---------------------|
| Month 1 | Networking and protocol | TCP lifecycle, binary-safe protocol, pipelining, CLI | Protocol tests, fuzzing, working client demo |
| Month 2 | Storage engine | Five data structures, TTL, eviction, shard loop | Command matrix, race tests, memory tests |
| Month 3 | Durability | AOF, snapshots, recovery, compaction, benchmarks | Restart/recovery tests, corruption tests, benchmark JSON |
| Month 4 | Distributed data | Replication, offsets, lag, manual failover, Pub/Sub | Multi-node integration tests and failure demo |
| Month 5 | Transactions and cluster | WATCH/MULTI/EXEC, slots, routing, migration | Three-node cluster tests and migration demo |
| Month 6 | Operations and release | Admin API, dashboard, hardening, free demo deployment | E2E suite, documented deployment, reproducible demo |

## Current Milestone: Phase 0 - Repository Foundation

**Status:** In progress (Month 1, Week 1)

### Completed
- Repository initialization
- Directory structure
- Basic configuration and tooling

### In Progress
- TCP server lifecycle
- Protocol parser implementation

### Next
- CLI client
- Protocol fuzz tests

---

*Roadmap months are planned effort buckets, not claimed past work history.*