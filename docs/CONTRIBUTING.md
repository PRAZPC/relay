# Contributing to Relay

Thank you for your interest in contributing to Relay!

## Development Setup

1. Install prerequisites:
   - Go 1.22 or later
   - Node.js LTS and pnpm
   - Docker and Docker Compose

2. Clone the repository:
   ```bash
   git clone https://github.com/PRAZPC/relay.git
   cd relay
   ```

3. Install dependencies:
   ```bash
   go mod tidy
   cd dashboard && pnpm install
   ```

4. Run the server:
   ```bash
   make run
   ```

## Running Tests

```bash
# Run all tests
go test ./...

# Run with race detector
go test -race ./...

# Run fuzz tests
go test -fuzz=FuzzParseFrame -fuzztime=120s ./internal/protocol
```

## Code Style

- Use `gofmt` for Go code (enforced by CI)
- Use `golangci-lint` for linting
- Follow standard Go project layout
- Write unit tests for new functionality
- Use descriptive commit messages

## Commit Messages

We use conventional commits:
- `feat:` for new features
- `fix:` for bug fixes
- `docs:` for documentation
- `test:` for tests
- `refactor:` for refactoring
- `perf:` for performance improvements
- `chore:` for maintenance

## Pull Requests

1. Create a feature branch
2. Make atomic commits
3. Add/update tests
4. Update documentation
5. Submit PR with description

## Reporting Issues

Open an issue with:
- Description of the problem
- Steps to reproduce
- Expected vs actual behavior
- Environment details