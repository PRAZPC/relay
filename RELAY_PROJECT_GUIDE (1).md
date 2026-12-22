# Relay — Build a Distributed In-Memory Data Store and Message Broker

> **Project type:** Systems engineering / distributed systems / backend infrastructure  
> **Difficulty:** Very high  
> **Primary language:** Go  
> **Management console:** Next.js + TypeScript  
> **Protocol:** Custom RESP-inspired binary-safe TCP protocol  
> **Deployment:** Docker Compose first; Kubernetes is optional  
> **Project goal:** Build a small, understandable Redis/Kafka-inspired system from first principles.

---

## 1. Project overview

### 1.1 What is Relay?

Relay is a custom in-memory data store with persistence, replication, and messaging capabilities. Clients connect to Relay over TCP, send commands using a custom framed protocol, and receive structured responses.

A standalone Relay node should support common key-value operations and useful data structures. A primary node should be able to persist mutations to disk and stream them to replica nodes. Multiple nodes should eventually divide keyspace ownership into slots, allowing the system to scale horizontally. A management console will expose keyspace state, live commands, memory behavior, replica health, cluster topology, pub/sub activity, and benchmark results.

Relay is inspired by two different classes of systems:

- **Redis-like data store:** fast in-memory operations, data structures, TTL, eviction, persistence, replication, and transactions.
- **Kafka-like messaging concepts:** ordered append-only logs, offsets, replication progress, and observable message delivery. Relay's initial pub/sub is ephemeral; a durable partitioned event-stream feature is an optional later extension, not something to claim merely because the project has an AOF.

### 1.2 What you are actually building

At completion, Relay should have these major components:

1. **TCP server and protocol parser** — accepts client connections, parses binary-safe frames, handles pipelined commands, and returns ordered responses.
2. **Command engine** — validates commands, routes them to the correct shard, executes them, and builds replies.
3. **In-memory storage engine** — stores typed values and supports strings, lists, sets, sorted sets, and hashes.
4. **Expiration and eviction manager** — implements TTL, lazy expiration, active expiration, memory accounting, and configured eviction policies.
5. **Persistence engine** — maintains an append-only operation log and periodic snapshots, then restores state after restart.
6. **Replication engine** — streams ordered mutations from a primary to replicas, tracks offsets, detects lag, and supports resynchronization.
7. **Messaging engine** — delivers published messages to channel and pattern subscribers with bounded queues.
8. **Transaction engine** — implements queued transactions and optimistic key-version checks.
9. **Cluster manager** — maps hash slots to nodes, routes commands, and coordinates slot migration.
10. **Admin/API service** — exposes safe operational data to the management console.
11. **Management console** — visualizes the keyspace, command stream, topology, memory, cluster slots, pub/sub events, and benchmark output.

### 1.3 What Relay is not

The first version is an educational systems project, not a drop-in Redis or Kafka replacement. Be explicit about the limitations:

- The wire protocol is RESP-inspired, not Redis RESP-compatible.
- The first replication implementation is asynchronous and may lose the most recent acknowledged writes if the primary fails before replicas receive them.
- Manual failover is the safe first milestone. Automated failover requires a correct leader-election and fencing design; a simple heartbeat timeout is not consensus.
- Pub/sub messages are transient. AOF records database mutations, not necessarily every published message. Durable streams require a separate feature and retention model.
- Cross-shard, multi-key atomic transactions are out of scope initially. Transactions should be restricted to a single shard / hash slot.
- A single-node shard event loop serializes commands for that shard. This simplifies correctness but is not a claim of maximum throughput.

Document these choices in the README and in benchmark reports.

---

## 2. Requirements and success criteria

### 2.1 Functional requirements

| Area | Required behavior |
|---|---|
| Networking | TCP listener, multiple clients, clean disconnects, deadlines, bounded buffers |
| Protocol | Binary-safe request/response frames, validation, pipelining, ordered replies |
| Strings | `SET`, `GET`, `MSET`, `MGET`, `INCR`, `DECR`, `APPEND`, `STRLEN` |
| Lists | `LPUSH`, `RPUSH`, `LPOP`, `RPOP`, `LRANGE`, `LLEN` |
| Sets | `SADD`, `SREM`, `SISMEMBER`, `SMEMBERS`, `SCARD` |
| Hashes | `HSET`, `HGET`, `HMGET`, `HGETALL`, `HDEL`, `HLEN` |
| Sorted sets | `ZADD`, `ZREM`, `ZSCORE`, `ZRANK`, `ZRANGE`, `ZCARD` |
| Expiration | `EXPIRE`, `PEXPIRE`, `TTL`, `PTTL`, `PERSIST`; lazy and active expiry |
| Memory | Max-memory setting, accounting, LRU/LFU/no-eviction policies |
| Persistence | AOF, periodic snapshots, recovery, checksums, compaction / rewrite |
| Replication | Full sync, incremental stream, offsets, acknowledgements, lag visibility |
| Pub/sub | `PUBLISH`, `SUBSCRIBE`, `UNSUBSCRIBE`, pattern subscriptions |
| Transactions | `WATCH`, `UNWATCH`, `MULTI`, `EXEC`, `DISCARD` |
| Clustering | Slot map, key routing, redirection, migration, cluster inspection |
| Dashboard | Keyspace explorer, command feed, topology, memory charts, slot map, pub/sub inspector, benchmark runner |

### 2.2 Non-functional requirements

- **Correctness first:** command behavior and recovery semantics must be tested before optimizing throughput.
- **Bounded memory:** every client queue and output buffer must have a limit.
- **Bounded work:** parsers must enforce maximum frame size, argument count, nesting depth, and command execution limits.
- **Observability:** expose useful counters and timings without requiring the dashboard to inspect internal memory.
- **Reproducibility:** benchmarks must record machine, Go version, configuration, dataset, concurrency, and command mix.
- **Failure testing:** restart, kill, disconnect, delay, and partition nodes during tests.
- **Explicit consistency:** document whether each feature is single-node atomic, primary-ordered, eventually replicated, or cluster-routed.

### 2.3 Definition of done

The core project is complete when all of the following are demonstrable:

1. A client can connect over TCP and execute binary-safe commands.
2. All five data types work with documented semantics.
3. TTL expiration works through both lazy and active paths.
4. Memory limits and eviction policies behave as configured.
5. AOF recovery and snapshot recovery restore the same logical database state.
6. A primary can stream writes to at least one replica and expose replication offsets and lag.
7. Pub/sub supports multiple clients and pattern subscriptions without unbounded queues.
8. Transactions detect watched-key changes.
9. A three-node cluster can own distinct slots and route commands to the right owner.
10. The web console visualizes live operational state and can run a benchmark.
11. Automated tests cover normal behavior, malformed input, crashes, and important failure cases.
12. A new developer can launch the complete demo using the written instructions.

---

## 3. Scope: build in three levels

### Level A — Single-node database (mandatory foundation)

- TCP server and custom protocol
- Command registry and parser
- Strings, lists, sets, hashes, sorted sets
- TTL and active/lazy expiration
- Memory accounting and eviction
- AOF, snapshots, restart recovery
- CLI client and unit/integration tests

### Level B — Distributed data service (main project)

- Primary/replica replication
- Full and partial synchronization
- Replication lag and replica health
- Controlled manual failover
- Pub/sub and pattern subscriptions
- Transactions with `WATCH`
- Bounded queues and backpressure
- Hash slots, node routing, and slot migration

### Level C — Advanced distributed-systems extensions

- Consensus-backed automated leader election (for example, a carefully scoped Raft control plane)
- Cluster membership/gossip and failure detection
- Replica read routing and configurable consistency behavior
- Durable event streams with consumer groups (separate from ephemeral pub/sub)
- Online rebalancing under load
- TLS, authentication, ACLs, and a hardened deployment
- Optional Kubernetes deployment and fault-injection experiments

**Do not start Level C until Level A and the replication portion of Level B pass their tests.**

---

## 4. Technology choices

### 4.1 Recommended stack

| Component | Choice | Reason |
|---|---|---|
| Database server | Go | Strong TCP and concurrency support, simple deployment, good profiling tools |
| Client SDK | Go first; TypeScript later | Validates the protocol from more than one client implementation |
| CLI | Go | Reuses the protocol client and command definitions |
| Admin API | Go `net/http` | Keeps operational state close to the server without another backend runtime |
| Dashboard | Next.js, TypeScript, React | Rich interactive operational UI |
| Charts | Recharts or Apache ECharts | Memory, throughput, latency, and benchmark graphs |
| Live updates | Server-Sent Events (SSE) initially | Simpler than WebSockets for server-to-browser telemetry |
| Unit/integration tests | Go `testing` | Standard toolchain and race detector |
| Frontend tests | Playwright | Browser-level dashboard verification |
| Local multi-node environment | Docker Compose | Easy reproducible primary/replica/cluster topology |
| Metrics | Prometheus-compatible `/metrics` endpoint | Standard operational metrics format |
| CI | GitHub Actions | Formatting, linting, tests, race detector, frontend checks |

### 4.2 Why Go rather than Node.js for the storage server?

Node.js is perfectly suitable for the management console and could implement a prototype server. Go is the recommended server language because this project needs long-lived TCP connections, bounded goroutines, explicit synchronization, low-level byte handling, profiling, and a clear per-shard execution model. Using Go also makes the systems component distinct from a typical full-stack CRUD application.

### 4.3 Keep the initial dependency set small

Prefer the Go standard library for:

- TCP networking (`net`)
- HTTP admin API (`net/http`)
- JSON configuration (`encoding/json`)
- checksums (`hash/crc32`)
- binary encoding (`encoding/binary`)
- synchronization (`sync`, `sync/atomic`)
- testing and fuzzing (`testing`)
- profiling (`net/http/pprof`)

