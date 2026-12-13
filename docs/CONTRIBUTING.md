# Contributing to Relay

Thanks for considering a contribution. Relay is an early-stage project; check [Implementation Status](IMPLEMENTATION_STATUS.md) and [Roadmap](ROADMAP.md) before starting work so you know which features are usable and which are still planned.

## Development setup

Use Go 1.22 or later. Relay runs as a single node with append-only recovery enabled by default. See the [README](../README.md#run-relay) for the supported commands.

```bash
git clone https://github.com/PRAZPC/relay.git
cd relay
go test ./...
go run ./cmd/relay-server
```

In a second terminal, try a command:

```bash
go run ./cmd/relay-cli 127.0.0.1:7000 PING
go run ./cmd/relay-cli 127.0.0.1:7000 SET greeting "Hello Relay"
go run ./cmd/relay-cli 127.0.0.1:7000 GET greeting
```

## Before opening a pull request

- Format Go changes with `gofmt`.
- Run `go test ./...` and `go vet ./...`.
- Run `go test -race ./...` for changes that affect concurrency or shared state.
- Add or update tests for behavior changes. Use TCP integration tests for changes to request handling or command behavior.
- Update the docs when user-visible behavior, guarantees, or limitations change.
- Keep each pull request focused and explain the reason for the change.

CI runs formatting, build, tests, the race detector, vet, and a Go vulnerability scan. Dashboard CI is deferred until the dashboard has application source and a checked-in lockfile.

## Pull requests and reviews

Use the pull request template. Maintainers review behavior, tests, documentation, and compatibility before merging. Automated checks and AI-assisted review can identify issues, but they do not replace maintainer review or authorize a merge. Do not include credentials, private data, or generated binaries in a pull request.

The repository uses CODEOWNERS to request review from the project owner. Branch protection and required status checks are configured in GitHub repository settings; see [Repository Settings](REPOSITORY_SETTINGS.md).

## Commit messages

Use a short, descriptive subject. Conventional prefixes are welcome, for example `feat:`, `fix:`, `docs:`, `test:`, `refactor:`, and `chore:`.

## Reporting issues

Search existing issues first. Include a concise description, steps to reproduce, expected and actual behavior, Go version, operating system, and relevant logs with secrets removed. For security reports, follow [SECURITY.md](../SECURITY.md) rather than opening a public issue.

## Community expectations

All contributors are expected to follow the [Code of Conduct](../CODE_OF_CONDUCT.md).
