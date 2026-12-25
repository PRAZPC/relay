# Architecture
@ architecture | Architecture overview | internal/server/server.go
Trace the synchronous write path and the background work around it.
## Write path
<architecture-map></architecture-map>

The CLI uses relayclient.Do. A parser reconstructs one array. The server enforces connection and role policy, then Engine.Execute selects a handler. For a plain persistent SET, the engine plans memory, records the change, applies it and returns a frame. [Step through SET](/relay/architecture/request-lifecycle/).

## Execution and storage
Read paths may share the engine lock. Writes serialize planning, logging and application so two clients cannot spend the same free bytes. Collections stage a private value before logging. Transactions use undo state across commands. Storage owns deadline and access bookkeeping.

## Independent work
Expiration and compaction take turns with requests under the engine lock. Replicas poll the primary separately. Pub/Sub deliveries use bounded queues. An offline migration tool opens stopped nodes’ files. [Browse package boundaries](/relay/architecture/source/).

@ architecture/request-lifecycle | How a SET command works inside Relay | internal/engine/engine.go | trace
Follow SET name Prazwal from the interactive prompt to the reply.
## Request trace
The default path assumes a writable standalone server, AOF enabled and room for a new key. Change the path to examine exceptions. Use left and right arrows inside the trace.

<div id="lab"></div>

## What to watch
The engine lock spans planning, log sync and application. A reply lost after sync leaves the client uncertain. For a conditional miss no mutation is prepared. Compare the [wire frame](/relay/architecture/protocol/) and [log record](/relay/architecture/persistence/).

@ architecture/protocol | TCP and wire protocol | internal/protocol/parser.go | wire
Inspect a command as an array of non-null bulk strings.
## Encode a request
Enter whitespace-separated arguments like the interactive CLI. Edit a value to include a multibyte character.

<div id="lab"></div>

## Parser boundaries
TCP is a byte stream. One read might contain half a bulk string or several requests. ParseNext reads the type marker, bounded CRLF lines and exact payload lengths. CommandArgs rejects empty arrays, nulls and non-bulk elements. Limits include 16 MiB per frame, 8 MiB per bulk and 1024 elements including the command.

## Decode replies
|Marker|Interpretation|
|---|---|
|+|Simple text through CRLF|
|-|Server error line|
|:|Decimal integer|
|$|Byte count, then data and CRLF. −1 means null|
|*|Element count followed by frames. −1 means null|

Pipelining concatenates complete requests. Keep a FIFO of pending calls and consume a full reply for each. Malformed framing can close the connection. [Build a client](/relay/clients/protocol/).

@ architecture/lifecycle | Server and connections | internal/server/server.go
Follow startup, client handling and shutdown in Run.
## Startup
Load JSON and overrides, validate topology and TLS, resolve any promotion file and bind TCP. The server opens the AOF and replays before the accept loop. It applies the budget after recovery, starts maintenance and registers cancellation.

## Request loop
A tracked goroutine owns the parser, encoder, authentication state, transaction and optional subscriber. Ordinary requests have a 60-second read deadline and sends have 15 seconds. Subscriptions clear the read deadline while the loop multiplexes incoming commands and pushed messages.

## Errors and shutdown
A parser error can produce a protocol error then disconnect. A wrong argument count usually returns ERR and leaves the connection usable. QUIT returns OK and closes. Stop closes the listener and clients. The server waits for handlers and maintenance and closes persistent engines before returning.

@ architecture/memory-management | Memory management and eviction | internal/storage/memory.go | memory
Estimate logical dataset bytes and see which keys survive a write.
## Budget calculator
Use a single item for a list or set, field and value for a hash, member and score for a sorted set, or a member followed by coordinates for a vector. Separate parts with spaces. The example string costs 64 + 4 + 7 = 75 bytes.

<div id="lab"></div>

## Accounting
Each key pays 64 bytes plus UTF-8 key bytes. Add string bytes directly. Per item add 16 for a list, 32 for a set, 48 for a hash pair, 40 for a scored member or 56 for a vector member. Include item, field, value and member text as applicable, plus eight bytes per vector coordinate. Process memory also includes allocator overhead, goroutines, staging and buffers.

## Eviction order
PlanWrite subtracts replaced charges and allows non-growing replacements even above a lowered limit. Growth must fit after reclaiming expired keys. A recovered over-budget dataset cannot evict live entries to fund growth. Otherwise Relay excludes targets, scans eligible entries and sorts them. Volatile policies require deadlines. LFU compares frequency first and uses recency for ties. LRU compares last-use sequence. Sorting c candidates costs O(c log c).

Insufficient candidates leave live keys intact. A recorded eviction includes victims so replay avoids recomputing the policy. Read accesses since the last saved state may be lost on restart.

@ architecture/persistence | Persistence and recovery | internal/persistence/aof.go | aof
Explore append-only records, compaction and startup replay.
## Record layout
For a plain SET name Prazwal with no eviction, 25 header bytes plus 36 payload bytes make a 61-byte record. Multi-byte integers use big-endian order.

<div id="lab"></div>