Add a dependency only when it solves a real problem. If you use a skip list for sorted sets, either implement a small well-tested version or add a reputable library and document the trade-off.

---

## 5. High-level architecture

```text
                         +----------------------------+
                         |       Next.js Console      |
                         | Keyspace / Metrics / Slots |
                         | Topology / PubSub / Bench  |
                         +-------------+--------------+
                                       |
                                HTTP + SSE
                                       |
                         +-------------v--------------+
                         |       Admin API            |
                         | Read-only stats + controls |
                         +-------------+--------------+
                                       |
Clients                               |                         Other nodes
  |                                   |                              |
  | Custom TCP protocol               |                              | Replication TCP
  v                                   v                              v
+-------------------------------------------------------------------------+
|                              Relay Node                                 |
|                                                                         |
|  +------------------+       +--------------------+                      |
|  | TCP Accept Loop  +------>| Protocol Parser     |                      |
|  +------------------+       | frame / limits      |                      |
|                             +----------+---------+                      |
|                                        |                                |
|                             +----------v---------+                      |
|                             | Command Dispatcher |                      |
|                             | auth / validation  |                      |
|                             +----------+---------+                      |
|                                        |                                |
|             +--------------------------+-------------------------+      |
|             |                          |                         |      |
|     +-------v-------+          +-------v-------+         +-------v-------+
|     | Shard 0 Loop  |          | Shard 1 Loop  |   ...   | Shard N Loop  |
|     | keyspace      |          | keyspace      |         | keyspace      |
|     +-------+-------+          +-------+-------+         +-------+-------+
|             |                          |                         |      |
|     +-------v-------+          +-------v-------+         +-------v-------+
|     | TTL / Eviction|          | TTL / Eviction|         | TTL / Eviction|
|     +-------+-------+          +-------+-------+         +-------+-------+
|             |                          |                         |      |
|             +--------------------------+-------------------------+      |
|                                        |                                |
|                     +------------------+----------------+               |
|                     |                                   |               |
|              +------v------+                     +------v------+        |
|              | AOF / RDB   |                     | Replication |        |
|              | Persistence |                     | Stream      |        |
|              +-------------+                     +-------------+        |
|                                                                         |
|  +------------------+      +------------------+                         |
|  | Pub/Sub Hub      |      | Cluster Manager  |                         |
|  +------------------+      +------------------+                         |
+-------------------------------------------------------------------------+
```

### 5.1 Architectural principles

1. **One owner for each key:** a key belongs to exactly one shard on a node, and one cluster node owns its hash slot at a time.
2. **Serialized mutation per shard:** a shard's event loop processes commands sequentially. This makes ordering, versions, expiry, and AOF sequencing easier to reason about.
3. **Network I/O is separate from storage ownership:** connection handlers parse and write bytes; they do not mutate shard maps directly.
4. **Persistence precedes acknowledgement according to policy:** a write must be applied and logged in the documented order. The configured fsync policy determines the durability guarantee.
5. **Replication uses an ordered mutation stream:** offsets refer to a well-defined sequence of committed mutation records.
6. **Administrative interfaces are not the data protocol:** the dashboard uses an HTTP admin API; ordinary clients use TCP.
7. **Every queue is bounded:** client requests, client output, pub/sub fan-out, replication buffers, and admin event streams all need capacity limits and overflow behavior.

### 5.2 Shard execution model

Start with one shard. A shard owns:

- its key-to-value map;
- key versions used by `WATCH`;
- expiration metadata;
- memory accounting;
- eviction candidates;
- its mutation sequence / persistence handoff.

A shard has a bounded command channel and one goroutine that executes commands. A connection handler can submit a request and receive a response future/channel. For pipelined requests, assign per-connection sequence numbers and write replies in sequence order even if independent shard requests finish at different times.

Only introduce multiple shards after the one-shard model is correct. Cross-shard commands must either be rejected, explicitly decomposed with documented weaker semantics, or handled by a later coordinator. Do not silently pretend a multi-shard operation is atomic.

---

## 6. Repository layout

Use a monorepo so the server, client, dashboard, and docs evolve together.

```text
relay/
├── cmd/
│   ├── relay-server/          # server entry point
│   ├── relay-cli/             # interactive CLI
│   └── relay-bench/           # benchmark client
├── internal/
│   ├── config/                # configuration loading and validation
│   ├── server/                # TCP listener and connection lifecycle
│   ├── protocol/              # frame parser, encoder, protocol errors
│   ├── command/               # command registry, validation, handlers
│   ├── engine/                # command dispatch and execution results
│   ├── storage/               # DB, keys, values, type implementations
│   ├── expiry/                # lazy and active expiration
│   ├── eviction/              # memory accounting and eviction policies
│   ├── persistence/           # AOF, snapshots, recovery, rewrite
│   ├── replication/           # primary/replica state and stream protocol
│   ├── pubsub/                # channel and pattern subscriptions
│   ├── transaction/           # MULTI/EXEC/WATCH state
│   ├── cluster/               # slot table, routing, migration
│   ├── admin/                 # HTTP API, SSE, metrics
│   └── observability/         # counters, histograms, structured logs
├── pkg/
│   └── relayclient/           # public Go client library
├── clients/
│   └── typescript/            # optional TypeScript client/SDK
├── dashboard/
│   ├── app/                   # Next.js routes
│   ├── components/            # charts, tables, topology, slot map
│   ├── hooks/                 # SSE and API hooks
│   └── lib/                   # typed API client and formatting
├── tests/
│   ├── integration/
│   ├── protocol/
│   ├── persistence/
│   ├── replication/
│   ├── cluster/
│   └── chaos/
├── configs/
│   ├── relay.example.json
│   └── compose/
├── deployments/
│   └── docker/
├── docs/
│   ├── architecture.md
│   ├── protocol.md
│   ├── commands.md
│   ├── consistency.md
│   ├── persistence.md
│   ├── replication.md
│   └── operations.md
├── scripts/
├── docker-compose.yml
├── Makefile
├── go.mod
└── README.md
```

Keep packages focused. Avoid creating a giant `main.go` or putting all command behavior in a single file.

---

## 7. Protocol design

### 7.1 Protocol goals

The protocol should be:

- binary-safe (values may contain null bytes, CRLF, or arbitrary bytes);
- stream-friendly (TCP does not preserve message boundaries);
- incrementally parseable (a frame may arrive in multiple reads);
- pipeline-friendly (multiple requests may be sent without waiting for each reply);
- bounded (malformed clients cannot request unbounded allocation);
- versionable (future protocol versions can be negotiated).

### 7.2 RESP-inspired request format

Use an array of bulk strings. Example request:

```text
*3\r\n
$3\r\n
SET\r\n
$3\r\n
key\r\n
$5\r\n
value\r\n
```

Conceptually, the request is:

```text
["SET", "key", "value"]
```

Bulk strings are length-prefixed, so their payload can contain any byte sequence. Do not parse the protocol by splitting on spaces or newlines.

### 7.3 Initial response types

| Prefix | Meaning | Example |
|---|---|---|
| `+` | Simple string | `+OK\r\n` |
| `-` | Error | `-ERR unknown command\r\n` |
| `:` | Integer | `:42\r\n` |
| `$` | Bulk string | `$5\r\nhello\r\n` |
| `*` | Array | `*2\r\n$3\r\nfoo\r\n$3\r\nbar\r\n` |
| `$-1` | Null bulk string | `$-1\r\n` |
| `*-1` | Null array (only if needed) | `*-1\r\n` |

Define exact behavior for empty values, null values, type errors, integer overflow, and invalid encodings in `docs/protocol.md`.

### 7.4 Parser implementation steps

1. Create a buffered reader around each TCP connection.
2. Implement a parser that reads one prefix byte at a time.
3. For arrays, parse the number of arguments and enforce a maximum argument count.
4. For each bulk string, parse its byte length and reject negative or oversized lengths except the explicitly supported null representation.
5. Read exactly the declared number of bytes, then verify the trailing CRLF.
6. Return an incomplete-frame result when more data is required; do not treat a partial network read as malformed input.
7. Reject invalid lengths, overflow, unknown prefixes, excessive frame size, and malformed CRLF.
8. Add a frame encoder with matching response types.
9. Add fuzz tests for arbitrary byte sequences and truncated frames.
10. Add pipelining tests where multiple frames arrive in one write and where one frame arrives one byte at a time.

Suggested initial limits (make configurable):

```text
max_frame_bytes       = 16 MiB
max_bulk_bytes        = 8 MiB
max_arguments         = 1,024
max_pipeline_inflight = 256
max_client_output     = 8 MiB
read_timeout          = 60 seconds
write_timeout         = 15 seconds
```

These are starting values for a local project, not universal production defaults.

### 7.5 Pipelining and reply ordering

A client may send several commands back-to-back without waiting for replies. The server must:

- parse each complete command;
- assign an increasing request sequence number per connection;
- enqueue commands without allowing an unbounded number of in-flight requests;
- collect results;
- write responses in request sequence order;
- stop reading or apply backpressure when the in-flight limit is reached.

Add a test that sends 100 mixed commands in one write and verifies exactly 100 replies in order.

### 7.6 Protocol versioning and handshake

Begin with a simple `HELLO 1` command that returns the supported protocol version and server version. Later, add capability negotiation for features such as authentication, compression, and cluster redirection. Do not add compression until framing, limits, and error handling are stable.

---

## 8. Data model and command semantics

### 8.1 Internal value representation

A key entry should conceptually contain:

```go
type Entry struct {
    Value       Value
    ExpiresAt   time.Time // zero means no expiry
    Version     uint64
    LastAccess  time.Time
    LFUCounter  uint16
    CreatedAt   time.Time
}

type Value struct {
    Type ValueType
    // one typed payload: string/list/set/hash/zset
}
```

