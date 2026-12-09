# Relay

**An early-stage, Redis-inspired in-memory data store and lightweight message broker.**

Relay is an educational systems project exploring networked data stores: binary-safe protocols, typed data structures, expiration, persistence, replication, sharding, and observability. It is not a drop-in replacement for Redis or Kafka.

> **Project status:** early prototype; not production ready. The TCP server currently accepts connections but does not yet parse requests or execute commands. Several feature packages exist, but they are not connected into a usable end-to-end database. See [Implementation Status](docs/IMPLEMENTATION_STATUS.md) and [Roadmap](docs/ROADMAP.md).

## What is in the repository

- RESP-inspired protocol parser and encoder, with tests and a [protocol specification](docs/protocol.md).
- Go source for an in-memory store, typed data structures, TTL/eviction, persistence, replication, Pub/Sub, transactions, and cluster slots.
- CLI and Go client source, plus an admin API/metrics package.
- GitHub Actions, Dependabot, contributor documentation, and example configuration.

These modules are at different levels of completeness. See the [implementation status](docs/IMPLEMENTATION_STATUS.md) before relying on a feature.

## Build and development

Requirements: Go 1.22 or later. From the repository root:

```bash
go build ./...
go test ./...
```

The tests cover selected packages; they do not currently demonstrate a complete client-to-server command workflow. The server is not yet useful as a database service. See [Contributing](docs/CONTRIBUTING.md) for development guidance.

## Project docs

- [Architecture](docs/ARCHITECTURE.md)
- [Protocol](docs/protocol.md)
- [Testing strategy](docs/TESTING.md)
- [Implementation status](docs/IMPLEMENTATION_STATUS.md)
- [Roadmap](docs/ROADMAP.md)
- [Security policy](SECURITY.md)

## Security and support

Do not expose this prototype to untrusted networks or use it to store important data. Authentication and TLS are not implemented. For vulnerability reporting, follow [SECURITY.md](SECURITY.md).
