# Relay

**A Redis-inspired in-memory data store and lightweight message broker built from scratch.**

Relay is an educational systems-engineering project exploring the internals of
networked data stores: binary-safe TCP protocols, typed data structures,
expiration, persistence, replication, sharding, and operational observability.

> Status: In Development. See
> [Implementation Status](docs/IMPLEMENTATION_STATUS.md) for the exact feature
> state. Relay is not a drop-in Redis or Kafka replacement.

## Why Relay?

The goal is to understand and implement the engineering behind a modern data
store rather than wrap an existing database. The project prioritizes protocol
correctness, explicit consistency guarantees, crash recovery, bounded memory,
and reproducible failure tests.

## Implemented features

- [x] Custom binary-safe TCP protocol
- [ ] Typed key-value data structures (strings, lists, sets, hashes, sorted sets)
- [ ] TTL and eviction
- [ ] AOF and snapshots
- [ ] Primary/replica replication
- [ ] Pub/Sub and transactions
- [ ] Hash-slot clustering
- [ ] Next.js management console

## Quick start

```bash
# Install dependencies
go mod tidy
npm install # in dashboard/ if frontend changes

# Run the server
make run

# Or with Docker
docker-compose up
```

## Architecture

```
Clients → TCP Protocol → Command Dispatcher → Shard → Storage Engine
                                        ↘ AOF/Snapshot → Persistence
                                        ↘ Replication Stream → Replicas
                                        ↘ Pub/Sub → Subscribers

Admin API ←→ Observability ←→ Dashboard
```

See [Architecture](docs/architecture.md) for details.

## Testing

```bash
# Run all tests
go test ./...

# Run with race detector
go test -race ./...

# Run fuzz tests
go test -fuzz=FuzzParseFrame -fuzztime=60s ./internal/protocol
```

## Deployment

```bash
# Local single node
docker-compose -f deploy/docker-compose.yml up

# With replication
docker-compose -f deploy/docker-compose.replication.yml up

# Three node cluster
docker-compose -f deploy/docker-compose.cluster.yml up
```

## Limitations

- Protocol is RESP-inspired, not Redis-compatible
- Replication is asynchronous (may lose recent writes on primary failure)
- Manual failover only (no automated consensus)
- Pub/sub is ephemeral (not a durable message log)
- Cross-shard transactions not supported

## Roadmap

See [ROADMAP.md](docs/ROADMAP.md) for the planned development timeline.