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

The TCP server parses array-of-bulk-string commands, runs them against one in-memory database, and sends protocol responses. The current command set is `PING`, `SET`, `GET`, `DEL`, `EXISTS`, and `QUIT`. Requests are handled serially per connection, which preserves reply order for pipelined requests. The server applies read/write deadlines, returns errors for malformed commands, and closes active connections during shutdown.

The database is memory-only. Data is lost on restart. The currently wired command set does not expose TTL, persistence, transactions, or data structures beyond strings. The interactive CLI uses whitespace splitting, so use command-line arguments or a protocol client for values containing spaces.

## Not working end to end yet

| Area | Current state | Work needed |
|---|---|---|
| TCP server | Supports the current single-node command set and pipelined requests. | Add configurable limits/timeouts and broader operational coverage. |
| Command engine | Supports `PING`, `SET`, `GET`, `DEL`, and `EXISTS`; `QUIT` is handled by the connection layer. | Expand the command matrix and document command semantics. |
| Data store | String commands are available over TCP; other data-structure packages are not. | Add network commands and integration tests for each type. |
| Expiration and eviction | Lazy expired-key cleanup is applied by database reads, existence/type checks, key count, and key listing. | Expose TTL commands and integrate eviction with writes and configured memory limits. |
| Persistence | AOF and snapshot code exists. | Integrate startup/replay and writes; prove restart recovery and corruption handling. |
| Replication | Replication package exists. | Connect it to writes and node startup; test reconnect, offsets, and failure behavior. |
| Pub/Sub and transactions | Separate modules exist. | Integrate with per-client server state and verify concurrency/semantics. |
| Cluster | Slot calculation and state types exist. | Implement routing, migration with key transfer, and multi-node tests. |
| Admin API | Handler and metrics types exist. | Start and wire the HTTP service to live node state; add endpoint tests and access controls. |
| Dashboard | Only package/config files are present; no app pages or UI source are checked in. | Build the actual dashboard and connect it to the admin API, or keep it marked planned. |
| Deployment | A root Compose file exists. | Add/verify the Docker build definition and ensure documented deployment files exist. |

## Automation and contributor workflow

- CI now runs on pushes to `master` or `main` and on pull requests targeting any branch. It checks Go formatting, build, tests, race behavior, vet, and Go dependency vulnerabilities.
- Dashboard CI is deferred because the dashboard has no application source and no pnpm lockfile.
- Dependabot is configured for GitHub Actions, Go modules, and dashboard npm dependencies; updates are grouped and limited to one open version-update PR per ecosystem.
- CODEOWNERS routes review requests to `@PRAZPC`; contributor expectations, Code of Conduct, and Copilot review guidance are checked in.
- Required status checks, pull request rules, Dependabot alerts, and Copilot review availability are GitHub repository settings. See [REPOSITORY_SETTINGS.md](REPOSITORY_SETTINGS.md); those settings have not been verified or changed from this checkout.

## Testing evidence

Parser, storage, CLI, and TCP server integration tests exist. The server tests cover command execution, pipelined ordering, error replies, `QUIT`, binary-safe values, and shutdown with an idle client. The documented test strategy includes recovery, chaos, and performance tests, but those plans should not be read as completed coverage. The suite passed using the available Go 1.21 toolchain with a temporary module-file override; the repository requires Go 1.22, which was unavailable in the environment.

## Current focus

**Milestone 3: contributor and merge workflow — in progress.** The repository-side CI, Dependabot, ownership, conduct, and Copilot guidance are prepared. GitHub branch rules and security settings still need admin configuration. The single-node path is working for the initial command set; persistence, recovery, and the other remaining items above are still planned.

See [ROADMAP.md](ROADMAP.md) for the staged plan.
