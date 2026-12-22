# RELAY — MASTER GPT CODEX BUILD PROMPT

> **Purpose:** Give this entire document to GPT Codex as the master instruction for building Relay.  
> **Project:** Relay — a Redis/Kafka-inspired in-memory data store and lightweight message broker built from first principles.  
> **Backend:** Go  
> **Dashboard:** Next.js + TypeScript  
> **Local deployment:** Docker Compose  
> **Cloud deployment goal:** $0 using eligible free tiers only  
> **Repository:** `relay`  
> **Important:** This is an ambitious, multi-stage systems project. Build it in tested, reviewable increments. Do not create a superficial prototype that claims to implement features it does not actually support.

---

# PART 1 — MASTER PROMPT (PASTE INTO CODEX)

You are acting as a **senior systems engineer, distributed-systems engineer, Go engineer, frontend engineer, test engineer, and technical lead**. Your job is to design and implement **Relay**, a serious educational distributed in-memory database and message broker.

Do not treat this as a generic CRUD application. The most important work is the correctness of the custom TCP protocol, data structures, storage engine, persistence, replication, concurrency model, failure handling, and observability. The frontend must expose real system state; it must not be a disconnected mock dashboard pretending to control a database.

## 1. Mission

Build a Redis/Kafka-inspired system from first principles with:

- A custom RESP-inspired, binary-safe protocol over TCP.
- Multiple concurrent client connections and ordered pipelined responses.
- Strings, lists, sets, hashes, and sorted sets.
- TTL with lazy and active expiration.
- Memory accounting, max-memory enforcement, and LRU/LFU/no-eviction policies.
- Append-only-file (AOF) persistence, snapshots, crash recovery, and AOF rewrite/compaction.
- Primary-to-replica streaming, replication offsets, full and partial synchronization, lag detection, and controlled manual failover.
- Pub/Sub with channel and pattern subscriptions, bounded subscriber queues, and backpressure.
- Single-shard `MULTI`/`EXEC` transactions and `WATCH`-based optimistic concurrency.
- Hash-slot-based sharding, node routing, slot migration, and rebalancing.
- A Go CLI, client library, and benchmark runner.
- A Next.js management console with keyspace, live commands, replication topology, memory, cluster slots, Pub/Sub, and benchmark visualizations.
- Reproducible local multi-node deployment and a documented no-cost hosted demonstration.

The project should be technically credible and portfolio-ready. Correctness, transparent limitations, clear documentation, tests, benchmarks, and reproducible demonstrations matter more than a large feature checklist.

## 2. First action: inspect before changing anything

Before writing code:

1. Inspect the current working directory, existing files, `git status`, current branches, remotes, and existing Go/Node tooling.
2. Look for the existing `RELAY_PROJECT_GUIDE.md` supplied with this project. It may be in the workspace root, `docs/`, or `/mnt/data/RELAY_PROJECT_GUIDE.md` if that path is mounted in the environment.
3. Read the entire guide. It is the primary specification for protocol, command semantics, repository structure, roadmap, testing, and demo behavior.
4. If the guide is not available, do not pretend to have read it. Create `docs/PROJECT_SPEC.md` from this master prompt and record unresolved design decisions in ADRs.
5. Do not overwrite, delete, or reinitialize an existing project without inspecting it.
6. Do not overwrite an existing Git remote or push to a remote that does not belong to this project.
7. Identify which milestones are actually implemented. Do not mark incomplete work as complete just because files exist.

After inspection, write a concise implementation plan to `docs/IMPLEMENTATION_STATUS.md`, including:

- Current state.
- Existing features verified by tests.
- Missing features.
- The next milestone to implement.
- Risks and design decisions.
- Exact test commands that will be run.

Do not stop after writing a plan. Implement the highest-priority incomplete milestone in the current task, run tests, and report the actual result.

## 3. Critical repository-history and attribution rules

Create a professional Git repository and maintain a clear, credible development history.
Instead:

- Create a **six-month development roadmap** with realistic monthly milestones and measurable outcomes. Label it as a plan, not a record of completed work.
- Create real issues or a milestone checklist for the work still to be done, if GitHub CLI access is available.
- Use small, meaningful, atomic commits as implementation progresses.
- Commit only code and documentation that actually exist and have passed the stated checks.
- Use conventional commit messages, for example:
  - `chore(repo): initialize Go workspace and project tooling`
  - `docs(architecture): document shard execution model`
  - `feat(protocol): add binary-safe RESP-inspired frame parser`
  - `test(protocol): cover malformed and truncated frames`
  - `feat(storage): implement string commands`
  - `feat(persistence): add append-only log recovery`
  - `feat(replication): stream ordered primary mutations`
  - `feat(console): add live node overview`
- Never make a commit message claim a feature is complete if it is partial or only scaffolded.
- Preserve the Git identity already configured in the environment. Do not invent an author identity or attribute commits to OpenAI, Codex, or another person. If no author identity is configured, ask the project owner to configure their own Git name and email before creating commits.
- Never amend, squash, rebase, or rewrite published history unless the user explicitly requests it.
- Before each commit, inspect `git diff`, `git status`, and the test results. Never stage secrets, `.env` files, cloud credentials, local databases, benchmark output containing private data, or generated binaries.
- Keep `CHANGELOG.md` truthful. Record releases when they are actually made.

The desired impression should come from engineering quality, real incremental work, thoughtful documentation, meaningful tests, architecture decisions, and a clear roadmap—not false timestamps.

## 4. Git repository setup

Use repository name `relay`.

If the directory is not already a Git repository:

1. Initialize Git.
2. Add `.gitignore` before adding generated files.
3. Add `LICENSE` (MIT is the default unless an existing license or user instruction says otherwise).
4. Add `README.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md`, `CHANGELOG.md`, and `docs/`.
5. Create an initial commit only after checking the repository contents and author identity.

