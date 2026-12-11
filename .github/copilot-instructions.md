# Relay review and coding guidance

- Read `docs/IMPLEMENTATION_STATUS.md` and `docs/ROADMAP.md` before changing or reviewing feature behavior. Relay currently exposes only the documented single-node commands; the presence of a package does not mean a feature is integrated.
- Keep protocol handling binary-safe and bounded. Preserve request/reply order for commands sent on one TCP connection.
- Validate command arity and argument types at the public command boundary. Return protocol errors for invalid requests rather than panicking or silently succeeding.
- Keep key expiration behavior consistent across reads, existence checks, deletes, type queries, counts, and listings.
- Add focused tests for behavior changes, including TCP integration coverage when changing the client/server path. Run `gofmt`, `go test ./...`, and `go vet ./...` when the environment supports the repository's Go version.
- Avoid adding dependencies without a clear need. Explain protocol, persistence, or consistency changes in the relevant docs.
- Treat AI review findings as suggestions for maintainers to verify. Do not bypass required checks, claim tests were run when they were not, or approve/merge a change on behalf of a human maintainer.
