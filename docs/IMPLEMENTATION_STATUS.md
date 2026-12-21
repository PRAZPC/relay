# Relay Implementation Status

This document describes the checked-in project state. A package or design document existing does not mean its feature works through the running server. Relay is an early-stage prototype and is not ready for production use.

## Working foundations

- Go module, configuration loader, example JSON configuration, Makefile, and structured logging setup.
- RESP-inspired frame parser and encoder, with protocol documentation, bounded frame parsing, and parser tests.
- CLI source for sending protocol commands and an interactive mode. The CLI preserves the case of keys and values.
- In-memory storage and separate modules for strings, lists, sets, hashes, sorted sets, expiration, and eviction.
- Separate packages for AOF, replication, Pub/Sub, transactions, cluster slots, admin metrics, and a Go client.
- GitHub Actions workflows for Go build/test/race/vet/format checks and Go vulnerability scanning.
- Dependabot updates grouped by ecosystem with a one-PR limit per ecosystem.
- License, security policy, contributing guide, issue templates, PR template, CODEOWNERS, Code of Conduct, and Copilot review instructions.

These are code and repository foundations. Most packages do not yet have integration coverage proving that they work together as a usable database.

## Working single-node command path

The TCP server parses array-of-bulk-string commands, runs them against one in-memory database, and sends protocol responses. It supports basic string and key operations, [collections](protocol.md#collections), and [key expiration](protocol.md#key-expiration). Requests are handled serially per connection, which preserves reply order for pipelined requests. The server applies read/write deadlines, returns errors for malformed commands, and closes active connections during shutdown.

The server syncs writes and expiration changes to an append-only file by default and replays it before accepting clients. The interactive CLI uses whitespace splitting, so use command-line arguments or a protocol client for values containing spaces.

## Not working end to end yet

| Area | Current state | Work needed |
|---|---|---|
| TCP server | Supports the current single-node command set and pipelined requests. | Add configurable limits/timeouts and broader operational coverage. |
| Command engine | Supports string, key, expiration, and collection commands over TCP, including conditional writes and atomic transactions. | Measure latency and resource use for larger batches. |
| Data store | Strings, lists, sets, hashes, and sorted sets are available over TCP. | Improve large collection operations. |
| Vector search | Durable fixed-dimension vector indexes provide exact cosine similarity search. | Measure throughput on larger indexes. |
| Go SDK and CLI | The SDK sends binary-safe commands with context cancellation, TLS, and authentication. The CLI uses the SDK. | Add cluster-aware connection routing. |
| Authentication and TLS | Shared-password authentication and configurable TLS work on the TCP listener. | Add identities and per-command access controls. |
| Expiration and eviction | TTL commands work over TCP. Relay removes expired keys during access and through bounded background cleanup. The dataset budget supports `noeviction`, LRU, and LFU, including policies limited to keys with deadlines. | Measure accounting and eviction behavior on larger datasets. |
| Persistence | Synced AOF writes and startup replay cover strings, collections, deletes, expiration deadlines, and evictions. Compaction replaces mutation history with a snapshot and recovery replays later writes. | Measure compaction pauses on larger datasets. |
| Replication | Read-only replicas resume from an AOF cursor, report lag, and support manual promotion and opt-in automatic failover with external fencing. | Client rediscovery and failback are operator-managed. |
| Pub/Sub | Exact and glob subscriptions, publishing, and unsubscribe work over TCP on writable nodes outside static clustering. Per-connection queues bound slow subscribers. | Add a streaming subscription API to the Go SDK and CLI. |
| Transactions | Writable nodes outside static clustering support `MULTI`, `EXEC`, `DISCARD`, `WATCH`, and `UNWATCH`. Successful mutations commit and replicate as one AOF record. | Add transaction helpers to the Go SDK. |
| Cluster | Static hash-slot routing supports per-slot overrides. An offline tool moves a slot between AOFs and can resume an interrupted transfer. | Add online migration, membership changes, and cluster failover. |
| Admin API | Handler and metrics types exist. | Start and wire the HTTP service to live node state; add endpoint tests and access controls. |
| Dashboard | Only package/config files are present; no app pages or UI source are checked in. | Build the actual dashboard and connect it to the admin API, or keep it marked planned. |
| Deployment | A root Compose file exists. | Add/verify the Docker build definition and ensure documented deployment files exist. |

## Automation and contributor workflow

- CI runs on pushes to `master` and `main`, on pull requests targeting any branch, and on manual dispatch. It checks Go formatting, build, tests, race behavior, vet, and Go dependency vulnerabilities.
- Dashboard CI is deferred because the dashboard has no application source and no pnpm lockfile.
- Dependabot is configured for GitHub Actions, Go modules, and dashboard npm dependencies; updates are grouped and limited to one open version-update PR per ecosystem.
- CODEOWNERS routes review requests to `@PRAZPC`; contributor expectations, Code of Conduct, and Copilot review guidance are checked in.
- Required status checks, pull request rules, Dependabot alerts, and Copilot review availability are configured on GitHub. See [Repository settings](REPOSITORY_SETTINGS.md).

## Testing evidence

Parser, storage, CLI, command engine, AOF, and TCP server integration tests exist. The server tests cover command execution, pipelined ordering, error replies, `QUIT`, binary-safe values, shutdown with an idle client, and recovery from a killed server process. Distributed failure and performance tests are planned.

## Current focus

**Milestone 2, single-node correctness and durability, is in progress.** Relay recovers strings, collections, expiration deadlines, and write-triggered evictions from snapshots and later writes. Expanded string commands use the same memory and durability guarantees. Performance work remains.

**Milestone 3, contributor and merge workflow, is in progress.** The CI, Dependabot, ownership, conduct, and Copilot guidance are in place. GitHub branch rules and security settings are tracked in the roadmap.

See [ROADMAP.md](ROADMAP.md) for the staged plan.