If GitHub CLI (`gh`) is installed and authenticated:

1. Determine the authenticated GitHub account using `gh api user`.
2. Check whether that account already has a repository named `relay`.
3. If no repository exists, create `relay` as a public portfolio repository only after verifying that no secrets, personal data, credentials, or private files are included.
4. Add `origin` only if no conflicting origin exists.
5. Push only the actual current branch and current truthful history.
6. If the repository already exists, inspect it before deciding whether it is the correct remote. Never overwrite it.

If `gh` is unavailable or not authenticated, create the local repository and provide the exact commands the owner can run later. Do not claim that a remote repository was created or pushed unless the command succeeded.

Suggested default branch: `main`.

## 5. Technical stack and architectural decisions

Use these defaults unless the existing project or a documented ADR justifies a change:

### Backend

- Go (current stable release available in the environment; pin it in `go.mod` and CI).
- Standard library for TCP, HTTP, synchronization, binary encoding, checksums, and testing wherever practical.
- `net` for TCP connections.
- `net/http` for the admin API.
- `context` for cancellation and graceful shutdown.
- `sync`, `sync/atomic`, and channels for concurrency primitives.
- `encoding/binary` for binary metadata.
- `hash/crc32` or another documented checksum for persistence records.
- `pprof` for local profiling, disabled or protected in public deployments.
- Keep external dependencies minimal and justified.

### Frontend

- Next.js with TypeScript and the App Router.
- Tailwind CSS for styling.
- Recharts or Apache ECharts for charts.
- A typed API client and typed data models.
- Server-Sent Events (SSE) for one-way live telemetry initially. Use WebSockets only when bidirectional interaction is truly needed.
- Playwright for end-to-end tests where feasible.

### Tooling

- Docker and Docker Compose.
- GitHub Actions for CI.
- `golangci-lint` only if configured reproducibly and the selected rules are appropriate.
- `go test`, `go test -race`, `go vet`, and Go fuzz tests.
- `pnpm` or `npm`; choose one package manager and commit its lockfile. Do not mix package managers.

### Architectural principles

1. Correctness before throughput.
2. Binary-safe protocol framing; never assume payloads are UTF-8.
3. Bounded memory for every client buffer, queue, and parser allocation.
4. One explicit serialization point for each shard's mutations.
5. Ordered replication records and clearly defined acknowledgement semantics.
6. Persistence writes must have documented ordering and fsync behavior.
7. Do not acknowledge writes as durable unless the configured durability policy has been satisfied.
8. AOF and snapshots must be recoverable after partial writes and process crashes.
9. Replication consistency and failover limitations must be explicit.
10. The admin API must never expose unsafe internal pointers or mutable store objects.
11. The dashboard must show actual metrics from the admin API when connected.
12. Every incomplete, experimental, or simulated feature must be labeled honestly.

## 6. Scope and build order

Implement these stages in order. Do not start distributed features before single-node correctness is reliable.

### Stage A — Repository and first vertical slice

- Repository structure and docs.
- Go module and build/test commands.
- Configuration loader and validation.
- Graceful TCP listener lifecycle.
- Protocol parser and encoder.
- PING/ECHO/INFO/QUIT or equivalent diagnostic commands.
- CLI client.
- Integration test that starts the server and connects over real TCP.

**Exit criteria:** a client can connect, send a complete request, receive a correctly framed response, disconnect cleanly, and send multiple pipelined requests with responses in order.

### Stage B — Storage engine

- Typed value model.
- Keyspace interface.
- Strings: `SET`, `GET`, `MSET`, `MGET`, `INCR`, `DECR`, `APPEND`, `STRLEN`.
- Lists: `LPUSH`, `RPUSH`, `LPOP`, `RPOP`, `LRANGE`, `LLEN`.
- Sets: `SADD`, `SREM`, `SISMEMBER`, `SMEMBERS`, `SCARD`.
- Hashes: `HSET`, `HGET`, `HMGET`, `HGETALL`, `HDEL`, `HLEN`.
- Sorted sets: `ZADD`, `ZREM`, `ZSCORE`, `ZRANK`, `ZRANGE`, `ZCARD`.
- Correct type errors and key deletion semantics.
- Shard execution model, initially one shard.

**Exit criteria:** command-level unit tests and protocol integration tests pass; data structures have documented deterministic ordering where required.

### Stage C — Expiration and memory

- `EXPIRE`, `PEXPIRE`, `TTL`, `PTTL`, `PERSIST`.
- Lazy expiration during key access.
- Active expiry loop with bounded work per cycle.
- Memory accounting with documented approximation boundaries.
- `maxmemory` configuration.
- LRU, LFU, and `noeviction` policies.
- Tests using an injectable clock; do not make TTL tests depend on long real sleeps.

**Exit criteria:** expired keys are never returned after expiration, active cleanup is bounded, and max-memory policy behavior is covered by deterministic tests.

### Stage D — Persistence

- Append-only operation log with versioned records, lengths, and checksums.
- Configurable fsync modes (for example: always, every-second, and OS/default policy) with precise documentation.
- Replay on startup.
- Detect and safely handle a truncated/corrupt final record; do not silently ignore corruption in the middle of a file.
- Periodic snapshots to a temporary file followed by atomic rename.
- Snapshot versioning and checksums.
- Recovery ordering between snapshots and AOF offsets.
- AOF rewrite/compaction using a safe temporary file and atomic swap.
- Crash-recovery and fault-injection tests.

**Exit criteria:** a test can write data, stop/restart the process, and verify logical equivalence. Tests cover truncation, corrupt checksums, snapshot swap, and replay ordering.

### Stage E — Client and benchmarks

- Go client library.
- CLI commands: connect, ping, get/set, info, config, and interactive shell.
- Pipelining support in the client.
- Benchmark CLI with configurable command mix, key count, value size, concurrency, duration, and pipeline depth.
- Report throughput, p50/p95/p99 latency, errors, and test configuration.
- Save benchmark results as JSON and render actual runs in the dashboard.