## Replay rules
Startup takes an exclusive lock. Replay checks magic, version, header CRC32, consecutive sequence starting at one, length and payload CRC32 before applying the mutation. It trims an incomplete final record. A complete invalid record or unfinished checkpoint fails recovery. Checksums detect damage but do not authenticate files.

## Durability window
An append and file sync precede application and acknowledgement. After sync but before OK, a crash may leave a recoverable change the client never saw confirmed. Check state before retrying increments. On failed write or sync the AOF attempts rollback and rejects further writes until restart. Failed rollback leaves the outcome uncertain. Memory-only nodes start empty.

## Snapshot and compaction
COMPACT holds the engine lock during replacement. A checkpoint has start, entry data and end records. It saves live values, versions, eviction state and absolute deadlines. The replacement file is synced and installed before further appends. Budget extra disk and pause time. A snapshot may exceed a short history in size.

@ architecture/source | Source explorer | internal/engine/engine.go
Open a file to jump to function declarations in the audited Go revision.
## Package map
Start with cmd/relay-cli → pkg/relayclient → internal/protocol. Across TCP, follow internal/server → internal/engine → internal/storage and internal/persistence. The engine uses direct dispatch and a collection table. The generic command registry does not define the live inventory.

<source-map></source-map>

@ distributed/replication | Replication and consistency | internal/server/replica.go | none | Distributed systems
A replica serves an in-memory copy and polls a TLS primary for changes.
## Initial synchronization
Use separate directories, credentials shared through RELAY_PASSWORD and a certificate/key pair on each listener. Set role to primary on the source. On the replica set role to replica and replication.primary_addr to the primary host and port. Set replication.primary_ca_file for a private CA.

~~~json
{"node_id":"reader","role":"replica","listen_addr":"127.0.0.1:7001","tls":{"cert_file":"reader.pem","key_file":"reader.key"},"replication":{"primary_addr":"localhost:7000","primary_ca_file":"ca.pem","heartbeat_interval_ms":1000}}
~~~

Before the first complete checkpoint data reads return LOADING. The replica imports the checkpoint then swaps the active pointer. Writes return READONLY.

## Incremental synchronization
REPLSYNCINFO requests an AOF generation and byte offset, initially - 0. The primary can send FULL or DELTA. A NEXT header describes a record and its next boundary. The receiver advances only after applying a complete payload. A changed generation after compaction can force a full transfer. Without an AOF there is no resumable tail.

## Consistency
A record sequence orders records inside one file. The cursor identifies a byte position in a generation. Neither proves all replicas are current. Inspect REPLSTATUS for lag_bytes, last_success_unix_ms and stale state. Read from the primary for immediate read-after-write. Failover may lose acknowledged changes.

@ distributed/failover | Promotion and fencing | internal/server/failover.go
Protect against two writable primaries during a partition.
## Manual procedure
Stop writers, inspect lag and independently prevent the old primary from accepting writes across restarts. Only after verifying that fence, send REPLPREPARE FENCED to a loaded replica with AOF enabled and no existing relay.aof. This saves a checkpoint. Stop the replica, change role to primary, restart with that directory and verify REPLSTATUS before redirecting clients.

## Automatic option
Designate one replica. Configure positive replication.failover_after_ms and a trusted absolute replication.fence_command argument array. After sustained qualifying connectivity failures with loaded state, Relay appends the old endpoint to the command and allows up to 30 seconds. Zero exit must mean durable isolation. Failure leaves the node read-only.

On success the promoted node installs relay-promoted.aof. Keep the old primary fenced until rebuilt. Client rediscovery and failback are manual. This design depends on external infrastructure and cannot provide consensus.

@ distributed/cluster | Static clustering and slots | internal/server/sharding.go
Route standalone nodes using 16,384 fixed hash slots.
## Configure both nodes
Use the same ordered cluster_nodes list. Change node_id and listen_addr on the second node to b and 127.0.0.1:7001. Use distinct data directories. Up to 256 addresses are allowed. cluster_address overrides the advertised listener.

~~~json
{"node_id":"a","listen_addr":"127.0.0.1:7000","cluster_nodes":["127.0.0.1:7000","127.0.0.1:7001"]}
~~~

## Find an owner
~~~relay
CLUSTER SLOTS
CLUSTER KEYSLOT cart:{42}
CLUSTER KEYSLOT user:{42}
~~~

HashSlot uses CRC16 with initial 0xffff and polynomial 0x1021 modulo 16384. A nonempty brace tag selects shared bytes. Multiple opening braces return zero. Default owner index is floor(slot × nodes / 16384). Explicit cluster_slot_owners entries override it. Follow MOVED manually. CROSSSLOT rejects multi-key commands spanning slots even on one owner.

## Offline migration
Stop all nodes and back up both AOFs. Example for two isolated copies only.

~~~bash
go run ./cmd/relay-migrate -source ./demo/a/relay.aof -destination ./demo/b/relay.aof -slot 1234
~~~

On interruption retry with identical paths before changing ownership. Apply the same slot override everywhere before restart. Changing list order can remap unrelated keys. No online migration, automatic cluster failover, replica roles, Pub/Sub or transactions in this mode.