This is a conceptual design. You may use a tagged struct, interface, or private typed fields. Avoid exposing mutable maps/slices to callers. Each shard owns its entries, so command handlers should not mutate values outside the shard execution context.

### 8.2 Type safety

A key stores one data type at a time. For example, calling `LPUSH` on a key that currently contains a string must return a type error. Define whether commands create missing data structures automatically; for Redis-like behavior, list/set/hash/sorted-set creation commands should create them on first insertion.

### 8.3 Initial command set

#### Connection and diagnostics

| Command | Behavior |
|---|---|
| `PING [message]` | Return `PONG` or the supplied message |
| `ECHO value` | Return the supplied bytes |
| `HELLO 1` | Negotiate protocol version |
| `QUIT` | Close the client connection cleanly |
| `INFO [section]` | Return server diagnostic data |
| `ROLE` | Return standalone / primary / replica role |

#### Strings

`SET key value [NX|XX] [EX seconds|PX milliseconds]`  
`GET key`  
`MSET key value [key value ...]`  
`MGET key [key ...]`  
`DEL key [key ...]`  
`EXISTS key [key ...]`  
`INCR key` / `DECR key`  
`APPEND key value`  
`STRLEN key`

Rules to define and test:

- `SET` normally replaces a prior value and clears its previous TTL unless a new expiry is supplied.
- `NX` sets only if the key does not exist; `XX` sets only if it exists.
- `INCR` and `DECR` require a valid signed integer string and must detect overflow.
- `MSET` should be atomic within one shard. In cluster mode, require every key to map to the same slot or return a cross-slot error.

#### Lists

`LPUSH key value [value ...]`  
`RPUSH key value [value ...]`  
`LPOP key [count]`  
`RPOP key [count]`  
`LRANGE key start stop`  
`LLEN key`

Choose a data structure that supports efficient pushes and pops at both ends. A deque or ring-buffer style structure is preferable to repeatedly shifting a Go slice.

#### Sets

`SADD key member [member ...]`  
`SREM key member [member ...]`  
`SISMEMBER key member`  
`SMEMBERS key`  
`SCARD key`

Use a hash set internally. Define deterministic output ordering for tests or explicitly document that set member order is unspecified.

#### Hashes

`HSET key field value [field value ...]`  
`HGET key field`  
`HMGET key field [field ...]`  
`HGETALL key`  
`HDEL key field [field ...]`  
`HEXISTS key field`  
`HLEN key`

Use a map from field bytes/string to value bytes/string. `HSET` should report how many new fields were added.

#### Sorted sets

`ZADD key score member [score member ...]`  
`ZREM key member [member ...]`  
`ZSCORE key member`  
`ZRANK key member`  
`ZRANGE key start stop [WITHSCORES]`  
`ZCARD key`

A sorted set needs both member lookup and ordered score access. A practical implementation is:

- a map from member to score;
- a skip list ordered by `(score, member)` for range and rank operations.

Use member bytes/string as a deterministic tie-breaker when scores are equal. Validate scores and reject NaN. A simple sorted slice is acceptable for the first functional version, but document its insertion complexity and replace it only after tests exist.

#### Key and expiry operations

`TYPE key`  
`TTL key`  
`PTTL key`  
`EXPIRE key seconds`  
`PEXPIRE key milliseconds`  
`PERSIST key`  
`DBSIZE`  
`SCAN cursor [MATCH pattern] [COUNT count]`

Avoid implementing a production dashboard around `KEYS *` because a full keyspace scan can block the server. Use incremental `SCAN` for browsing.

### 8.4 Data structure test matrix

For each type, test:

- missing key behavior;
- empty value/member behavior;
- duplicate insertions;
- overwrite behavior;
- wrong-type behavior;
- deletion of final element;
- large values and many entries;
- binary-safe payloads;
- expiration while the value is populated;
- persistence round trip.

---

## 9. Expiration and eviction

### 9.1 TTL semantics

Store an absolute expiration timestamp. A zero timestamp means no expiry. Use a monotonic-aware time source where possible; tests should inject a clock so expiry tests are deterministic.

### 9.2 Lazy expiration

Whenever a command accesses a key:

1. Look up the entry.
2. Check whether its expiration timestamp has passed.
3. If expired, remove it and update memory accounting/version state.
4. Return the missing-key result.

Lazy expiry guarantees an expired key is not returned just because the active sweeper has not reached it yet.

### 9.3 Active expiration

Run a periodic expiry task per shard:

1. Select a bounded sample of keys with TTLs.
2. Delete expired entries.
3. Stop after a time or work budget.
4. Record how many keys were checked and removed.
5. Avoid one unbounded full-database scan.

A timing wheel or min-heap can be considered later. Start with a simple TTL index and bounded sampling.

### 9.4 Memory accounting

Track at least:

- key bytes;
- value bytes;
- data-structure overhead estimate;
- entry metadata estimate;
- client output buffers;
- replication and pub/sub queued bytes.

The first version can use an estimate. Clearly call it `estimated_memory_bytes`, not exact process RSS. Also report process memory from runtime statistics separately.

### 9.5 Eviction policies

Implement these policies in this order:

1. `noeviction` — reject a write that would exceed the memory limit.
2. `allkeys-lru` — evict least recently used candidates from all keys.
3. `volatile-lru` — evict LRU candidates only among keys with TTL.
4. `allkeys-lfu` — evict least frequently used candidates from all keys.
5. `volatile-lfu` — LFU candidates only among keys with TTL.

For efficiency, use sampled candidates rather than sorting every key on each eviction. Make sample count configurable. LRU/LFU are approximations; document that behavior. Test the policy using an injected deterministic clock and controlled access counts.

### 9.6 Memory pressure and backpressure are related but different

Evicting keys does not solve an unbounded client output queue. Enforce separate limits for:

- database keyspace memory;
- per-client pending output bytes;
- pub/sub subscriber queue bytes;
- replication buffer bytes;
- command in-flight count.

When a client exceeds its output limit, use a documented strategy: pause reads, drop messages for that subscriber, or disconnect the slow client. Do not allow a slow subscriber to block all publishers.

---

## 10. Persistence: AOF and snapshots

### 10.1 Persistence goals

Relay should survive a process crash and recover to a well-defined state. AOF and snapshots serve different purposes:

- **AOF (append-only file):** records mutations in order and provides a replay history.
- **Snapshot:** stores a compact point-in-time image for faster startup.
- **AOF rewrite/compaction:** creates a shorter log representing current state, reducing replay time and disk growth.

### 10.2 AOF record format

Do not simply write human-readable command strings separated by spaces; values may contain arbitrary bytes. Use a binary record envelope. One possible format:

```text
+----------------+----------------+----------------+----------------+
| magic (4 bytes)| version (1)    | sequence (8)   | payload len (4)|
+----------------+----------------+----------------+----------------+
| CRC32 (4 bytes)| binary payload (N bytes)                         |
+-------------------------------------------------------------------+
```

- `magic` identifies a Relay log record.
- `version` supports future format changes.
- `sequence` is the monotonically increasing mutation offset.
- `payload` is a canonical encoded mutation or atomic transaction batch.
- `CRC32` detects corruption and torn writes.

The exact byte order must be documented. Use a maximum record size. AOF replay must reject impossible lengths before allocation.

### 10.3 Write ordering and acknowledgement

Define the write path carefully:

1. Parse and validate the command.
2. Determine the affected shard and construct the canonical mutation record.
3. Append the record to the AOF writer in shard sequence order.
4. Apply the mutation in memory.
5. Acknowledge according to the configured durability mode.
6. Publish the committed mutation to replication after its sequence is assigned.

There are different valid designs for group commit and fsync. Pick one and document its exact semantics. Suggested modes:

| Mode | Meaning | Trade-off |
|---|---|---|
| `always` | fsync before acknowledging each write/batch | Stronger local durability; slower |
| `everysec` | flush writes and fsync periodically (about once per second) | Recent acknowledged writes may be lost after power failure |
| `no` | rely on OS writeback | Highest throughput; weakest durability |

For the first implementation, use one AOF writer goroutine with a bounded queue and explicit completion acknowledgements. Make sure a queue overflow or disk error is surfaced to callers; do not silently acknowledge writes that were not logged as promised.

### 10.4 Crash recovery

On startup:

1. Load the latest valid snapshot, if one exists.
2. Read AOF records from the snapshot's sequence onward.
3. Validate magic, version, length, checksum, and monotonically increasing sequence.
4. Replay valid committed records without writing them again to AOF.
5. If the final record is truncated, optionally truncate to the last valid boundary and report recovery.
6. If corruption appears in the middle of the log, fail startup by default or require an explicit recovery mode; never silently skip arbitrary records.
7. Rebuild memory accounting, expiry metadata, key versions, and sorted-set indexes.
8. Expose recovered sequence and recovery duration in `INFO`.

### 10.5 Snapshot format

Use a versioned binary snapshot with:

- magic bytes;
- format version;
- snapshot sequence number;
- creation timestamp;
- key count;
- typed entries and their TTL metadata;
- checksum.

Write snapshots safely:

1. Capture a consistent point-in-time view or pause the shard briefly to establish a snapshot boundary.
2. Write to a temporary file in the same filesystem.
3. Flush and fsync the temporary file.
4. Rename it atomically to the final snapshot filename.
5. Fsync the containing directory where supported.
6. Retain the previous valid snapshot until the new one is confirmed.

For multiple shards, give each shard a snapshot sequence or define one global snapshot barrier. Do not mix data from different logical points in time and claim it is a consistent snapshot.

### 10.6 AOF rewrite / compaction

The rewrite process should produce a compact log representing current live state:

1. Record the current sequence boundary `S`.
2. Generate a new log from the current logical database state.
3. Continue buffering post-`S` mutations in a bounded delta buffer.
4. Once the new base log is complete, append the buffered mutations in order.
5. Verify the new log and swap it in safely.
6. Keep the old log until the new one is fully installed.

