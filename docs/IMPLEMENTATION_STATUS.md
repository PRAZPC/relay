# Relay Implementation Status

## Current State

Relay is in **Phase 0: Repository and first vertical slice**. This marks the initial week of a planned 6-month development cycle.

## What Works Now

### Repository Structure
- ✅ Directory layout matching the project guide
- ✅ Go module initialized
- ✅ Makefile with standard targets
- ✅ Git repository initialized

### Configuration
- ✅ JSON-style configuration schema defined
- ✅ Environment variable placeholders

## In Progress

### Phase 0 Tasks
- [ ] TCP listener implementation
- [ ] Connection lifecycle handling
- [ ] Graceful shutdown
- [ ] Basic protocol parser

## Not Started / Planned

### Phase 1 - Protocol and Commands
- [ ] RESP-inspired binary-safe frame parser
- [ ] Response encoder (simple string, error, integer, bulk, array)
- [ ] PING, ECHO, HELLO, QUIT commands
- [ ] Pipelined command support

### Phase 2 - Storage Engine
- [ ] Single-shard string store
- [ ] SET, GET, DEL, EXISTS, TYPE commands
- [ ] MGET, MSET support

### Phase 3 - Data Structures
- [ ] Lists (LPUSH, RPUSH, LPOP, RPOP, LRANGE, LLEN)
- [ ] Sets (SADD, SREM, SISMEMBER, SMEMBERS, SCARD)
- [ ] Hashes (HSET, HGET, HMGET, HGETALL, HDEL, HLEN)
- [ ] Sorted sets (ZADD, ZREM, ZSCORE, ZRANK, ZRANGE, ZCARD)

### Phase 4+ (Future)
- [ ] TTL and expiration
- [ ] Memory limits and eviction
- [ ] AOF persistence
- [ ] Snapshots
- [ ] Replication
- [ ] Transactions
- [ ] Clustering
- [ ] Admin API
- [ ] Dashboard

## Test Coverage

| Component | Tests | Status |
|-----------|-------|--------|
| Repository | Build | ✅ |
| Makefile | fmt, test, build | ✅ |

## Next Milestone

Implement the TCP server with:
- Graceful startup/shutdown
- Connection acceptance
- Read/write deadlines
- Integration test with real TCP connection

---