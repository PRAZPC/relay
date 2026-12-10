# Relay

Relay is a Go project for building an in-memory key-value server inspired by Redis. It uses a custom RESP-inspired protocol and is not compatible with Redis clients.

## Status

Relay is under development. The server currently supports a small set of commands over TCP. Data is kept in memory and is lost when the server stops. Other packages in the repository—including persistence, replication, Pub/Sub, transactions, clustering, and the dashboard—are not yet available through the server.

## Run Relay

You need Go 1.22 or later.

Start the server:

```sh
go run ./cmd/relay-server
```

In another terminal, send commands with the CLI:

```sh
go run ./cmd/relay-cli 127.0.0.1:7000 PING
go run ./cmd/relay-cli 127.0.0.1:7000 SET greeting "Hello Relay"
go run ./cmd/relay-cli 127.0.0.1:7000 GET greeting
```

The current command set is `PING`, `SET`, `GET`, `DEL`, `EXISTS`, and `QUIT`. Requests can be pipelined on a connection. The CLI's interactive mode splits input on whitespace; use the one-shot CLI or a protocol client when a value contains spaces.

## Build and test

From the repository root:

```sh
go build ./...
go test ./...
go test -race ./...
go vet ./...
```

Tests cover selected packages and the current TCP command path. See [Contributing](docs/CONTRIBUTING.md) for development instructions.

## Documentation

- [Implementation status](docs/IMPLEMENTATION_STATUS.md)
- [Roadmap](docs/ROADMAP.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Protocol](docs/protocol.md)
- [Testing strategy](docs/TESTING.md)
- [Security policy](SECURITY.md)

## Security

Relay does not currently provide authentication or TLS. Do not expose it to untrusted networks or use it to store important data. Report security issues according to [SECURITY.md](SECURITY.md).