An alternative first implementation is snapshot + truncate AOF at a safe boundary. Document which method is implemented. Do not delete the only recoverable log before validating the replacement.

### 10.7 Persistence tests

- Start empty, write data, stop cleanly, restart, verify every type.
- Kill the process without graceful shutdown, restart, verify behavior matches the configured fsync guarantee.
- Truncate the final record and verify recovery stops at the previous valid record.
- Corrupt a middle record and verify startup fails safely.
- Snapshot, perform writes, restart from snapshot plus AOF tail.
- Rewrite AOF while writes continue and compare logical state before/after.
- Test TTL values across restart; define whether elapsed wall time counts toward expiry (it should for ordinary TTL semantics).
- Test transaction batches: recovery must not apply only half a committed transaction.

---

## 11. Replication

### 11.1 Roles

A Relay node begins in one of these roles:

- `standalone` — accepts reads and writes locally;
- `primary` — accepts writes and streams ordered mutations to replicas;
- `replica` — consumes the primary's mutation stream and is read-only by default.

Do not allow a replica to accept writes unless it has been explicitly promoted and received a new fencing epoch.

### 11.2 Replication metadata

Track:

```text
replication_id
role
primary_address
primary_epoch
last_applied_offset
last_acknowledged_offset
connected_replica_count
replication_lag_bytes
replication_lag_records
last_replication_ack_time
full_sync_count
partial_sync_count
```

The offset must correspond to a specific sequence in the AOF/mutation stream. Never use an ambiguous byte count in one place and a record count in another.

### 11.3 Handshake and synchronization

A conceptual handshake:

```text
REPL_HELLO <replication_id> <last_applied_offset>
```

The primary decides:

- **Partial sync:** if the requested offset is still available in its replication backlog, send only later mutation records.
- **Full sync:** otherwise create a consistent snapshot, send it, then stream records after the snapshot boundary.

Replica procedure:

1. Connect to the configured primary.
2. Send its replication ID and last applied offset.
3. Receive a full snapshot or a stream of later records.
4. Validate each record and sequence.
5. Apply mutations in order.
6. Periodically acknowledge the last applied sequence.
7. Reconnect with backoff after disconnection.

### 11.4 Replication backlog

Maintain a bounded backlog of recent mutation records. It enables partial resynchronization. Track both record count and bytes; cap by bytes. If a replica falls behind beyond the retained range, require a full sync.

### 11.5 Consistency and durability claims

Start with asynchronous replication. A successful write on the primary does not necessarily mean a replica has applied it. Add a `WAIT replica_count timeout_ms` command only after offsets and acknowledgement behavior are correct.

If `WAIT` is implemented, document that it waits for replica acknowledgements but is not automatically equivalent to consensus or a guarantee that a write survives every failure scenario.

### 11.6 Replica read routing

Provide explicit routing modes:

- `primary-only` — all reads go to the primary;
- `replica-allowed` — client may read from replicas and accept staleness;
- `replica-preferred` — try a healthy replica, fall back to primary.

Expose each replica's applied offset and lag. A client should be able to request a minimum offset in an advanced version; if the replica has not reached it, wait or route to primary.

### 11.7 Failover: safe milestones

**Milestone 1: manual promotion**

1. Operator inspects replica lag and health.
2. Operator chooses a replica to promote.
3. Old primary is fenced or confirmed stopped.
4. New primary increments its epoch and accepts writes.
5. Other replicas are reconfigured to follow it.

**Milestone 2: automated failover with a coordinator**

A coordinator may detect failures and request promotion, but a lease/epoch/fencing mechanism is required so the old primary cannot continue serving writes after a new primary is active.

**Milestone 3: consensus-backed leader election**

For a serious automated failover claim, implement or integrate a well-understood consensus-based control plane (for example, Raft) and test split-brain scenarios. Consensus for cluster metadata is a separate substantial project; do not write “automatic failover is safe” after implementing only a timeout and a vote counter.

### 11.8 Replication tests

- One primary and one replica; verify ordered writes.
- Restart replica and verify partial sync when backlog permits.
- Restart replica after backlog expires and verify full sync.
- Delay the replica and verify lag increases.
- Disconnect network and verify reconnect/backoff.
- Kill primary and demonstrate documented manual promotion.
- Attempt writes to replica and verify rejection.
- Simulate two nodes both believing they are primary; verify the fencing design rejects stale-epoch writes.

---

## 12. Pub/Sub messaging

### 12.1 Initial behavior

Pub/sub is an ephemeral push system:

- publisher sends a message to a channel;
- subscribers currently listening to that channel receive it;
- pattern subscribers receive messages whose channel matches their pattern;
- messages are not retained for future subscribers in the initial implementation.

### 12.2 Commands

`PUBLISH channel message`  
`SUBSCRIBE channel [channel ...]`  
`UNSUBSCRIBE [channel ...]`  
`PSUBSCRIBE pattern [pattern ...]`  
`PUNSUBSCRIBE [pattern ...]`  
`PUBSUB CHANNELS`  
`PUBSUB NUMSUB channel [channel ...]`

Use push-style response frames for subscription confirmations and incoming messages. A connection in subscribed mode may have a restricted command set; define this behavior in the protocol docs.

### 12.3 Fan-out and backpressure

Do not synchronously write to every subscriber from the publishing command. Instead:

1. Find subscribers for the target channel/pattern.
2. Enqueue a message reference or bounded copy into each subscriber's outbound queue.
3. Let each connection writer send its own queued messages.
4. Track queue bytes and drops.
5. Apply the configured slow-subscriber policy when a queue is full.

For the first version, disconnecting a subscriber whose queue remains over limit is easier to reason about than silently blocking publishers.

### 12.4 Cluster pub/sub

Start with node-local pub/sub. Then add a cluster message relay so a publish on one node reaches subscribers attached to other nodes. Include loop prevention and duplicate suppression using message IDs. Make it clear that delivery is best-effort unless a durable stream extension is added.

### 12.5 Optional durable streams extension

Only after core pub/sub works, consider:

- named streams;
- append-only stream entries with IDs;
- consumer groups;
- acknowledgement and pending-entry tracking;
- retention and trimming;
- replay from an offset.

This is the feature that moves Relay closer to a Kafka-like durable message log. Do not confuse it with ephemeral pub/sub or the database AOF.

---

## 13. Transactions and optimistic locking

### 13.1 Transaction commands

`WATCH key [key ...]`  
`UNWATCH`  
`MULTI`  
`EXEC`  
`DISCARD`

### 13.2 Design

Each key has a monotonically increasing version. A connection that executes `WATCH key` records the observed version for that key. Every successful mutation increments the version.

During `MULTI`, queue commands rather than executing immediately. On `EXEC`:

1. Verify all watched key versions still match.
2. If any changed, return the transaction-aborted/null result.
3. Validate the queued command batch.
4. Ensure the transaction stays within one shard / cluster slot.
5. Append one atomic transaction record to the AOF.
6. Execute the batch in order without interleaving another command on that shard.
7. Return one result per queued command.

### 13.3 Transaction errors

Define the difference between:

- queue-time syntax/arity error;
- execution-time command error;
- watched-key conflict;
- runtime persistence failure.

A malformed transaction must not partially apply. A runtime error policy must be documented; prefer validating as much as possible before the atomic append/apply stage.

### 13.4 Transaction tests

- Two clients watch the same key; one modifies it; the other's `EXEC` aborts.
- No watched key changes; all queued commands execute in order.
- `DISCARD` clears the queue.
- `UNWATCH` clears watch state.
- Wrong-type command in a transaction follows documented error behavior.
- Crash/restart during a transaction never replays only a prefix of a committed transaction.
- Cross-slot transaction is rejected in cluster mode.

---

## 14. Clustering and sharding

### 14.1 Slot-based keyspace partitioning

Use a fixed number of hash slots (for example, 16,384) and a slot-to-node ownership table. This makes rebalancing and redirection easier to define than a continuously changing ring of arbitrary key hashes.

A key's slot can be computed using a documented hash function. Add hash tags such as `{account:42}:profile` so related keys intentionally map to the same slot. For example, hash only the substring inside `{...}` when a valid tag exists.

This is a **slot-based consistent partitioning scheme**. It preserves stable ownership for keys whose slot does not move; it is conceptually related to consistent hashing, but do not describe it as a classic virtual-node ring unless you actually implement a ring.

### 14.2 Cluster metadata

Track:

```text
cluster_id
node_id
node_address
node_role
slot_ranges_owned
slot_ranges_importing
slot_ranges_migrating
node_health
configuration_epoch
```

Initially load node membership and slot ownership from a static configuration file. Add membership gossip and consensus-backed metadata changes later.

### 14.3 Request routing

When a node receives a key command:

1. Extract the key (or keys) from the command definition.
2. Compute the slot.
3. Look up the current owner.
4. If the current node owns the slot, execute locally.
5. Otherwise return a redirection response such as:

```text
-MOVED 7421 10.0.0.12:7000\r\n
```

The client can cache the slot map and retry against the owner. During migration, an `ASK`-style temporary redirection can be used, but its semantics must be specified.

### 14.4 Multi-key commands

For commands such as `MGET`, `MSET`, `DEL`, and transactions:

- extract every key;
- compute every slot;
- require all keys to share a slot in the initial cluster implementation;
- return a `CROSSSLOT` error otherwise.

This keeps atomicity comprehensible. Multi-slot distributed transactions are a separate advanced feature.

### 14.5 Slot migration

Implement migration in stages:

1. Mark a slot as `MIGRATING` on the old owner and `IMPORTING` on the new owner.
2. Copy existing keys in bounded batches.
3. Track keys changed during migration.
4. Forward or temporarily redirect new accesses according to the migration state.
5. Verify the destination has every key and expected version.
6. Atomically update the authoritative slot map/epoch.
7. Remove old copies after the migration is committed and safe.