**Exit criteria:** benchmarks are reproducible and never report invented or hard-coded throughput.

### Stage F — Replication

- Primary and replica roles.
- Replication ID/epoch and monotonically increasing byte or operation offsets.
- Full synchronization using a snapshot plus an ordered mutation stream.
- Incremental synchronization using a bounded replication backlog.
- Replica acknowledgements and lag calculation.
- Reconnect and resynchronization behavior.
- Read-from-replica option with documented stale-read behavior.
- Manual failover as the initial safe failover mode.
- Fencing/epoch checks to prevent an old primary from accepting writes after a role change.
- Do not implement “automatic failover” using only heartbeats or a timeout. Automated election must wait for a separate consensus-backed design.

**Exit criteria:** integration tests run a primary and replica, verify ordered propagation, disconnect/reconnect, partial resync, lag reporting, and controlled manual promotion.

### Stage G — Pub/Sub and transactions

Pub/Sub:

- `PUBLISH`, `SUBSCRIBE`, `UNSUBSCRIBE`.
- Pattern subscriptions (for example glob-style patterns, with documented syntax).
- Per-subscriber bounded queues.
- Slow-consumer policy: drop, disconnect, or reject publication according to explicit configuration. Never allow unlimited queues.
- Cluster Pub/Sub behavior must be documented and tested.

Transactions:

- `WATCH`, `UNWATCH`, `MULTI`, `EXEC`, `DISCARD`.
- Queue commands during `MULTI`.
- Track per-key versions.
- Abort `EXEC` when a watched key version changes.
- Initially restrict atomic transactions to one shard/hash slot.
- Define command errors, queue errors, and transaction-abort semantics.

**Exit criteria:** concurrency tests verify optimistic locking; pub/sub tests cover fan-out, patterns, disconnects, and slow consumers.

### Stage H — Clustering and sharding

- Configurable hash slot count (use a documented fixed count, such as 16,384, if compatible with the chosen hash function).
- Deterministic slot calculation and optional hash tags.
- Slot-to-node ownership map with epoch/version.
- Client routing or MOVED/ASK-style redirection (Relay-specific response codes are acceptable; do not claim Redis compatibility).
- Cross-node request routing.
- Slot migration state machine with source, destination, and ownership transition.
- Rebalancing tools and a dry-run mode.
- Explicit behavior for multi-key operations crossing slots.
- Three-node local Docker Compose cluster.

**Exit criteria:** a three-node test cluster distributes slots, routes commands, migrates a slot, and verifies no key loss or duplicate ownership after a completed migration.

### Stage I — Admin API and management console

Build a read-oriented operational API first. Add authenticated control actions only after the read-only views are correct.

Backend endpoints should cover:

- `GET /health`
- `GET /api/v1/info`
- `GET /api/v1/stats`
- `GET /api/v1/memory`
- `GET /api/v1/keyspace` (paginated; never dump an unbounded keyspace)
- `GET /api/v1/keyspace/{key}` (safe representation; redact secrets if supported)
- `GET /api/v1/commands/recent`
- `GET /api/v1/replication`
- `GET /api/v1/cluster/slots`
- `GET /api/v1/pubsub/channels`
- `GET /api/v1/benchmarks`
- `GET /api/v1/events` (SSE)
- `GET /metrics` (Prometheus exposition format)

Use stable response envelopes, pagination, request IDs, timeouts, and explicit error codes. Do not add an endpoint that leaks full values by default. Make keyspace inspection configurable and bounded.

The dashboard must include:

1. Overview — node status, uptime, QPS, latency, connections, memory, key count, replication health.
2. Keyspace browser — search, type filter, TTL display, key detail, safe value preview, pagination.
3. Command stream — real-time command events, duration, shard, status, filtering, pause/resume.
4. Replication topology — primary/replica graph, offsets, lag, link state, role, last sync.
5. Cluster map — hash-slot ownership, node color/legend, migration state, node detail.
6. Pub/Sub inspector — channel list, subscriptions, message count, message preview, slow-consumer indicators.
7. Memory page — used/max memory, key count, expires, evictions, hit/miss, allocation trends.
8. Benchmark runner — command mix, concurrency, duration, pipeline depth, start/stop, live charts, result comparison.
9. Settings and connection status — API endpoint, selected node, auth state, data freshness, demo/live label.

Frontend requirements:

- High-quality dark operations-console design; dense but readable, not a generic template.
- Clear hierarchy, restrained accent colors, consistent spacing, accessible contrast, keyboard accessibility, responsive layout.
- Use realistic empty/loading/error states.
- Show stale/offline/disconnected states explicitly.
- Charts must come from actual API response data.
- Use mock/fixture data only in an explicit `DEMO MODE`, with a persistent visual label. Never mix fixture data with live data without labeling it.
- Do not fabricate “live” QPS, latency, topology, replication offsets, or benchmark results.
- Avoid a giant dashboard full of non-functional buttons. Every control must work or be marked disabled/coming soon.

### Stage J — Hardening and release

- Security review and threat model.
- Authentication and authorization.
- TLS guidance for external client connections.
- Parser limits and fuzz tests.
- DoS and backpressure tests.
- `go test -race ./...`.
- Benchmarks with reproducibility metadata.
- Docker images for supported architectures.
- Documentation, architecture diagrams, ADRs, demo scripts, release notes.
- End-to-end failure demonstration.

## 7. Protocol requirements

Implement a custom RESP-inspired protocol, not Redis RESP compatibility.

Recommended request encoding:

```text
*<argument-count>\r\n
$<byte-length>\r\n<raw-argument-bytes>\r\n
$<byte-length>\r\n<raw-argument-bytes>\r\n
...
```

The parser must:

