# Relay Implementation Status

This document describes the checked-in project state. A package or design document existing does not mean its feature works through the running server. The server currently accepts TCP connections, but connection handling does not parse requests or execute commands. Relay is an early-stage prototype and is not ready for production use.

## Working foundations

- Go module, configuration loader, example JSON configuration, Makefile, and structured logging setup.
- RESP-inspired frame parser and encoder, with protocol documentation and parser tests.
- CLI source for sending protocol commands and an interactive mode.
- In-memory storage and separate modules for strings, lists, sets, hashes, sorted sets, expiration, and eviction.
- Separate packages for AOF, replication, Pub/Sub, transactions, cluster slots, admin metrics, and a Go client.
- GitHub Actions workflow files for build/test/race/vet and releases, plus Dependabot configuration.
- License, security policy, contributing guide, issue templates, PR template, and project documentation.

These are code and repository foundations. Most packages do not yet have integration coverage proving that they work together as a usable database.

## Not working end to end yet

| Area | Current state | Work needed |
|---|---|---|
| TCP server | Accepts connections; handler is a placeholder and closes them. | Parse requests, execute commands, encode replies, handle pipelining and shutdown. |
| Command engine | `Execute` is a stub. | Wire command parsing, validation, storage, and response types. |
| Data store | Data-structure packages exist; they are not accessible through the server. | Define command behavior and test it through the network interface. |
| Expiration and eviction | Dedicated packages exist. | Verify correctness and integration with key reads/writes and memory limits. |
| Persistence | AOF and snapshot code exists. | Integrate startup/replay and writes; prove restart recovery and corruption handling. |
| Replication | Replication package exists. | Connect it to writes and node startup; test reconnect, offsets, and failure behavior. |
| Pub/Sub and transactions | Separate modules exist. | Integrate with per-client server state and verify concurrency/semantics. |
| Cluster | Slot calculation and state types exist. | Implement routing, migration with key transfer, and multi-node tests. |
| Admin API | Handler and metrics types exist. | Start and wire the HTTP service to live node state; add endpoint tests and access controls. |
| Dashboard | Only package/config files are present; no app pages or UI source are checked in. | Build the actual dashboard and connect it to the admin API, or keep it marked planned. |
| Deployment | A root Compose file exists. | Add/verify the Docker build definition and ensure documented deployment files exist. |

## Automation and contributor workflow

- CI is configured for the `main` branch, while the inspected checkout is on `master`; confirm the repository default branch and align workflow triggers.
- Dashboard CI expects a pnpm lockfile, which is not currently checked in.
- Dependabot is configured for GitHub Actions, Go modules, and dashboard npm dependencies.
- Repository settings such as required checks and branch protection are not represented in the code and need to be reviewed on GitHub.
- No `CODEOWNERS` or `CODE_OF_CONDUCT.md` is currently present.

## Testing evidence

Parser, storage, and CLI test files exist. The documented test strategy includes integration, recovery, chaos, and performance tests, but those test plans should not be read as completed coverage. There is not yet a TCP command integration test demonstrating a usable server workflow. This review did not run the test suite.

## Current milestone

**Milestone 1: truthful project status and working single-node command path.** The status documentation has been reconciled. The remaining milestone work is to connect the server, parser, command engine, storage, and encoder, then cover that path with integration tests.

See [ROADMAP.md](ROADMAP.md) for the staged plan.