A simpler initial implementation may pause writes to the slot during the final cutover. Document the availability trade-off. Never delete the source copy before destination verification.

### 14.6 Cluster tests

- Compute slots consistently across server and client SDK.
- Route a key to the owner.
- Return and follow `MOVED` redirection.
- Reject cross-slot multi-key operations.
- Migrate a slot with existing keys and verify values after cutover.
- Interrupt migration and verify it can resume or safely roll back.
- Simulate an unavailable owner and display the affected slot state in the console.

---

## 15. Observability and admin API

The dashboard must not read internal Go maps directly. Expose a documented admin API on a separate listener, ideally bound to localhost in development and protected in shared environments.

### 15.1 Suggested HTTP endpoints

| Endpoint | Purpose |
|---|---|
| `GET /api/v1/health` | Liveness/readiness and role |
| `GET /api/v1/info` | Server version, uptime, role, configuration summary |
| `GET /api/v1/metrics` | Structured metrics snapshot |
| `GET /api/v1/keyspace?cursor=&count=` | Paginated key metadata, not unrestricted value dumps |
| `GET /api/v1/key/{key}` | Inspect one key with type/TTL/size; redact sensitive values if configured |
| `GET /api/v1/replication` | Primary/replica offsets, lag, links, sync status |
| `GET /api/v1/cluster` | Node membership, slot ownership, migration state |
| `GET /api/v1/pubsub` | Channels, patterns, subscriber counts, queue metrics |
| `GET /api/v1/benchmark/runs` | Past benchmark summaries |
| `POST /api/v1/benchmark` | Start an approved benchmark profile |
| `GET /api/v1/events` | SSE event stream for commands, metrics, and topology changes |

The key inspection endpoint must have pagination and response limits. Do not expose an unbounded “dump all values” API to the browser.

### 15.2 SSE event types

Possible event names:

```text
command.completed
command.failed
metrics.sample
replication.state
replication.lag
cluster.topology
cluster.slot_moved
pubsub.message
persistence.snapshot
persistence.rewrite
server.warning
```

Use sampling and filtering for high-volume events. A command stream should be configurable (for example, only slow commands, errors, or a sampled subset), otherwise the dashboard itself can become a performance problem.

### 15.3 Metrics to expose

**Performance:**

- commands per second;
- operations by command;
- p50 / p95 / p99 command latency;
- TCP connections and active clients;
- parser errors;
- bytes received/sent.

**Storage:**

- key count by type;
- estimated keyspace memory;
- process heap / RSS where available;
- expiry checks and expired keys;
- evictions by policy;
- rejected writes due to memory pressure.

**Persistence:**

- AOF bytes and records;
- last durable sequence;
- fsync duration;
- snapshot size and duration;
- rewrite state and duration;
- recovery duration and recovered sequence.

**Replication:**

- connected replicas;
- primary and replica offsets;
- lag in records/bytes/time;
- reconnects;
- full and partial sync counters.

**Messaging:**

- published messages/s;
- delivered messages/s;
- active subscribers;
- dropped messages;
- slow subscriber disconnects;
- queue bytes.

**Cluster:**

- healthy nodes;
- owned slots;
- migrating/importing slots;
- redirect count;
- slot migration throughput and errors.

---

## 16. Management console UI

Build the frontend after the server has a stable admin API. The console is an observability application, not merely a CRUD interface.

### 16.1 Visual direction

Use a modern infrastructure dashboard:

- dark neutral background with restrained accent colors;
- clear typography and high-contrast metric values;
- dense but readable tables;
- consistent status semantics (`healthy`, `degraded`, `down`, `migrating`);
- responsive layout for laptop and tablet;
- empty, loading, error, and disconnected states for every page;
- no decorative chart without a real data source.

### 16.2 Main application layout

```text
+----------------------------------------------------------------+
| Relay logo     Environment: Local     Node: relay-1     Health  |
+------------------+---------------------------------------------+
| Overview         |                                             |
| Keyspace         |   Page content                              |
| Command Stream   |                                             |
| Replication      |                                             |
| Cluster          |                                             |
| Pub/Sub          |                                             |
| Memory           |                                             |
| Benchmarks       |                                             |
| Settings         |                                             |
+------------------+---------------------------------------------+
```

### 16.3 Pages and required features

#### A. Overview

- total keys;
- estimated keyspace memory and process memory;
- ops/sec;
- p95 latency;
- active TCP clients;
- eviction rate;
- primary/replica health;
- recent warnings;
- throughput and latency time-series charts.

#### B. Keyspace browser

- paginated `SCAN`-based key list;
- search by key/pattern;
- filter by type;
- display TTL and estimated size;
- inspect one key's value and type-specific fields;
- show value bytes safely (text preview plus hex/base64 option);
- show whether key is local or remote in cluster mode;
- read-only by default; destructive controls require confirmation and permission.

#### C. Live command stream

- command name;
- client address or safe client identifier;
- execution duration;
- success/error;
- request/response byte count;
- shard and slot;
- pause/resume and filters;
- sampling indicator so users understand that not every operation may be shown.

Do not log raw values by default. They may contain secrets or large binary data.

#### D. Replication topology

- primary and replica nodes displayed as a graph;
- node state and role;
- applied/acknowledged offsets;
- lag in bytes/records/time;
- last heartbeat and last sync;
- full-sync or partial-sync activity;
- manual promote action only with strong confirmation and a safe preflight check.

#### E. Cluster slot map

- all slots displayed as a grid or range visualization;
- color by owner node;
- identify unassigned, migrating, importing, and unhealthy slots;
- node filter;
- show key count/estimated bytes per slot if measured;
- migration progress and error details.

#### F. Pub/Sub inspector

- active channels;
- pattern subscriptions;
- subscriber count;
- publish/delivery rates;
- sample message payload with configurable redaction;
- slow-subscriber and dropped-message counters.

#### G. Memory page

- keyspace memory vs process memory;
- memory by data type;
- max-memory limit and configured policy;
- eviction activity;
- TTL/expiry activity;
- client output and pub/sub queue memory;
- alerts as usage approaches configured limits.

#### H. Benchmark runner

Profiles:

- `PING` throughput;
- `SET` / `GET` mix;
- mixed data-structure operations;
- pipelined commands;
- varying payload sizes;
- varying client concurrency;
- primary-only vs replica reads;
- pub/sub fan-out.

Controls:

- number of clients;
- total operations or duration;
- payload size;
- pipeline depth;
- read/write ratio;
- selected target node;
- selected test profile.

Results:

- ops/sec;
- p50/p95/p99 latency;
- throughput MB/s;
- errors/timeouts;
- CPU and memory sample;
- benchmark configuration and server commit/version.

The benchmark runner should warn before generating high load and should not run against an environment marked as production.

### 16.4 Frontend implementation order

1. Create the Next.js app and typed API client.
2. Add shared layout, navigation, environment selector, and node selector.
3. Implement overview cards using static mock data first.
4. Replace mock data with `/info` and `/metrics`.
5. Add a reconnecting SSE hook with cancellation and backoff.
6. Build keyspace browser with cursor pagination.
7. Build command stream and filters.
8. Build replication topology.
9. Build slot map.
10. Build pub/sub inspector.
11. Build memory page.
12. Build benchmark form and results page.
13. Add loading, empty, error, permission, and disconnected states.
14. Add Playwright end-to-end tests.

Never build the entire dashboard against hard-coded data and leave it that way. Mock data is only for initial layout development.

---

## 17. Security and operational safety

Even an educational system should not expose an unauthenticated administrative port to the public internet.

### Minimum safeguards

- bind admin API to localhost by default;
- separate data and admin listeners;
- support authentication before remote deployment;
- add command authorization / ACLs before exposing destructive commands;
- support TLS for untrusted networks in an advanced milestone;
- redact values from logs and command events by default;
- enforce request size and time limits;
- validate filesystem paths and prevent path traversal in snapshot/AOF configuration;
- use restrictive file permissions for persistence files;
- never accept a client-provided path for persistence operations;
- rate-limit admin endpoints and benchmark triggers;
- protect manual failover and cluster reconfiguration behind elevated permissions.

### Threat model to document

Consider:

- malformed protocol frames and integer overflow;
- memory exhaustion via huge bulk strings or pipelines;
- slow clients and slow subscribers;
- command floods;
- unauthorized data reads/writes;
- malicious key names and log injection;
- corrupted AOF/snapshot files;
- replica spoofing and untrusted replication peers;
- stale primary writing after failover;
- dashboard access leaking values or topology details.

---

## 18. Step-by-step implementation roadmap

This is the recommended order. Each phase has an output and a gate. Do not move forward just because the code compiles; satisfy the gate.

### Phase 0 — Define the contract and repository

**Tasks**

1. Create the Git repository named `relay`.
2. Add this guide as `docs/PROJECT_GUIDE.md` or the repository root `PROJECT_GUIDE.md`.
3. Write a short `README.md` describing the project and its non-goals.
4. Create the directory structure from Section 6.
5. Run `go mod init github.com/YOUR_GITHUB_USERNAME/relay`.
6. Add a Makefile with `fmt`, `test`, `race`, `build`, and `run` targets.
7. Add a JSON configuration file with listener addresses, memory limit, AOF path, snapshot path, and log level.
8. Add CI that runs formatting and tests.
9. Write `docs/consistency.md` before distributed implementation begins.

**Deliverables**

- repository skeleton;
- architecture note;
- configuration schema;
- build/test commands.

**Gate**

A fresh clone builds and runs an empty Relay server using one documented command.

### Phase 1 — TCP server lifecycle

**Tasks**