- Parse lengths in bytes, not Unicode characters.
- Support zero-length and arbitrary binary-safe bulk arguments.
- Reject negative or unreasonable lengths unless a frame type explicitly defines them.
- Enforce max frame length, max argument count, and max total request size before allocating large buffers.
- Detect malformed CRLF delimiters, truncated frames, invalid integer fields, and overflows.
- Avoid unbounded recursion and uncontrolled allocation.
- Return structured protocol errors without panicking.
- Support multiple requests in one TCP read and incomplete frames split across TCP reads.
- Preserve command response order per client connection when pipelining is used.
- Apply read/write deadlines and handle clients that connect and send nothing.
- Have fuzz tests for parser input.

Use a documented response type set, at minimum simple string, error, integer, bulk string/null, and array. Define the null representation unambiguously. Keep the protocol versioned; add a HELLO or INFO handshake that reports protocol version and server version.

Do not use newline-delimited JSON as a substitute for the custom binary-safe protocol.

## 8. Data model and command semantics

Use a typed value representation with an explicit type tag, payload, expiration metadata, and memory estimate. Do not store every value as a string and fake collection support.

Define and test:

- Missing-key semantics.
- Wrong-type errors.
- Integer parsing and overflow.
- Duplicate member behavior.
- Set equality and deterministic output order (sort output if the protocol promises stable order).
- Sorted-set score ordering and tie-break behavior.
- Inclusive/exclusive range semantics.
- TTL preservation/removal rules on updates.
- Atomicity boundaries.

Use an interface between command execution and storage so the engine can be tested independently from TCP.

## 9. Concurrency model

Start with one shard. Each shard should have one clear mutation-ordering mechanism, such as a single owner goroutine/event loop receiving bounded command requests. Read paths must obey the same consistency contract and must not race with writes.

Requirements:

- No shared mutable map access without synchronization or shard ownership.
- Bounded work queues and clear overload responses.
- Backpressure when shard queues are full.
- Graceful cancellation and shutdown.
- Avoid goroutine leaks on client disconnect and server shutdown.
- Keep persistence and replication ordering aligned with the shard's mutation order.
- Run the race detector continuously as concurrency is introduced.

Do not claim that Go goroutines automatically make the database thread-safe.

## 10. Persistence correctness

Document the exact order for a write, AOF append, fsync, replication enqueue, and client acknowledgement. The selected durability mode determines which steps must complete before the acknowledgement.

AOF record requirements:

- Versioned record format.
- Length prefix and checksum.
- Sequence or replication offset.
- Safe handling of partial tail writes.
- Clear behavior for corrupted interior records (fail startup or enter a documented recovery mode; never silently skip arbitrary corruption).

Snapshot requirements:

- Versioned header.
- Record count or boundary metadata.
- Checksums.
- Temporary output and atomic rename.
- Snapshot sequence/offset.
- Recovery from snapshot plus subsequent AOF records without double-applying entries.

AOF rewrite requirements:

- Build a compact representation of current logical state.
- Capture concurrent writes safely using a cutover/sequence strategy.
- Never discard writes that occur during rewrite.
- Atomic replacement and recovery tests.

## 11. Replication correctness

Replication is ordered and offset-based.

- Full sync: snapshot plus a clearly defined point after which the incremental stream begins.
- Partial sync: replica presents replication ID/epoch and last applied offset; primary only resumes if the requested range is available and compatible.
- Acknowledgements advance only after replica application according to the configured semantics.
- Lag is based on offsets and/or heartbeat time, not just a green/red guess.
- Reconnect behavior is deterministic.
- Old-primary fencing is required before promotion can be considered safe.
- Manual failover must be an explicit operator action, with clear checks and warnings.
- An old primary must not resume writes after losing leadership.
- No consensus claims unless a consensus protocol is actually implemented and tested.

## 12. Transactions

Keep the first transaction implementation intentionally scoped:

- Transactions are atomic only within a single shard/hash slot.
- `WATCH` records key versions.
- Every mutation to a watched key increments or changes its version.
- `EXEC` validates watched versions before applying queued commands.
- If a watched key changed, return an abort result with no queued writes applied.
- Define behavior for key expiration and eviction affecting watched keys.
- Prevent commands that cannot safely run inside a transaction or document their behavior.

Do not advertise distributed ACID transactions.

## 13. Clustering and rebalancing

Use deterministic hash-slot assignment. Document the hash algorithm and hash-tag behavior. The initial implementation may use a stable CRC16 slot function, but tests must prove identical keys map to identical slots across processes and platforms.

Slot migration must be a state machine with states such as:

- stable on source;
- migration announced;
- keys being copied;
- writes forwarded or temporarily redirected;
- destination verified;
- ownership committed with a new epoch;
- source cleanup complete.

Provide dry-run output and metrics. Protect against two nodes believing they own the same slot after migration completion. Cross-slot multi-key commands must return a clear error unless a correct routing strategy is explicitly implemented.

## 14. Benchmarking and honest performance claims

The benchmark tool must measure the actual server over TCP. It must not benchmark an in-process map and label it Relay throughput.

Record:

- CPU model and core count if available.
- OS and architecture.
- Go version and Relay commit hash.
- Relay configuration.
- Dataset key count and value sizes.
- Operation mix.
- Concurrency and pipeline depth.
- Warm-up and measurement duration.
- Throughput, p50, p95, p99 latency, errors, and timeouts.

Do not compare Relay with Redis unless the comparison uses equivalent workloads, same hardware, reproducible configurations, and documents all differences. Never hard-code impressive benchmark values in the UI or README.

## 15. Security and safety

At minimum:

- Do not expose an unauthenticated writable database to the public internet.
- Admin API control endpoints require authentication and authorization.
- Read-only observability endpoints should expose only the minimum information needed.
- Bound request sizes, parser allocations, client connections, output buffers, event queues, and benchmark duration.
- Validate every config value and fail with a useful error.
- Do not store credentials in source control.
- Add `.env.example` with placeholders only.
- Add secret scanning or a manual pre-push secret check.
- Disable pprof in public mode or bind it to loopback/private networking.
- Use TLS for public TCP access or keep database TCP access private behind a VPN.
- Do not expose internal node ports publicly when the cluster can communicate over a private network.
- Protect destructive admin actions with explicit role checks and audit events.
- Document that this is an educational project, not a hardened production database.

## 16. Free deployment requirement — strict $0 budget

The project must be runnable locally for free and must have a documented free hosted demo path. **Do not select paid services, start paid trials, or create billable infrastructure.** Do not enter or use a payment method on the user's behalf. Do not upgrade an account. Before any cloud operation, verify the current official free-tier terms and ask the user before any action that could incur charges.

### Default hosting design

Use the following as the preferred plan, subject to checking current official terms at deployment time:

1. **Frontend:** Vercel Hobby plan for a personal project, or another genuinely free static/Next.js-compatible host. Keep the dashboard compatible with local hosting too.
2. **Runtime host:** Oracle Cloud Always Free Ampere A1 Compute, where eligible, for one ARM64 VM. The currently documented free allowance is equivalent to 2 OCPUs and 12 GB RAM. Free capacity may be unavailable in a region, and the account must stay within Always Free quotas.
3. **Node topology:** run three isolated Relay node containers on the same VM using Docker Compose. Make it clear in all documentation that this is a **single-host cluster simulation**, not three independent failure domains. Keep the full multi-node Compose configuration usable locally.
4. **Monitoring access:** prefer a Cloudflare Tunnel to expose only the HTTPS admin/monitoring API, or use another zero-cost secure tunnel after reviewing current terms. Do not expose the database's raw TCP ports through an HTTP tunnel.
5. **Private TCP access:** optionally use the Tailscale Personal plan for the owner to reach TCP nodes privately. Do not require visitors to join a private network to view a public portfolio demo.
6. **Public portfolio view:** provide an explicit read-only `DEMO MODE` using static fixture/replay data if exposing the live control plane safely is not feasible. Label it clearly. Do not portray fixture data as live database state.
7. **Persistence:** configure Relay data and AOF/snapshot directories on the VM's durable disk location, not inside a disposable container layer. Document backups and the limitations of a free single-VM setup.
8. **Architecture:** build and test ARM64 images, and use multi-architecture Docker builds where practical (`linux/amd64` and `linux/arm64`).

### Deployment constraints

- Keep an exact inventory of cloud resources and their free-tier eligibility.
- Do not create more VMs, block volumes, load balancers, NAT gateways, managed databases, or reserved IPs unless confirmed to be free under the provider's current terms.
- Do not enable paid add-ons or paid observability products.
- Use GitHub Actions only within applicable free usage allowances; do not assume unlimited CI minutes.
- Add cost-control documentation and recommend billing alerts/budgets where the cloud provider offers them. A budget alert is not the same as a hard spending cap.
- If the free compute capacity is unavailable, do not silently switch to a paid provider. Fall back to local Docker Compose and deploy the dashboard as a clearly labeled demo-only frontend.
- Do not use Render Free as the persistence host for Relay's AOF/RDB data. Render documents ephemeral filesystem behavior, restarts, and idle spin-down for Free web services; this makes it unsuitable for the primary stateful database process. It may be used for a stateless preview only if its limitations are disclosed.
- Clearly disclose the operational limits of free hosting: single-host failure domain, finite CPU/RAM, potential restarts, cold starts, and no production SLA.

### Deployment deliverables

Create:

- `deploy/docker-compose.yml` for a single node.
- `deploy/docker-compose.replication.yml` for primary + replica.
- `deploy/docker-compose.cluster.yml` for a three-node cluster.
- `deploy/oracle/` with ARM64 VM setup scripts and cloud-init if appropriate.
- `deploy/cloudflare/` with a safe Tunnel example that exposes only the admin API.
- `.github/workflows/ci.yml` for build, unit tests, race tests, lint, and dashboard checks.
- `docs/DEPLOYMENT_FREE.md` with exact steps and a clear cost statement.
- `docs/CLOUD_RESOURCE_INVENTORY.md` listing each required resource, free-tier limit, and fallback.
- Health checks, container limits, restart policies, and persistent volume mounts.
- A command/script that validates the deployment configuration without provisioning billable infrastructure.

Never claim the public live deployment works until it has actually been tested and verified. If cloud credentials or account access are unavailable, finish the scripts and document the exact manual steps; do not claim deployment success.

## 17. Dashboard visual direction

Build a professional operations console inspired by mature infrastructure tools, not a generic SaaS landing page.

Visual requirements:

- Dark graphite/slate base with restrained accent colors.
- Compact but readable typography and clear hierarchy.
- Sidebar navigation with node/cluster context.
- Top status bar showing connection, environment, node, and freshness.
- Reusable metric cards, charts, tables, filters, badges, and detail drawers.
- Consistent spacing and accessible color contrast.
- Useful skeletons and empty/error/offline states.
- Responsive behavior for laptop and tablet.
- No decorative chart full of fabricated metrics.

Build a small design system: color tokens, spacing, typography, border/radius, table, metric card, chart shell, status indicator, and data freshness label.

## 18. Required repository structure

Use this structure as a guide. Adjust only with a documented reason; avoid empty folders and speculative abstractions.

