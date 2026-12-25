# Core concepts
@ concepts/storage | Keys and in-memory storage | internal/storage/storage.go
A key names one typed value and its metadata.
## Key design
Use prefixes to indicate purpose, such as user:42 and session:42. Prefixes have no enforcement. Go string keys compare byte for byte, so User and user are separate. The protocol carries binary-safe lengths.

~~~relay
SET user:42 Ada
TYPE user:42
EXISTS User:42 user:42
~~~

Expect string and a count of one. TYPE returns none after removal. Use DEL to release an entry. SET can replace a whole collection.

## Entry lifecycle
The map points to entries containing the tagged payload, version, deadline and access state. A replacement saves undo state if batching, invalidates watches, subtracts the previous charge, increments the version and records use. A read may discover an expired entry. [Explore the budget](/relay/architecture/memory-management/).

@ concepts/concurrency | Concurrency and pipelining | internal/server/server.go
Connections can progress independently while each connection preserves reply order.
## Goroutines and locks
The accept loop registers a client before starting its handler goroutine. Each handler reads, checks, dispatches and writes one request at a time. The engine RWMutex admits concurrent reads and excludes writers. Storage has separate synchronization because a GET can update access history or reclaim an expired key.

## Pipeline versus batch
Write two complete frames before reading responses. The parser consumes one frame at a time from the stream. Read two replies in order even if the first is an error. This saves round trips but another connection may run between commands.

~~~relay
SET counter 0
INCR counter
~~~

The SDK serializes exchanges, so this text illustrates ordering only. Use [transactions](/relay/concepts/transactions/) for isolation. Long fsyncs, copies and sorts can delay other clients.

@ concepts/expiration | Time to live | internal/engine/expiration.go
A deadline applies to the whole key, including every member of a collection.
## Choose units
~~~relay
SET token demo PX 5000
PTTL token
PERSIST token
TTL token
~~~

Run promptly. PTTL reports remaining milliseconds. PERSIST returns 1 if it cleared the deadline and TTL then returns −1. A miss returns −2. EXPIRE with zero deletes, while SET EX 0 fails.

## Logical and physical expiration
The storage deadline heap orders cleanup. A live check hides overdue entries even before physical removal. On writable nodes the maintenance loop expires up to 128 keys every 100 ms. The log stores absolute Unix nanosecond deadlines, so downtime counts. Clock changes can affect apparent lifetime.

@ concepts/transactions | Transactions and watches | internal/engine/transaction.go
Commit a bounded command queue as one operation on a standalone node or primary outside static clustering.
## Optimistic update
~~~relay
WATCH balance
GET balance
MULTI
SET balance 20
GET balance
EXEC
~~~

Use one connection. For a conflict, issue SET balance 30 from another connection between WATCH and EXEC. A changed watch returns a null array. Re-read and recompute before retrying. UNWATCH clears watches before MULTI and DISCARD abandons a queue.

## Failure boundaries
Validation at queue time checks command and arity. A rejected data command poisons the queue. At EXEC the engine checks watches, begins a storage batch and evaluates in order. A runtime error, oversized response or failed log commit rolls changes back via FinishBatch. Success syncs one combined record if AOF is on. Limits include 256 commands, a 16 MiB queue byte budget and 1024 watched keys. Reserve the client during the whole sequence.

@ concepts/pubsub | Pub/Sub | internal/pubsub/pubsub.go
Send transient notifications between connections on one writable, non-cluster node.
## Two connections
On a dedicated streaming client send SUBSCRIBE news. Consume the acknowledgement before a publisher sends the message.

~~~relay
PUBLISH news updated
~~~

One matching subscriber with room yields 1. Its push is an array containing message, news and updated. A pattern subscription adds the pattern after pmessage. Matching both ways can yield two deliveries.

## Backpressure
The hub bounds queues by 128 frames and a byte budget. Full queues skip deliveries. A successful enqueue does not confirm consumption. Disconnect releases subscriptions. While subscribed, use only subscription controls, PING and QUIT. The CLI and SDK exchange one reply per call and lack a continuous push reader.