1. Implement a TCP listener.
2. Accept multiple client connections.
3. Give each connection a bounded lifecycle and explicit close handling.
4. Add read/write deadlines.
5. Handle EOF, half-close, client cancellation, and server shutdown.
6. Add structured connection logs with client IDs (do not log payloads).
7. Add graceful shutdown on SIGINT/SIGTERM.
8. Add integration tests with multiple concurrent clients.

**Deliverables**

- a server that accepts clients and responds to a temporary test handler;
- connection lifecycle tests.

**Gate**

The server handles concurrent connects/disconnects without goroutine leaks in the test scenario.

### Phase 2 — Protocol parser and encoder

**Tasks**

1. Write the protocol specification in `docs/protocol.md`.
2. Implement the incremental RESP-inspired parser.
3. Implement response encoding.
4. Add strict length, argument, and frame limits.
5. Support arbitrary binary bulk-string contents.
6. Support multiple frames in a single TCP stream.
7. Add incomplete-frame handling.
8. Add malformed-frame tests.
9. Add fuzz tests for parser input.
10. Add protocol golden tests for every response type.

**Deliverables**

- protocol package;
- protocol specification;
- parser fuzz target and test suite.

**Gate**

Parser handles partial reads, pipelined frames, binary data, and malformed frames without panic or unbounded allocation.

### Phase 3 — Command dispatcher and CLI

**Tasks**

1. Create a command registry containing name, arity, key extraction, flags, and handler.
2. Implement command normalization (for example, uppercase command name).
3. Validate argument counts before calling handlers.
4. Add `PING`, `ECHO`, `HELLO`, `QUIT`, and `INFO`.
5. Implement `relay-cli` with connect, command input, and response display.
6. Add request sequence numbers and ordered reply writing.
7. Add pipeline in-flight limits.
8. Document error codes and command behavior.

**Deliverables**

- usable CLI;
- command registry;
- initial command docs.

**Gate**

A user can run `relay-cli`, connect to Relay, issue `PING`, and pipeline multiple commands.

### Phase 4 — Single-shard storage engine and strings

**Tasks**

1. Implement the shard-owned keyspace map.
2. Implement typed entries and version numbers.
3. Add a bounded command queue and one execution goroutine for the shard.
4. Implement `SET`, `GET`, `DEL`, `EXISTS`, `MGET`, and `MSET`.
5. Implement `INCR`, `DECR`, `APPEND`, `STRLEN`, and `TYPE`.
6. Define integer parsing and overflow behavior.
7. Ensure command execution and key version updates happen in one serialized path.
8. Add table-driven tests and binary-value tests.

**Deliverables**

- working strings store;
- shard execution model;
- tested command semantics.

**Gate**

Concurrent clients see deterministic, serialized behavior for the same key, and all string tests pass under `go test -race`.

### Phase 5 — Lists, sets, hashes, sorted sets

**Tasks**

1. Implement list storage and commands.
2. Implement set storage and commands.
3. Implement hash storage and commands.
4. Implement sorted-set map plus ordered index.
5. Add wrong-type errors.
6. Define deterministic test behavior for unordered collections.
7. Add randomized model-based tests against simple reference implementations.
8. Add memory accounting hooks for each value type.

**Deliverables**

- all five data types;
- command reference table;
- data-structure tests.

**Gate**

Every command in Section 8.3 passes tests, including duplicate, missing, and wrong-type cases.

### Phase 6 — TTL and active expiration

**Tasks**

1. Add absolute expiry timestamps to entries.
2. Implement `EXPIRE`, `PEXPIRE`, `TTL`, `PTTL`, and `PERSIST`.
3. Add lazy expiration to key lookup.
4. Add a bounded active expiration loop per shard.
5. Inject a clock in tests.
6. Define behavior when an expired key is watched or accessed.
7. Update memory/key counters when entries expire.
8. Add expiry metrics.

**Deliverables**

- complete TTL path;
- expiry tests and metrics.

**Gate**

Expired keys are never returned after their deadline, even if the active sweeper has not yet examined them.

### Phase 7 — Memory limits and eviction

**Tasks**

1. Track estimated keyspace bytes by data type.
2. Track client output and internal queue bytes separately.
3. Add max-memory configuration.
4. Implement `noeviction` first.
5. Implement sampled LRU eviction.
6. Implement volatile-LRU.
7. Implement LFU counters and sampled LFU.
8. Add volatile-LFU.
9. Add eviction and rejected-write metrics.
10. Write stress tests for memory pressure and slow clients.

**Deliverables**

- max-memory enforcement;
- documented eviction policies;
- memory dashboard data model.

**Gate**

Writes cannot exceed the configured budget without either evicting eligible keys or returning a documented error; queues remain bounded.

### Phase 8 — AOF persistence

**Tasks**

1. Define the binary AOF record format and version.
2. Implement canonical mutation encoding.
3. Add the single AOF writer and bounded queue.
4. Add sequence assignment and CRC32 verification.
5. Implement `always`, `everysec`, and `no` fsync modes.
6. Ensure commands are acknowledged only according to the chosen durability semantics.
7. Implement startup replay.
8. Handle a torn final record.
9. Fail safely on middle-of-file corruption.
10. Add process-kill recovery tests.

**Deliverables**

- AOF writer and replay engine;
- durability documentation;
- crash-recovery tests.

**Gate**

A restart recovers all writes promised by the configured durability mode, and corruption is detected rather than silently ignored.

### Phase 9 — Snapshots and log compaction

**Tasks**

1. Define the versioned snapshot format.
2. Implement consistent snapshot boundaries.
3. Write snapshots to a temporary file.
4. Flush, fsync, and atomically rename snapshots.
5. Load the latest valid snapshot on startup.
6. Replay only AOF records after the snapshot sequence.
7. Implement safe AOF rewrite or snapshot-based log truncation.
8. Add snapshot scheduling and manual admin trigger.
9. Add recovery duration and snapshot metrics.
10. Test snapshots with every data type and TTL.

**Deliverables**

- snapshot writer/loader;
- AOF compaction;
- recovery test suite.

**Gate**

Snapshot + AOF tail restores the same logical state as replaying the complete AOF.

### Phase 10 — Go client library and benchmark CLI

**Tasks**

1. Wrap TCP connection handling in `pkg/relayclient`.
2. Add connection timeout and reconnect policy.
3. Add typed command helpers for common commands.
4. Support pipelined request batches.
5. Add response decoding and protocol error types.
6. Build `relay-bench` with configurable clients, operations, payload size, and pipeline depth.
7. Report ops/sec, throughput, and latency percentiles.
8. Save benchmark results as JSON.
9. Add a test ensuring the client handles server disconnects cleanly.

**Deliverables**

- Go client SDK;
- benchmark CLI;
- reproducible benchmark JSON.

**Gate**

A separate Go program can use Relay without depending on internal server packages.

### Phase 11 — Primary/replica replication

**Tasks**

1. Add node role and replication configuration.
2. Define replication IDs, epochs, and offsets.
3. Publish committed AOF mutation records to a bounded replication backlog.
4. Implement replica handshake.
5. Implement incremental synchronization.
6. Implement full synchronization using snapshot plus log tail.
7. Add replica apply path and offset acknowledgements.
8. Add reconnect with exponential backoff.
9. Add `ROLE`, `INFO REPLICATION`, and optional `WAIT`.
10. Add Docker Compose primary + replica environment.
11. Test lag, reconnect, partial sync, full sync, and restart.

**Deliverables**

- one primary and at least one replica;
- replication status output;
- failure/recovery tests.

**Gate**

Replica state converges to the primary's committed stream in order, and the dashboard can report the exact offset difference.

### Phase 12 — Manual failover and fencing

**Tasks**

1. Define primary epochs and node identities.
2. Implement a safe promotion command or admin operation.
3. Require preflight checks on old-primary status and replica offset.
4. Fence the former primary so stale-epoch writes are rejected.
5. Reconfigure remaining replicas to follow the new primary.
6. Persist promotion metadata safely.
7. Add failure tests for old-primary restart and network partitions.
8. Document possible acknowledged-write loss under asynchronous replication.

**Deliverables**

- controlled manual failover;
- fencing tests;
- failover runbook.

**Gate**

A previously demoted primary cannot resume accepting writes under an obsolete epoch.

### Phase 13 — Pub/Sub

**Tasks**

1. Implement channel subscription registries.
2. Implement `SUBSCRIBE` and `UNSUBSCRIBE`.
3. Implement `PUBLISH`.
4. Add pattern subscriptions and unsubscriptions.
5. Add per-client bounded output queues.
6. Implement slow-subscriber policy.
7. Add message and queue metrics.
8. Add multi-client integration tests.
9. Add node-local pub/sub inspector API.
10. Add cluster-wide relay only after local behavior is stable.

**Deliverables**

- channel and pattern pub/sub;
- bounded fan-out;
- pub/sub metrics.

**Gate**

A slow subscriber cannot block publishers or exhaust unbounded memory.

### Phase 14 — Transactions and WATCH

**Tasks**

1. Add per-connection transaction state.
2. Add key-version observation for `WATCH`.
3. Implement `MULTI` command queueing.
4. Implement `DISCARD` and `UNWATCH`.
5. Validate command queue before commit.
6. Append a transaction as one atomic AOF record.
7. Execute without interleaving within one shard.
8. Abort when a watched key's version changes.
9. Enforce one-shard / one-slot transaction scope.
10. Add concurrent-client and crash-recovery tests.

**Deliverables**

- transaction support;
- optimistic-locking tests;
- transaction documentation.

**Gate**

Watched-key conflicts abort correctly and committed transaction batches recover atomically.

### Phase 15 — Cluster slots and routing

**Tasks**

1. Define the key hash and slot algorithm.
2. Implement slot computation in server and client.
3. Load node membership and slot ownership from config.
4. Add cluster metadata inspection.
5. Implement key extraction for every command.
6. Route local commands to the owning node.
7. Return `MOVED` for remote ownership.
8. Add client-side slot map cache and redirection retry.
9. Reject cross-slot multi-key commands.
10. Add three-node Docker Compose environment.