```text
relay/
├── cmd/
│   ├── relay/                 # Server executable
│   ├── relay-cli/             # Interactive and one-shot CLI
│   └── relay-bench/           # TCP benchmark executable
├── internal/
│   ├── config/                # Config schema, defaults, validation
│   ├── server/                # TCP accept loop, client lifecycle
│   ├── protocol/              # Binary-safe parser, encoder, frame types
│   ├── command/               # Registry, parsing, execution, errors
│   ├── engine/                # Database facade and typed values
│   ├── shard/                 # Single-owner shard loops and queues
│   ├── expiry/                # Lazy and active expiration
│   ├── eviction/              # LRU, LFU, no-eviction
│   ├── persistence/
│   │   ├── aof/                # Append-only log, replay, rewrite
│   │   └── snapshot/           # Snapshot creation and recovery
│   ├── replication/            # Primary/replica stream and offsets
│   ├── pubsub/                 # Channel and pattern fan-out
│   ├── transaction/            # MULTI/EXEC/WATCH
│   ├── cluster/                # Hash slots, routing, migration
│   ├── admin/                  # HTTP API and SSE
│   ├── metrics/                # Counters, histograms, exposition
│   └── lifecycle/              # Shutdown, startup orchestration
├── pkg/
│   └── client/                 # Public Go client library
├── dashboard/
│   ├── app/
│   ├── components/
│   ├── features/
│   ├── hooks/
│   ├── lib/
│   ├── types/
│   ├── public/
│   └── tests/
├── tests/
│   ├── integration/
│   ├── recovery/
│   ├── replication/
│   ├── cluster/
│   └── chaos/
├── deploy/
│   ├── docker/
│   ├── oracle/
│   └── cloudflare/
├── docs/
│   ├── adr/
│   ├── protocol/
│   ├── architecture/
│   ├── testing/
│   ├── DEPLOYMENT_FREE.md
│   ├── IMPLEMENTATION_STATUS.md
│   └── ROADMAP.md
├── scripts/
├── .github/
│   ├── workflows/
│   └── ISSUE_TEMPLATE/
├── .gitignore
├── .golangci.yml              # Only if actually used
├── .env.example
├── CHANGELOG.md
├── CODE_OF_CONDUCT.md
├── CONTRIBUTING.md
├── LICENSE
├── Makefile
├── README.md
├── SECURITY.md
├── go.mod
└── go.sum
```

## 19. Documentation requirements

Maintain these documents as the implementation evolves:

- `README.md` — project purpose, features actually implemented, architecture image, quick start, commands, screenshots, limitations, tests, benchmark methodology, deployment link when verified.
- `docs/PROJECT_SPEC.md` — requirements and command behavior.
- `docs/ROADMAP.md` — six-month planned schedule, not a fabricated work log.
- `docs/IMPLEMENTATION_STATUS.md` — completed, in progress, not started; link to tests and commits where available.
- `docs/ARCHITECTURE.md` — component boundaries and data flow.
- `docs/PROTOCOL.md` — request/response formats, limits, errors, examples.
- `docs/PERSISTENCE.md` — AOF/snapshot format and durability guarantees.
- `docs/REPLICATION.md` — offsets, sync, lag, failover and consistency.
- `docs/CLUSTERING.md` — slot function, routing, migration.
- `docs/SECURITY.md` — threat model and hardening limitations.
- `docs/TESTING.md` — unit/integration/fuzz/chaos strategy and commands.
- `docs/BENCHMARKS.md` — methodology and actual result links.
- `docs/DEPLOYMENT_FREE.md` — local and free cloud deployment.
- `docs/CLOUD_RESOURCE_INVENTORY.md` — cost and quota inventory.
- `docs/adr/0001-*.md` onward — important choices, context, decision, alternatives, consequences.
- `CHANGELOG.md` — only real changes/releases.

Add an architecture diagram using Mermaid or a checked-in SVG. Keep diagrams consistent with the implementation; do not show features that do not exist as implemented components.

## 20. Testing and quality gates

Every milestone must add tests. Required checks as the project grows:

### Go

```bash
gofmt -w .
go test ./...
go test -race ./...
go vet ./...
```

Add fuzz tests for:

- Protocol parser.
- AOF record decoder.
- Snapshot decoder.
- Command argument validation.
- Hash-slot calculation and routing edge cases.

Add property/invariant tests for:

- Set add/remove idempotency.
- List push/pop order.
- Sorted-set ordering.
- TTL monotonicity and expiration behavior.
- Snapshot + AOF replay equivalence.
- Replication offset monotonicity.
- No dual slot ownership after successful migration.
- WATCH aborts after a watched-key mutation.

### Frontend

```bash
cd dashboard
npm run lint
npm run typecheck
npm run test
npm run build
```

Use the selected package manager commands and ensure they exist. Do not place fake script names in the README.

### CI

CI should run relevant Go and dashboard checks. Keep workflows fast, deterministic, and free of secret requirements for normal pull requests. Add race testing as a dedicated job if it makes CI excessive.

### Definition of Done for every feature

A feature is complete only when:

1. Code exists and is wired into the real execution path.
2. Unit tests cover normal and edge cases.
3. Integration tests cover external behavior where appropriate.
4. Errors and limits are documented.
5. Metrics/logs are added where operationally useful.
6. README/status docs match the actual behavior.
7. All relevant quality checks pass.
8. The commit message accurately describes the work.

## 21. Six-month development roadmap (planned, not historical)

Create `docs/ROADMAP.md` using this plan. Keep dates relative unless the owner supplies a genuine start date. Do not say these months have already elapsed.

| Planned month | Focus | Deliverable | Proof of completion |
|---|---|---|---|
| Month 1 | Networking and protocol | TCP lifecycle, binary-safe protocol, pipelining, CLI | Protocol tests, fuzzing, working client demo |
| Month 2 | Storage engine | Five data structures, TTL, eviction, shard loop | Command matrix, race tests, memory tests |
| Month 3 | Durability | AOF, snapshots, recovery, compaction, benchmarks | Restart/recovery tests, corruption tests, benchmark JSON |
| Month 4 | Distributed data | Replication, offsets, lag, manual failover, Pub/Sub | Multi-node integration tests and failure demo |
| Month 5 | Transactions and cluster | WATCH/MULTI/EXEC, slots, routing, migration | Three-node cluster tests and migration demo |
| Month 6 | Operations and release | Admin API, dashboard, hardening, free demo deployment | E2E suite, documented deployment, reproducible demo |

