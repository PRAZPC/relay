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

Relay supports `PING`, `SET`, `GET`, `DEL`, `EXISTS`, `QUIT`, and the [key expiration commands](docs/protocol.md#key-expiration). Requests can be pipelined on a connection. The CLI's interactive mode splits input on whitespace. Use the one-shot CLI or a protocol client when a value contains spaces.

Set a 60-second expiration on the greeting, then check its remaining lifetime in milliseconds.

~~~sh
go run ./cmd/relay-cli 127.0.0.1:7000 EXPIRE greeting 60
go run ./cmd/relay-cli 127.0.0.1:7000 PTTL greeting
~~~

## Restart recovery

Relay creates `data/relay-1/relay.aof` by default. Restart with the same data directory to recover the database. Set `RELAY_DATA_DIR` or the JSON `data_dir` to keep separate logs for separate nodes. Only one Relay process can open a given AOF at a time. Set `RELAY_AOF_ENABLED=false` or the JSON `persistence.aof_enabled` field to `false` to start with an empty, memory-only database.

Writes sync to disk before Relay applies them and replies. Expiration deadlines are stored as absolute times, so time spent offline counts toward the TTL. Relay can replay a complete mutation that reached disk just before a crash, even if the client did not receive its reply. Recovery discards an incomplete final record and fails startup on a complete invalid record. If an append or sync fails, Relay rejects further writes until restart and logs the storage error. If rollback also fails, the outcome of the failed write can remain uncertain until recovery.

The sync policy is `always`. Existing configurations with `everysec` also sync each write. The AOF grows with each write, including deletes. Snapshot recovery and log compaction are future milestones.

## Dataset memory budget

Set `RELAY_MAX_MEMORY_BYTES` or the JSON `max_memory_bytes` field to a positive byte count. The default is 512 MiB. Each stored string is charged its key length, value length, and 64 bytes of estimated overhead. This budget covers the dataset. The Go runtime, connection buffers, and disk files have separate resource costs.

Relay supports the `noeviction` policy. It reclaims expired keys when a growing write needs space and returns `ERR memory limit exceeded` if the write still cannot fit. Replaying an existing AOF preserves its data even when you lower the budget. While the recovered dataset is over budget, reads, deletes, and replacements that use the same amount of space or less are still available.

## Build and test

From the repository root:

```sh
go build ./...
go test ./...
go test -race ./...
go vet ./...
```

Tests cover selected packages and the current TCP command path.

## Contributing and license

Relay is released under the [MIT License](LICENSE). See [Contributing](docs/CONTRIBUTING.md) for setup, tests, and pull requests.

## Documentation

- [Implementation status](docs/IMPLEMENTATION_STATUS.md)
- [Roadmap](docs/ROADMAP.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Protocol](docs/protocol.md)
- [Testing strategy](docs/TESTING.md)
- [Security policy](SECURITY.md)

## Security

Relay does not currently provide authentication or TLS. Do not expose it to untrusted networks or use it to store important data. Report security issues according to [SECURITY.md](SECURITY.md).