**Deliverables**

- three-node cluster;
- key routing;
- slot map API.

**Gate**

A client can write and read keys owned by all nodes and receives correct redirection when connected to the wrong node.

### Phase 16 — Slot migration and rebalancing

**Tasks**

1. Define importing and migrating slot states.
2. Add bounded key export/import.
3. Add version checks for copied keys.
4. Define behavior for writes during migration.
5. Add final cutover and slot map epoch update.
6. Verify the destination before deleting source data.
7. Add progress and error metrics.
8. Test interruption and restart during migration.
9. Add an admin-triggered migration operation.

**Deliverables**

- slot migration;
- resharding progress;
- migration runbook.

**Gate**

Migration preserves key data through success, interruption, and restart scenarios covered by tests.

### Phase 17 — Admin API and management dashboard

**Tasks**

1. Implement the separate admin HTTP listener.
2. Add health, info, metrics, keyspace, replication, cluster, and pub/sub endpoints.
3. Add paginated keyspace browsing.
4. Add SSE with filters and event sampling.
5. Create the Next.js dashboard.
6. Build overview metrics and time-series charts.
7. Build keyspace browser and key inspector.
8. Build command stream.
9. Build replication topology.
10. Build slot map.
11. Build pub/sub inspector.
12. Build memory view.
13. Build benchmark runner and result history.
14. Add authentication/authorization for admin actions.
15. Add frontend loading, error, empty, and offline states.
16. Add Playwright tests.

**Deliverables**

- usable management console;
- typed admin API;
- end-to-end tests.

**Gate**

A user can operate and inspect the local multi-node demo from the console without manually editing server memory or querying internal debug endpoints.

### Phase 18 — Hardening, chaos testing, documentation, release

**Tasks**

1. Run `go test ./...` and `go test -race ./...`.
2. Run parser fuzz tests for a sustained period.
3. Add CPU and heap profiling scenarios.
4. Add load tests with varied payload sizes and client counts.
5. Kill nodes during writes and replication.
6. Inject network delay and packet loss in a test environment.
7. Test disk-full and permission-denied behavior.
8. Test slow consumers and output-buffer limits.
9. Test slot migration interruption.
10. Review all claims in README against implemented behavior.
11. Add architecture diagram and protocol examples.
12. Add operational runbooks and a demo script.
13. Tag a versioned release.

**Deliverables**

- test report;
- benchmark report;
- architecture and operations docs;
- reproducible demo;
- release tag.

**Gate**

A reviewer can clone the repository, run the demo, inspect the dashboard, run tests, and understand the system's guarantees and limitations.

---

## 19. Local development setup

### 19.1 Prerequisites

Install:

- Go (current stable release);
- Node.js LTS and a package manager such as pnpm;
- Git;
- Docker Engine and Docker Compose plugin;
- Make (optional but recommended).

Verify:

```bash
go version
node --version
pnpm --version
docker --version
docker compose version
```

### 19.2 Create the repository

```bash
mkdir relay
cd relay
git init
go mod init github.com/YOUR_GITHUB_USERNAME/relay
mkdir -p cmd/relay-server cmd/relay-cli cmd/relay-bench
mkdir -p internal/{config,server,protocol,command,engine,storage,expiry,eviction,persistence,replication,pubsub,transaction,cluster,admin,observability}
mkdir -p pkg/relayclient clients/typescript dashboard tests docs configs deployments/docker scripts
```

Replace `YOUR_GITHUB_USERNAME` with your actual GitHub username.

### 19.3 First server milestone

Create `cmd/relay-server/main.go`, load config, start the TCP listener, and shut down cleanly on SIGINT/SIGTERM. At this point, the server may only support a temporary `PING` handler. Keep the first commit small and runnable.

### 19.4 Create the dashboard

From the repository root:

```bash
pnpm create next-app dashboard --ts --eslint --app --src-dir --tailwind
```

Choose the project structure you prefer, but keep the dashboard in its own directory and use a typed API client. The dashboard does not need to be functional until the admin API exists.

### 19.5 Suggested developer commands

Add a Makefile with commands similar to:

```makefile
.PHONY: fmt test race build run dashboard

fmt:
	gofmt -w ./cmd ./internal ./pkg

test:
	go test ./...

race:
	go test -race ./...

build:
	go build ./cmd/relay-server
	go build ./cmd/relay-cli
	go build ./cmd/relay-bench

run:
	go run ./cmd/relay-server

dashboard:
	cd dashboard && pnpm dev
```

Adjust paths if your package layout changes. Add linting and static analysis after the basic build works.

---

## 20. Configuration example

An initial `configs/relay.example.json` could look like this:

```json
{
  "node_id": "relay-1",
  "role": "standalone",
  "listen_addr": "127.0.0.1:7000",
  "admin_addr": "127.0.0.1:7100",
  "data_dir": "./data/relay-1",
  "shards": 1,
  "max_memory_bytes": 536870912,
  "eviction_policy": "noeviction",
  "protocol": {
    "max_frame_bytes": 16777216,
    "max_bulk_bytes": 8388608,
    "max_arguments": 1024,
    "max_pipeline_inflight": 256,
    "max_client_output_bytes": 8388608
  },
  "persistence": {
    "aof_enabled": true,
    "aof_fsync": "everysec",
    "snapshot_interval_seconds": 300,
    "aof_rewrite_threshold_bytes": 67108864
  },
  "replication": {
    "primary_addr": "",
    "backlog_bytes": 67108864,
    "heartbeat_interval_ms": 1000
  },
  "logging": {
    "level": "info",
    "format": "json"
  }
}
```

This is an illustrative starting configuration. Validate every field at startup, reject unknown enum values, and avoid silently accepting invalid or contradictory settings. Do not commit real credentials or production secrets.

---

## 21. Docker Compose topology

Build these local environments separately rather than trying to launch every component on day one.

### Environment A: single node

- `relay-1` data listener: `7000`
- `relay-1` admin listener: `7100`
- dashboard: `3000`

### Environment B: replication

- `relay-primary`: `7000` / admin `7100`
- `relay-replica-1`: `7001` / admin `7101`
- optional `relay-replica-2`: `7002` / admin `7102`
- dashboard: `3000`

### Environment C: sharded cluster

- `relay-node-1`: `7000`
- `relay-node-2`: `7001`
- `relay-node-3`: `7002`
- admin ports in a separate range;
- dashboard: `3000`.

Persist each node's data directory in a separate named volume. Use health checks. Keep the data network private to the Compose project. The admin API should not be exposed publicly by default.

---

## 22. Testing strategy

### 22.1 Test pyramid

| Test type | What it proves | Examples |
|---|---|---|
| Unit | Local function behavior | parser lengths, hash slots, list operations |
| Property/model | Invariants over many operations | sorted-set order, set uniqueness, TTL behavior |
| Fuzz | Robustness against arbitrary input | protocol parser, snapshot decoder |
| Integration | Components work together | TCP command, AOF restart, replica sync |
| End-to-end | User workflow works | dashboard key browser, benchmark run |
| Chaos/failure | Behavior under faults | process kill, delay, disk error, migration interruption |
| Performance | Measured capacity and regressions | pipelining, mixed workload, pub/sub fan-out |

### 22.2 Essential correctness properties

- A key has exactly one type at a time.
- A missing or expired key behaves consistently across all commands.
- A shard processes its mutations in a well-defined order.
- AOF sequence numbers never move backward.
- Replay of the same committed AOF stream produces the same logical state.
- A valid snapshot plus its AOF tail equals full AOF replay.
- A replica never applies an offset twice or out of order.
- A watched-key version change aborts the transaction.
- A slow subscriber cannot block unrelated publishers indefinitely.
- A key's slot calculation is identical in server and client implementations.
- A stale primary epoch cannot commit writes after promotion fencing.
- Every externally influenced queue and frame allocation is bounded.

### 22.3 Race and stress testing

Run regularly:

```bash
go test ./...
go test -race ./...
go test -run TestReplication -count=50 ./tests/integration/...
go test -fuzz=FuzzParseFrame -fuzztime=60s ./internal/protocol
```

The exact fuzz command depends on the final package and fuzz target names. Add repeatable seed corpora for previously discovered parser bugs.

### 22.4 Fault injection scenarios

Use Docker or a test harness to simulate:

- abrupt primary process termination;
- replica restart during full sync;
- network delay and temporary disconnection;
- one-way network partition;
- AOF disk write failure;
- disk full;
- malformed or corrupted snapshot;
- slow TCP reader;
- subscriber that never reads;
- dashboard reconnecting after server restart;
- cluster node unavailable during a slot move.

Record expected behavior before running the test. A test is useful only when it checks a clearly defined guarantee.

---

## 23. Benchmark methodology

Do not compare Relay to Redis using one command and claim general superiority. Report the exact test conditions.

### 23.1 Benchmark dimensions

Vary:

- clients: 1, 10, 50, 100, 500;
- payloads: 16 B, 128 B, 1 KiB, 16 KiB;
- pipeline depths: 1, 8, 32, 128;
- workload: read-heavy, write-heavy, mixed, data structures, pub/sub;
- deployment: one shard, multiple shards, primary, replica read;
- persistence: disabled, `everysec`, `always`;
- memory policy: `noeviction`, LRU, LFU.

Use a warm-up period and multiple measured runs. Report median and spread, not only the best result.

### 23.2 Metrics

- operations per second;
- bytes per second;
- p50/p95/p99 latency;
- error and timeout count;
- CPU utilization;
- heap and RSS;
- GC pause / allocation rate for Go;
- persistence latency and fsync count;
- replication lag;
- queue pressure and dropped pub/sub messages.

### 23.3 Benchmark report template

