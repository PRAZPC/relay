# Relay

**An early-stage, Redis-inspired in-memory data store and lightweight message broker.**

Relay is an educational systems project exploring networked data stores: binary-safe protocols, typed data structures, expiration, persistence, replication, sharding, and observability. It is not a drop-in replacement for Redis or Kafka.

> **Project status:** early prototype; not production ready. A single-node TCP command path is available for `PING`, `SET`, `GET`, `DEL`, and `EXISTS`. Data exists only in memory and is lost when the server stops. Other feature packages are not yet connected to the running server. See [Implementation Status](docs/IMPLEMENTATION_STATUS.md) and [Roadmap](docs/ROADMAP.md).

## What is in the repository

- RESP-inspired protocol parser and encoder, with tests and a [protocol specification](docs/protocol.md).
- Go source for an in-memory store, typed data structures, TTL/eviction, persistence, replication, Pub/Sub, transactions, and cluster slots.
- CLI and Go client source, plus an admin API/metrics package.
- GitHub Actions, Dependabot, contributor documentation, and example configuration.

These modules are at different levels of completeness. See the [implementation status](docs/IMPLEMENTATION_STATUS.md) before relying on a feature.

## Try the current command path

Start the server in one terminal:

```bash
go run ./cmd/relay-server
```

Then use the CLI from another terminal:

```bash
go run ./cmd/relay-cli 127.0.0.1:7000 PING
go run ./cmd/relay-cli 127.0.0.1:7000 SET Greeting "Hello Relay"
go run ./cmd/relay-cli 127.0.0.1:7000 GET Greeting
```

The server supports multiple commands over one connection and pipelined requests. `QUIT` closes the client connection. Values are binary-safe in the protocol and store, but the interactive CLI splits commands on whitespace; use command-line arguments or a protocol client for values containing spaces.

## Build and development

Requirements: Go 1.22 or later. From the repository root:

```bash
go build ./...
go test ./...
```

The tests cover selected packages, including TCP integration for the current command set. Persistence, authentication, TLS, replication, cluster routing, and the dashboard are not available through this server path. See [Contributing](docs/CONTRIBUTING.md) for development guidance.

## Project docs

- [Architecture](docs/ARCHITECTURE.md)
- [Protocol](docs/protocol.md)
- [Testing strategy](docs/TESTING.md)
- [Implementation status](docs/IMPLEMENTATION_STATUS.md)
- [Roadmap](docs/ROADMAP.md)
- [Security policy](SECURITY.md)

## Security and support

Do not expose this prototype to untrusted networks or use it to store important data. Data is in-memory only; authentication and TLS are not implemented. For vulnerability reporting, follow [SECURITY.md](SECURITY.md).
