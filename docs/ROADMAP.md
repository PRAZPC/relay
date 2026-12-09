# Relay Roadmap

This roadmap is forward-looking. It does not claim that a phase is complete merely because related packages or documentation exist. A milestone is complete when the feature works through the intended user-facing interface and has tests and documentation for its behavior.

## Milestones

### 1. Accurate status and working single-node path — Current

- Keep project claims aligned with the implementation.
- Connect the TCP server to protocol parsing, command dispatch, storage, and response encoding.
- Start with a small, documented command set and validate errors, timeouts, pipelining, and shutdown.
- Add integration tests that exercise commands through a live server connection.

### 2. Single-node correctness and durability

- Fix and test TTL, eviction, and data-structure edge cases.
- Integrate AOF writes, startup replay, snapshots, and recovery.
- Add crash/restart and malformed/corrupt persistence tests.
- Document durability guarantees and their limits.

### 3. Contributor and merge workflow

- Align CI triggers with the repository's actual default branch.
- Make Go and dashboard CI reproducible from a clean checkout.
- Add required merge checks, security scanning, ownership guidance, and a code of conduct.
- Add low-risk bots for dependency updates and routine issue/PR triage.
- Define any AI review bot as advisory; keep maintainers responsible for approval and merge decisions.

### 4. Complete user-facing tools

- Implement the dashboard against the live admin API, or remove claims that it is available until then.
- Verify the Go client and CLI against the running server.
- Make Docker build and documented Compose deployment paths work from a clean checkout.
- Add a repeatable demo and benchmark methodology.

### 5. Distributed feature validation

- Wire replication to actual writes and test synchronization, reconnect, lag, and primary failure.
- Integrate Pub/Sub and transactions with client lifecycle and test expected semantics.
- Implement cluster routing and key migration, including interruption and recovery behavior.
- Document the consistency and availability tradeoffs before describing these features as supported.

### 6. Release readiness

- Complete security review, limits, observability, and operational documentation.
- Verify release artifacts across supported platforms.
- Publish a release only after the supported single-node workflows are reproducible and tested.

## Definition of done

For each milestone, update [IMPLEMENTATION_STATUS.md](IMPLEMENTATION_STATUS.md), add tests at the appropriate level, document user-visible behavior and limitations, and verify the documented commands from a clean checkout. Planned tests or package presence alone do not count as completion.