If the owner wants to work in a different order, update the plan with an ADR. Roadmap months are planned effort buckets, not claimed employment dates or past work history.

## 22. Git workflow and release discipline

Use a professional, lightweight workflow:

- `main` must remain buildable.
- Feature branches may use names such as `feat/protocol-parser`, `feat/aof-recovery`, or `feat/replication-offsets`.
- Keep each commit focused and reviewable.
- Run tests before committing.
- Use Conventional Commits.
- Add a PR template and issue templates for bug reports, features, and design proposals.
- Add labels such as `area:protocol`, `area:storage`, `area:persistence`, `area:replication`, `area:cluster`, `area:dashboard`, `type:bug`, `type:feature`, `type:research`, `priority:p0` through `priority:p3`.
- Use GitHub milestones for the planned roadmap only if GitHub CLI is available.
- Tag releases only when a real milestone is complete and tested (for example `v0.1.0` for a working single-node protocol/storage alpha). Never create empty or fake release tags.
- Maintain `CHANGELOG.md` with truthful, dated release entries.

Before committing:

```bash
git status --short
git diff --check
git diff --stat
```

Run the relevant test suite, inspect staged files, and check for secrets. Do not use `git add .` blindly if the workspace contains unrelated user files.

## 23. First-session execution instructions

In the first Codex session, do not attempt to implement the entire distributed database in one unreviewable change. Complete a working, testable first vertical slice:

1. Inspect workspace and project guide.
2. Initialize or safely reuse the repository.
3. Establish Go module, config, Makefile, `.gitignore`, CI skeleton, README and status docs.
4. Implement configuration parsing/validation.
5. Implement TCP server startup, connection lifecycle, graceful shutdown, deadlines, and limits.
6. Implement protocol request parser and response encoder.
7. Implement `PING`, `ECHO`, `INFO`, and `QUIT` (or documented equivalent diagnostics).
8. Implement a small CLI that can connect and send commands.
9. Add unit tests, parser fuzz test seed corpus, and a real TCP integration test.
10. Run `gofmt`, `go test ./...`, `go vet ./...`, and `go test -race ./...` where feasible.
11. Update docs to describe only what is implemented.
12. Make a truthful atomic commit if the Git identity is configured.
13. If GitHub CLI is available, prepare the repository/remote safely; do not publish secrets or claim success unless verified.

Then summarize:

- Files created/changed.
- What works now.
- Commands to run it.
- Tests actually executed and their results.
- Known limitations.
- The next milestone.
- Commit hash, if a commit was actually created.
- Remote repository URL, only if it was successfully created/pushed.

## 24. Continuing-work instructions for later Codex sessions

Whenever the owner says **“continue Relay”**:

1. Read `docs/IMPLEMENTATION_STATUS.md`, `docs/ROADMAP.md`, current tests, and the recent Git history.
2. Inspect `git status`; preserve uncommitted user changes.
3. Select the next incomplete milestone in dependency order.
4. Implement a coherent vertical slice, not just TODO stubs.
5. Add tests before claiming completion.
6. Run the required checks and fix regressions.
7. Update status, docs, and changelog where appropriate.
8. Commit real work with the configured Git identity and the current actual timestamp.
9. Report the actual state, test output summary, commit hash, and next task.

Do not repeat already completed work. Do not mark a feature complete based only on a type definition, stub, placeholder endpoint, or UI mock.

## 25. Response format after each task

At the end of each Codex task, report:

### Implemented
Specific features that now work, with relevant file paths.

### Verification
Exact commands run and whether they passed. Include failures and explain them.

### Run locally
Exact commands a developer can copy and execute.

### Current limitations
Features not implemented or only partially implemented.

### Git
Branch, commit hash, commit message, and remote status. Do not claim a commit or push unless it happened.

### Next milestone
The next dependency-ordered implementation task.

Be direct and technically honest. Never claim “production-ready”, “Redis-compatible”, “Kafka-compatible”, “highly available”, “zero data loss”, or “consensus-backed” unless those properties are genuinely implemented and tested.

---

# PART 2 — PROJECT OWNER'S QUICK START

Use this sequence after saving this file and `RELAY_PROJECT_GUIDE.md` in the same project workspace.

## Step 1 — Create the workspace

```bash
mkdir -p ~/Projects/relay
cd ~/Projects/relay
```

Copy these two files into the repository root:

```text
RELAY_PROJECT_GUIDE.md
RELAY_CODEX_MASTER_PROMPT.md
```

## Step 2 — Open the workspace in Codex

Open the `relay` folder in GPT Codex. Give Codex the entire contents of `RELAY_CODEX_MASTER_PROMPT.md` and ask it to execute the first-session instructions. Ensure the project guide is present in the workspace so Codex can inspect it.

## Step 3 — Work in real milestones

After the first vertical slice, use prompts like:

```text
Continue Relay. Read the master prompt, project guide, implementation status,
roadmap, Git state, and tests. Implement only the next dependency-ordered
milestone. Do not rewrite working code unnecessarily. Add tests, run all
relevant checks, update documentation, and make a truthful atomic commit
using the configured Git identity and current timestamp.
```

For a focused task:

```text
Implement the next persistence milestone from RELAY_PROJECT_GUIDE.md.
Before coding, inspect current AOF and snapshot code and tests. Preserve the
existing format unless a migration is documented. Add crash-recovery tests,
run the test suite and race detector, update docs, and commit only the verified
changes. Do not claim the milestone is complete if any acceptance criterion
is missing.
```

## Step 4 — Keep the repository credible

- Make commits when real, independently reviewable work is complete.
- Use issues and milestones to track future work.
- Add screenshots only from the actual running dashboard.
- Add benchmark charts only from recorded benchmark runs.
- Update the implementation status whenever the truth changes.
- Do not manufacture historical activity or claim six months of past work.