@ types/strings | Strings | internal/storage/string.go | none | Data types
Use a Go string for opaque bytes, counters and small cached documents.
## Choose an operation
~~~relay
SET visits 41 EX 60
INCR visits
APPEND visits 0
GET visits
~~~

The last value is 420. Integer changes parse signed 64-bit values. Both changes retain the deadline. APPEND can copy the full value. STRLEN uses byte length. MSET replaces all targets and removes deadlines.
## Commands
<operations-list>String</operations-list>

@ types/lists | Lists | internal/storage/list.go
A string slice preserves order and duplicates.
## Queue pattern
~~~relay
RPUSH queue first second
LPOP queue
LRANGE queue 0 -1
~~~

Expect 2, first and a one-element array containing second. A pop removes work before processing, so a worker crash can lose it. A slice makes indexed ranges convenient but staged mutations copy elements. Large queues increase pause time.
## Commands
<operations-list>List</operations-list>

@ types/sets | Sets | internal/storage/set.go
A map from string to empty struct represents exact membership.
## Count distinct values
~~~relay
SADD visitors u1 u1 u2
SCARD visitors
SISMEMBER visitors u2
~~~

Expect 2, 2 and 1. Membership uses an average constant-time lookup. SMEMBERS sorts all names for deterministic output. Writes copy the set before commit. Storage helpers for union and intersection have no TCP dispatch.
## Commands
<operations-list>Set</operations-list>

@ types/hashes | Hashes | internal/storage/hash.go
Group string fields under a single key and deadline.
## Project fields
~~~relay
HSET profile name Ada role editor
HMGET profile role email
~~~

Expect editor and a null field. A Go string map avoids parsing a whole JSON document for reads. HGETALL sorts fields and emits two elements per pair. Updating a field still stages a copy of the map. Separate fields into keys for independent TTLs.
## Commands
<operations-list>Hash</operations-list>

@ types/sorted-sets | Sorted sets | internal/storage/zset.go
A member-to-float64 map supports scores and ascending ranks.
## Resolve ties
~~~relay
ZADD board 8 Bea 8 Ada 12 Lin
ZRANGE board 0 -1 WITHSCORES
ZRANK board Bea
~~~

Ada precedes Bea by name, so Bea ranks 1. Lookup by name is cheap. ZRANK scans the map and ZRANGE sorts all entries even for a short range. Scores must be finite. Use care with decimal rounding.
## Commands
<operations-list>Sorted set</operations-list>

@ vectors | Vector search | internal/storage/vector.go | vector
Rank fixed-length embeddings by exact cosine similarity.
## Move the vectors
Synthetic educational coordinates illustrate direction. Select a point and edit its coordinates, or drag it on the plot. Real semantic retrieval needs a trained embedding model and consistent model versions.

<div id="lab"></div>

## Run the same query
~~~relay
VADD embeddings doctor 1 0
VADD embeddings hospital 0.9 0.1
VADD embeddings nurse 0.8 0.2
VADD embeddings football 0 1
VSEARCH embeddings 3 1 0
~~~

Expect doctor (1), hospital (about 0.994) and nurse (about 0.970). The response alternates names and decimal scores. The first member fixes the dimension. Empty indexes disappear after the final removal.

## From coordinates to rank
An embedding is a numeric representation of an input. Cosine divides the dot product by both lengths. Unit normalization removes magnitude. Zero vectors have no direction. Relay scales by the largest absolute coordinate before computing norms, clamps scores to [−1, 1] and breaks ties by member bytes.

## Search cost
VectorIndex maps names to float64 slices. For n members of d dimensions, exhaustive scoring costs O(nd). Binary search finds each insertion point in a sorted top-k slice, but shifting entries can add O(nk) work. k ranges from 1 to 100. Approximate indexes such as HNSW could reduce visits at a recall and memory cost. This is future work.
## Commands
<operations-list>Vector</operations-list>
