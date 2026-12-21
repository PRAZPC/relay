# Relay Roadmap

This roadmap is forward-looking. It does not claim that a phase is complete merely because related packages or documentation exist. A milestone is complete when the feature works through the intended user-facing interface and has tests and documentation for its behavior.

## Milestones

### 1. Accurate status and working single-node path — Complete

- Project claims now match the implementation.
- TCP server, protocol parsing, command dispatch, storage, and response encoding are connected for `PING`, `SET`, `GET`, `DEL`, `EXISTS`, and `QUIT`.
- Per-connection pipelining, command errors, deadlines, binary-safe values, and orderly shutdown have integration coverage.

### 2. Single-node correctness and durability — In progress

- Complete for `SET` and `DEL`: synced append-only writes, startup replay, process-kill recovery, incomplete-tail recovery, and corruption checks.
- Complete key expiration with `EXPIRE`, `PEXPIRE`, `TTL`, `PTTL`, and `PERSIST`, bounded cleanup, and TTL recovery.
- Enforce the dataset budget with `noeviction`, LRU, and LFU, including policies limited to keys with deadlines.
- Expose lists, sets, hashes, and sorted sets with durable writes and TTL support.
- Recover live snapshots and compact the append-only log on demand or automatically.
- Support conditional and expiring `SET`, atomic `MSET`, `MGET`, `INCR`, `DECR`, `APPEND`, and `STRLEN`.

### 3. Contributor and merge workflow — In progress

- [x] Run CI on pushes to the current `master` branch and on pull requests to any branch.
- [x] Add Go format, build, test, race, vet, and vulnerability checks.
- [x] Group Dependabot updates and cap open version-update PRs at one per ecosystem.
- [x] Add CODEOWNERS, a Code of Conduct, contributor guidance, and Copilot review instructions.
- [ ] Configure required checks and pull request rules for `master` in GitHub repository settings.
- [ ] Enable Dependabot alerts/security updates and, if available, Copilot code review in repository settings.
- [ ] Add routine issue/PR triage automation after maintainers settle the labeling and close policies.
- [x] Keep AI review advisory; maintainers remain responsible for approvals and merges.

Dashboard CI is deferred until dashboard application source and a package lockfile are checked in.

### 4. Complete user-facing tools

- Implement the dashboard against the live admin API, or remove claims that it is available until then.
- Extend the working Go SDK and CLI as command coverage grows.
- Make Docker build and documented Compose deployment paths work from a clean checkout.
- Add a repeatable demo and benchmark methodology.

### 5. Distributed feature validation

- Incremental replication reports lag and replica status over TCP.
- Prepare a replica checkpoint for operator-controlled promotion.
- Support opt-in automatic failover to a designated replica with external fencing.
- Support node-local Pub/Sub over TCP, with bounded delivery queues and disconnect cleanup.
- Support connection-scoped transactions, optimistic key watches, and atomic AOF recovery and replication.
- Support offline slot migration with resumable AOF transfers and static slot owner overrides.
- Add online slot migration with coordinated routing updates.
- Document the consistency and availability tradeoffs before describing these features as supported.

### 6. Release readiness

- Complete security review, limits, observability, and operational documentation.
- Verify release artifacts across supported platforms.
- Publish a release only after the supported single-node workflows are reproducible and tested.

## Definition of done

For each milestone, update [IMPLEMENTATION_STATUS.md](IMPLEMENTATION_STATUS.md), add tests at the appropriate level, document user-visible behavior and limitations, and verify the documented commands from a clean checkout. Planned tests or package presence alone do not count as completion.