---

# PART 3 — RECOMMENDED GITHUB REPOSITORY PRESENTATION

## Repository name

`relay`

## Short description

`A Redis-inspired in-memory data store and lightweight message broker built from scratch in Go, featuring a binary-safe TCP protocol, persistence, replication, clustering, and an observability console.`

## Suggested GitHub topics

`go`, `golang`, `database`, `redis`, `distributed-systems`, `tcp`, `networking`, `persistence`, `replication`, `pub-sub`, `sharding`, `systems-programming`, `nextjs`, `typescript`, `docker`

Only add topics that accurately describe implemented capabilities. Remove topics for features that are still planned.

## README opening section template

Use this template but update the status and feature list to match the actual implementation:

```markdown
# Relay

**A Redis-inspired in-memory data store and lightweight message broker built from scratch.**

Relay is an educational systems-engineering project exploring the internals of
networked data stores: binary-safe TCP protocols, typed data structures,
expiration, persistence, replication, sharding, and operational observability.

> Status: [Alpha / Experimental / In development]. See
> [Implementation Status](docs/IMPLEMENTATION_STATUS.md) for the exact feature
> state. Relay is not a drop-in Redis or Kafka replacement.

## Why Relay?

The goal is to understand and implement the engineering behind a modern data
store rather than wrap an existing database. The project prioritizes protocol
correctness, explicit consistency guarantees, crash recovery, bounded memory,
and reproducible failure tests.

## Implemented features

- [x or blank based on reality] Custom binary-safe TCP protocol
- [x or blank based on reality] Typed key-value data structures
- [x or blank based on reality] TTL and eviction
- [x or blank based on reality] AOF and snapshots
- [x or blank based on reality] Primary/replica replication
- [x or blank based on reality] Pub/Sub and transactions
- [x or blank based on reality] Hash-slot clustering
- [x or blank based on reality] Next.js management console

## Quick start

[Commands tested against the current repository]

## Architecture

[Current architecture diagram]

## Testing and benchmarks

[Exact test commands and actual benchmark methodology/results]

## Deployment

[Local Compose and verified free-tier deployment instructions]

## Limitations

[Explicit consistency, failover, durability, security, and hosting limitations]
```

Do not leave `[x]` checked for features that are not truly working.

---

# PART 4 — FINAL ACCEPTANCE CHECKLIST

Before calling Relay portfolio-ready, verify every applicable item:

## Server and protocol

- [ ] Server starts with validated configuration.
- [ ] TCP clients can connect and disconnect cleanly.
- [ ] Parser is binary-safe and fuzz-tested.
- [ ] Pipelined requests return ordered responses.
- [ ] Max request/frame/argument limits are enforced.
- [ ] Deadlines and graceful shutdown work.

## Storage engine

- [ ] Strings, lists, sets, hashes, and sorted sets work.
- [ ] Type errors and edge cases are correct.
- [ ] TTL lazy and active expiration work.
- [ ] LRU/LFU/no-eviction behavior is tested.
- [ ] Memory accounting is documented.

## Durability

- [ ] AOF replay works.
- [ ] Snapshot save/load works.
- [ ] Partial final record behavior is safe.
- [ ] Interior corruption is not silently ignored.
- [ ] AOF rewrite preserves concurrent writes.
- [ ] Crash/restart recovery tests pass.

## Distributed features

- [ ] Replication offsets advance monotonically.
- [ ] Full sync and partial sync work.
- [ ] Lag is visible and meaningful.
- [ ] Reconnect/resync is tested.
- [ ] Manual failover includes fencing and operator checks.
- [ ] Pub/Sub queue limits protect memory.
- [ ] WATCH detects concurrent modifications.
- [ ] Cluster routing uses deterministic slots.
- [ ] Slot migration preserves ownership and data.

## Dashboard and operations

- [ ] Dashboard uses real API data in live mode.
- [ ] Demo fixtures are visibly labeled.
- [ ] Offline, stale, loading, and error states work.
- [ ] Keyspace inspection is paginated and bounded.
- [ ] Topology, slot map, pub/sub and benchmark pages work.
- [ ] Admin actions are authenticated and authorized.

## Release and repository

- [ ] `go test ./...` passes.
- [ ] `go test -race ./...` passes or documented exceptions exist.
- [ ] `go vet ./...` passes.
- [ ] Frontend lint, typecheck, tests, and build pass.
- [ ] CI is green.
- [ ] Docker Compose instructions work on a clean machine.
- [ ] Free deployment instructions have been verified against current provider terms.
- [ ] No secrets or private data are in Git history.
- [ ] README matches the actual implementation.
- [ ] No fake commits, backdated history, invented contributors, or fabricated benchmarks exist.

---

# PART 5 — OFFICIAL FREE-TIER REFERENCES TO RECHECK BEFORE DEPLOYMENT

Free-tier policies and quotas change. Before provisioning anything, Codex must re-open the current official documentation, verify eligibility in the user's account/region, and stop before any potentially billable action.

- Oracle Cloud Always Free resources: <https://docs.oracle.com/en-us/iaas/Content/FreeTier/freetier_topic-Always_Free_Resources.htm>
- Oracle Cloud Free Tier overview: <https://www.oracle.com/cloud/free/>
- Vercel Hobby plan: <https://vercel.com/docs/plans/hobby>
- Vercel pricing: <https://vercel.com/pricing>
- Cloudflare Tunnel: <https://developers.cloudflare.com/tunnel/>
- Tailscale free plans: <https://tailscale.com/docs/account/manage-plans/free-plans-discounts>
- Render free service limitations (reference for why it is not selected for persistent Relay storage): <https://render.com/docs/free>

**Cost rule:** if a resource's free eligibility is unclear, do not create it. Use local Docker Compose instead. Never assume that a provider's “free trial” is the same as an always-free tier.

---

# END OF MASTER PROMPT