```text
Relay benchmark report
----------------------
Commit:
Date:
Machine / CPU / RAM:
OS / kernel:
Go version:
Relay configuration:
Persistence mode:
Topology:
Clients:
Pipeline depth:
Payload size:
Command mix:
Warm-up duration:
Measurement duration:

Results:
  operations/sec:
  throughput MB/sec:
  p50 latency:
  p95 latency:
  p99 latency:
  errors/timeouts:
  CPU:
  RSS:
  replication lag:

Notes / anomalies:
```

Include raw JSON output in the repository or attach it to a release. Be honest about runs that are not directly comparable.

---

## 24. Documentation you should maintain

Create and update these documents during the relevant phase, not at the end:

- `README.md` — elevator pitch, features, limitations, quick start, demo screenshot.
- `docs/architecture.md` — components, ownership boundaries, data flow, diagrams.
- `docs/protocol.md` — frame types, binary safety, limits, errors, pipelining.
- `docs/commands.md` — every command, arguments, response, edge cases.
- `docs/consistency.md` — ordering, durability, replication, stale reads, failover.
- `docs/persistence.md` — AOF format, snapshots, recovery, compaction.
- `docs/replication.md` — handshake, offsets, partial/full sync, lag, promotion.
- `docs/cluster.md` — hash function, slots, routing, migration, cross-slot rules.
- `docs/operations.md` — deployment, backup, restore, failover, troubleshooting.
- `docs/benchmarks.md` — methodology and results.
- `CHANGELOG.md` — user-visible changes per release.

### Architecture decision records (ADRs)

For decisions that are expensive to reverse, add short ADRs, for example:

- ADR-001: Go and per-shard event loops
- ADR-002: RESP-inspired binary-safe framing
- ADR-003: AOF record envelope and sequence offsets
- ADR-004: Snapshot consistency boundary
- ADR-005: Asynchronous replication semantics
- ADR-006: Slot-based cluster partitioning
- ADR-007: Manual failover before consensus-backed failover

Each ADR should state context, decision, alternatives, consequences, and date.

---

## 25. Suggested Git milestones

Keep the commit history readable and demonstrate your own engineering progression. Example sequence:

```text
chore: initialize Relay repository and build tooling
feat(server): add TCP listener and graceful shutdown
feat(protocol): implement binary-safe request parser
feat(protocol): support pipelining and bounded frames
feat(cli): add interactive Relay client
feat(storage): implement shard-owned string store
feat(storage): add list set hash and sorted-set types
feat(expiry): implement lazy and active TTL expiration
feat(memory): add memory accounting and eviction policies
feat(persistence): add binary AOF writer and replay
feat(persistence): add snapshots and safe compaction
feat(client): publish Go client library
feat(replication): stream primary mutations to replicas
feat(replication): add full and partial synchronization
feat(replication): add manual promotion and fencing
feat(pubsub): add channels and pattern subscriptions
feat(transaction): add MULTI EXEC WATCH semantics
feat(cluster): add hash slots and MOVED routing
feat(cluster): implement slot migration
feat(admin): expose metrics and operational API
feat(dashboard): add Relay management console
feat(bench): add reproducible benchmark runner
 test: add crash and network fault scenarios
 docs: publish architecture and operations guides
```

Use conventional commit prefixes consistently. Do not fabricate commits or claim work was authored by a tool or person who did not author it.

---

## 26. Demo scenario for your portfolio

Your final demonstration should show one coherent story rather than a collection of unrelated screenshots.

1. Launch a three-node environment from Docker Compose.
2. Open the Relay dashboard and show all nodes healthy.
3. Connect with `relay-cli` and create several keys of different data types.
4. Open Keyspace and inspect a string, hash, list, set, and sorted set.
5. Set a TTL and watch the key expire in the Memory/Keyspace view.
6. Run a pipelined benchmark and show ops/sec plus p95/p99 latency.
7. Publish a message and show it arriving in the Pub/Sub inspector.
8. Write to the primary and show replica offsets advancing.
9. Stop the primary and demonstrate the documented manual failover procedure.
10. Show the new primary and its replica topology.
11. Run a cluster key-routing example and show a `MOVED` redirection or client retry.
12. Start a slot migration and show its progress and final ownership.
13. Restart a node and demonstrate AOF/snapshot recovery.
14. Finish with the architecture diagram, test report, benchmark methodology, and explicit limitations.

A strong demo explains not only that something works, but also what consistency and durability guarantee it provides.

---

## 27. What to build first this week

Do not begin with replication or the dashboard. Your first deliverable should be a tiny but correct single-node TCP database.

### Session 1: repository and server

- Create the repo and Go module.
- Add config loading and validation.
- Start a TCP listener.
- Add graceful shutdown.
- Write a test that connects and disconnects.

### Session 2: protocol

- Implement array + bulk-string request parsing.
- Implement simple-string, error, integer, bulk, and array replies.
- Add binary payload and partial-read tests.

### Session 3: command engine

- Add command registry.
- Add `PING`, `ECHO`, and `HELLO`.
- Build `relay-cli`.
- Add a pipelining test.

### Session 4: strings store

- Add a single shard event loop.
- Implement `SET`, `GET`, `DEL`, `EXISTS`, and `TYPE`.
- Add concurrency and race tests.

### Session 5: semantics and docs

- Add `MSET`, `MGET`, and `INCR`.
- Write command behavior docs.
- Add integration tests and a short demo script.

**End-of-week target:** a cleanly structured Go TCP server that accepts multiple clients, parses binary-safe requests, supports pipelining, and stores strings correctly. That is a real foundation for the rest of Relay.

---

## 28. Common mistakes to avoid

1. **Building the dashboard first.** It creates a convincing shell around a server that does not exist. Build the admin API from real metrics first.
2. **Treating TCP reads as messages.** TCP is a byte stream. Always parse frames by declared lengths.
3. **Using string splitting for the protocol.** It breaks binary values and embedded whitespace.
4. **Mutating storage from connection goroutines.** This creates races and unclear command ordering. Route all mutations through shard ownership.
5. **Adding multiple shards too early.** First prove the single-shard model and persistence order.
6. **Acknowledging before the promised durability point.** This makes AOF guarantees misleading.
7. **Implementing snapshots without a consistency boundary.** A snapshot that mixes states from different moments may not be recoverable.
8. **Calling a heartbeat-based promotion consensus.** It is not. Split-brain protection needs fencing and, for automated election, a consensus design.
9. **Unbounded queues.** A slow client or subscriber can exhaust memory even when the keyspace is within its limit.
10. **Using one benchmark number.** Latency and throughput vary with payload size, pipeline depth, persistence, and concurrency.
11. **Calling pub/sub durable.** Ephemeral fan-out is not a retained event log.
12. **Claiming Redis/Kafka compatibility.** A similar idea or command name does not mean compatible protocol or semantics.
13. **Skipping failure tests.** Distributed behavior is defined by what happens when something stops working.
14. **Adding every feature before writing docs.** Write the semantics while they are still small enough to reason about.

---

## 29. Final feature checklist

Use this list for project tracking. Mark a feature complete only after its tests and documentation exist.

### Core server

- [ ] TCP server and graceful shutdown
- [ ] Binary-safe RESP-inspired parser and encoder
- [ ] Pipelining with ordered replies
- [ ] Bounded frames, queues, and output buffers
- [ ] Command registry and CLI
- [ ] Single-shard execution loop

### Data engine

- [ ] Strings
- [ ] Lists
- [ ] Sets
- [ ] Hashes
- [ ] Sorted sets
- [ ] Type checking and command edge cases
- [ ] Lazy TTL expiration
- [ ] Active TTL expiration
- [ ] Max-memory enforcement
- [ ] LRU and LFU eviction variants

### Persistence

- [ ] Binary AOF records
- [ ] Configurable fsync policy
- [ ] Crash recovery
- [ ] Versioned snapshots
- [ ] Snapshot/AOF consistency boundary
- [ ] Safe compaction or rewrite
- [ ] Corruption and torn-write tests

### Distributed features

- [ ] Primary/replica roles
- [ ] Full synchronization
- [ ] Partial synchronization
- [ ] Replication offsets and lag metrics
- [ ] Manual promotion and fencing
- [ ] Channel pub/sub
- [ ] Pattern pub/sub
- [ ] Slow-subscriber handling
- [ ] MULTI/EXEC/DISCARD
- [ ] WATCH/UNWATCH
- [ ] Hash slots and cluster routing
- [ ] Cross-slot validation
- [ ] Slot migration and rebalancing
- [ ] Consensus-backed election (advanced, optional)

### Console and release

- [ ] Admin HTTP API
- [ ] SSE live event feed
- [ ] Overview dashboard
- [ ] Keyspace browser
- [ ] Command stream
- [ ] Replication topology
- [ ] Cluster slot map
- [ ] Pub/Sub inspector
- [ ] Memory charts
- [ ] Benchmark runner and history
- [ ] Docker Compose demo
- [ ] CI and race tests
- [ ] Chaos/fault tests
- [ ] Architecture, protocol, consistency, and operations docs
- [ ] Reproducible demo and benchmark report

---

## 30. Final recommendation

Treat Relay as a sequence of increasingly difficult engineering problems, not one giant implementation.

The most valuable order is:

**TCP + protocol → command engine → single-shard storage → data structures → TTL/eviction → AOF/snapshots → client/benchmark → replication → failover → pub/sub → transactions → cluster routing → migration → admin API/dashboard → hardening.**

A correct implementation of the first half is already a substantial systems project. Completing replication and a three-node cluster with tested recovery turns it into a strong distributed-systems portfolio project. The advanced consensus and durable-stream extensions can follow once the foundations are demonstrably correct.

The strongest final submission is not the one with the most feature names. It is the one whose protocol, persistence, ordering, recovery, and failure guarantees are implemented, measured, tested, and explained honestly.
