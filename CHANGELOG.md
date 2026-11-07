# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-11-15

### Added
- Initial repository structure and build tooling
- TCP server with graceful shutdown
- RESP-inspired binary-safe protocol parser and encoder
- Configuration loading with validation
- CLI client with interactive mode
- String data type commands (SET, GET, MSET, MGET, INCR, DECR, APPEND, STRLEN)
- List data type commands (LPUSH, RPUSH, LPOP, RPOP, LRANGE, LLEN)
- Set data type commands (SADD, SREM, SISMEMBER, SMEMBERS, SCARD)
- Hash data type commands (HSET, HGET, HMGET, HGETALL, HDEL, HLEN)
- Sorted set data type commands (ZADD, ZREM, ZSCORE, ZRANK, ZRANGE, ZCARD)
- TTL with lazy and active expiration
- Memory accounting and eviction policies
- Append-only file (AOF) persistence
- Periodic snapshots
- Primary/replica replication
- Publish/Subscribe messaging
- MULTI/EXEC/WATCH transactions
- Hash-slot based clustering
- Admin HTTP API with health and info endpoints
- Next.js management console scaffold

### Documentation
- Project guide and roadmap
- Protocol specification
- Architecture documentation
- Contribution guidelines
- Security policy
- CHANGELOG