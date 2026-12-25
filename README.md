# Relay

Relay is a Go project for building an in-memory key-value server inspired by Redis. It uses a custom RESP-inspired protocol and is not compatible with Redis clients.

## Status

Relay stores data in memory and recovers acknowledged writes from an append-only file (AOF). It supports standalone nodes, read-only replicas with incremental AOF sync and optional fenced failover, and static hash-slot clusters. Writable nodes outside static clustering support [Pub/Sub](docs/protocol.md#pubsub) and [transactions](docs/protocol.md#transactions). The dashboard is planned.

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

Relay supports strings, expiration, lists, sets, hashes, sorted sets, and exact cosine search over vectors. Requests can be pipelined on a connection. The CLI's interactive mode splits input on whitespace. Use the one-shot CLI or the Go SDK when a value contains spaces. [Protocol reference](docs/protocol.md)

## Go client

Import `github.com/PRAZPC/relay/pkg/relayclient`. Use `Dial` with a context and `Options`, then call `Ping`, `Set`, `Get`, `Del`, or `Exists`. Use `Do` for other commands. `Get` distinguishes missing keys from empty values, and the SDK returns server error replies as `CommandError`.

~~~go
client, err := relayclient.Dial(ctx, "127.0.0.1:7000", relayclient.Options{})
if err != nil {
    return err
}
defer client.Close()
return client.Set(ctx, "greeting", []byte("Hello Relay"))
~~~

For vector examples and secure, replicated, or sharded deployments, see the [protocol reference](docs/protocol.md#vectors) and [deployment guide](docs/DEPLOYMENT.md).

Set a 60-second expiration on the greeting, then check its remaining lifetime in milliseconds.

~~~sh
go run ./cmd/relay-cli 127.0.0.1:7000 EXPIRE greeting 60
go run ./cmd/relay-cli 127.0.0.1:7000 PTTL greeting
~~~

Add two items to a list and read them back.

~~~sh
go run ./cmd/relay-cli 127.0.0.1:7000 RPUSH queue first second
go run ./cmd/relay-cli 127.0.0.1:7000 LRANGE queue 0 -1
~~~

## Restart recovery

Relay creates `data/relay-1/relay.aof` by default. Restart with the same data directory to recover the database. Set `RELAY_DATA_DIR` or the JSON `data_dir` to keep separate logs for separate nodes. Only one Relay process can open a given AOF at a time. Set `RELAY_AOF_ENABLED=false` or the JSON `persistence.aof_enabled` field to `false` to start with an empty, memory-only database.

Writes sync to disk before Relay applies them and replies. Expiration deadlines are stored as absolute times, so time spent offline counts toward the TTL. Relay can replay a complete mutation that reached disk just before a crash, even if the client did not receive its reply. Recovery discards an incomplete final record and fails startup on a complete invalid record. If an append or sync fails, Relay rejects further writes until restart and logs the storage error. If rollback also fails, the outcome of the failed write can remain uncertain until recovery.

The sync policy is `always`. Existing configurations with `everysec` also sync each write. This version can replay existing AOF files. Compacted logs require snapshot support. Logs with writes from the expanded string commands require a version that supports those commands.

### Snapshot recovery and compaction

Run `go run ./cmd/relay-cli 127.0.0.1:7000 COMPACT` to replace the mutation history with a snapshot of the live dataset. Later writes append to the same file. Startup restores the snapshot and replays those writes. The snapshot preserves data types, binary values, and absolute expiration deadlines.

Automatic compaction uses the JSON `persistence.snapshot_interval_seconds` and `persistence.aof_rewrite_threshold_bytes` settings. The defaults are 300 seconds and 64 MiB of log growth since the last compaction in the current process. Either trigger can start compaction when the log has writes. Set a trigger to zero to disable it. Compaction pauses database operations while it writes and syncs a replacement file in the data directory.

## Dataset memory budget

Set `RELAY_MAX_MEMORY_BYTES` or the JSON `max_memory_bytes` field to a positive byte count. The default is 512 MiB. Each key is charged 64 bytes of estimated overhead plus its key length and payload. Collection charges also include estimated overhead per item. This budget covers stored data. The Go runtime, temporary command copies, connection buffers, and disk files have separate resource costs.

Set `RELAY_EVICTION_POLICY` or the JSON `eviction_policy` field to choose a policy. Relay reclaims expired keys first under every policy.

| Policy | Live keys eligible for eviction | Selection order |
|---|---|---|
| `noeviction` (default) | None | A write that still cannot fit returns `ERR memory limit exceeded`. |
| `allkeys-lru` | All keys except the key being written | Least recently accessed first. |
| `volatile-lru` | Keys with a deadline, except the key being written | Least recently accessed first. |
| `allkeys-lfu` | All keys except the key being written | Fewest accesses first, then least recently accessed. |
| `volatile-lfu` | Keys with a deadline, except the key being written | Fewest accesses first, then least recently accessed. |

String reads and writes and collection reads and writes count toward eviction priority. AOF replay reconstructs write accesses, while read accesses are lost on restart. Under pressure, Relay scans eligible keys and sorts them for the selected policy. If the eligible keys cannot free enough room, the write fails and those live keys are preserved.

Relay records the write and its evictions together in the AOF. Replay applies the recorded evictions regardless of the current policy. Relay versions without eviction support cannot open an AOF containing an eviction record. Lowering the budget preserves existing data. While a recovered dataset is over budget, reads, deletes, and replacements that use the same amount of space or less remain available. Expiration and deletes can bring usage back within the budget.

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

[Run the documentation locally](website/README.md) with the browser playground and architecture walkthroughs. These GitHub Pages links are expected paths pending deployment.

[Home](https://prazpc.github.io/relay/) · [Quick Start](https://prazpc.github.io/relay/quick-start/) · [Command Reference](https://prazpc.github.io/relay/commands/) · [Architecture](https://prazpc.github.io/relay/architecture/) · [Playground](https://prazpc.github.io/relay/playground/) · [Vector Search](https://prazpc.github.io/relay/vectors/) · [Roadmap](https://prazpc.github.io/relay/roadmap/) · [LLM Gateway proposal](https://prazpc.github.io/relay/roadmap/llm-gateway/)

- [Implementation status](docs/IMPLEMENTATION_STATUS.md)
- [Roadmap](docs/ROADMAP.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Protocol](docs/protocol.md)
- [Testing strategy](docs/TESTING.md)
- [Security policy](SECURITY.md)

## Security

Set `RELAY_PASSWORD` to require connection authentication. Configure a certificate and private key to use TLS. Report security issues through the [security policy](SECURITY.md).
