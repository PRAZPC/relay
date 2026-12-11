# Relay

Relay is a Go project for building an in-memory key-value server inspired by Redis. It uses a custom RESP-inspired protocol and is not compatible with Redis clients.

## Status

Relay is under development. The single-node TCP server stores data in memory and recovers acknowledged writes from an append-only file (AOF). Snapshots, replication, Pub/Sub, transactions, clustering, and the dashboard are planned.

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

## Restart recovery

Relay creates `data/relay-1/relay.aof` by default. Restart with the same data directory to recover the database. Set `RELAY_DATA_DIR` or the JSON `data_dir` to keep separate logs for separate nodes. Only one Relay process can open a given AOF at a time. Set `RELAY_AOF_ENABLED=false` or the JSON `persistence.aof_enabled` field to `false` to start with an empty, memory-only database.

`SET` and `DEL` sync each mutation to disk before applying it and replying. Relay can replay a complete mutation that reached disk just before a crash, even if the client did not receive its reply. Recovery discards an incomplete final record and fails startup on a complete invalid record. If an append or sync fails, Relay rejects further writes until restart and logs the storage error. If rollback also fails, the outcome of the failed write can remain uncertain until recovery.

The sync policy is `always`. Existing configurations with `everysec` also sync each write. The AOF grows with each write, including deletes. Snapshot recovery and log compaction are future milestones.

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
