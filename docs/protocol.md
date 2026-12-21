# Relay Protocol

## Overview

Relay uses a custom RESP-inspired binary-safe TCP protocol for client communication. The protocol is designed to be:

- **Binary-safe**: Values may contain null bytes, CRLF, or arbitrary bytes
- **Stream-friendly**: TCP does not preserve message boundaries
- **Incrementally parseable**: A frame may arrive in multiple reads
- **Pipeline-friendly**: Multiple requests may be sent without waiting for replies
- **Bounded**: Malformed clients cannot request unbounded allocation
- **Versionable**: Future protocol versions can be negotiated

## Request Format

Use an array of bulk strings:

```
*3\r\n
$3\r\n
SET\r\n
$3\r\n
key\r\n
$5\r\n
value\r\n
```

Conceptually, the request is:

```
["SET", "key", "value"]
```

Bulk strings are length-prefixed, so their payload can contain any byte sequence. Do not parse the protocol by splitting on spaces or newlines.

## Response Types

| Prefix | Meaning | Example |
|---|---|---|
| `+` | Simple string | `+OK\r\n` |
| `-` | Error | `-ERR unknown command\r\n` |
| `:` | Integer | `:42\r\n` |
| `$` | Bulk string | `$5\r\nhello\r\n` |
| `*` | Array | `*2\r\n$3\r\nfoo\r\n$3\r\nbar\r\n` |
| `$-1` | Null bulk string | `$-1\r\n` |
| `*-1` | Null array (only if needed) | `*-1\r\n` |

## Strings

| Command | Reply |
|---|---|
| `SET key value [NX\|XX] [EX seconds\|PX milliseconds]` | `OK` on success or a null bulk string if the condition fails. |
| `GET key` | The value or a null bulk string for a missing key. |
| `MSET key value [key value ...]` | `OK` after writing the entire batch. The last value wins for a repeated key. |
| `MGET key [key ...]` | An array in request order with null bulk strings for missing keys and non-string values. |
| `INCR key`, `DECR key` | The updated signed 64-bit integer. A missing key starts at zero. Invalid numbers and overflow return an error. |
| `APPEND key value` | The new byte length. A missing key starts as an empty string. |
| `STRLEN key` | The byte length, or zero for a missing key. |

`NX` requires an absent key and `XX` requires a live key. Use `EX` for seconds or `PX` for milliseconds. Expiration intervals for `SET` must be positive. `SET` and `MSET` replace existing values of any type and clear old deadlines unless `SET` supplies a new one. `INCR`, `DECR`, and `APPEND` preserve existing deadlines. `APPEND` rejects strings that would exceed the bulk-string limit.

`MSET` checks the memory budget for the final batch. Any required evictions are recorded together with all replacements, and the keys being written are exempt from that write's eviction selection.

## Compaction

`COMPACT` takes no arguments and returns `OK` when Relay has replaced the append-only log with a snapshot of the live dataset. It requires AOF persistence and pauses database operations while the replacement is written and synced.

## Collections

| Type | Commands |
|---|---|
| List | `LPUSH key value [value ...]`, `RPUSH key value [value ...]`, `LPOP key [count]`, `RPOP key [count]`, `LRANGE key start stop`, `LLEN key` |
| Set | `SADD key member [member ...]`, `SREM key member [member ...]`, `SISMEMBER key member`, `SMEMBERS key`, `SCARD key` |
| Hash | `HSET key field value [field value ...]`, `HGET key field`, `HMGET key field [field ...]`, `HGETALL key`, `HDEL key field [field ...]`, `HEXISTS key field`, `HLEN key` |
| Sorted set | `ZADD key score member [score member ...]`, `ZREM key member [member ...]`, `ZSCORE key member`, `ZRANK key member`, `ZRANGE key start stop [WITHSCORES]`, `ZCARD key` |

`TYPE key` returns `string`, `list`, `set`, `hash`, `zset`, `vector`, or `none`. A collection command on a key of a different type returns an error. Insertion creates missing collections. Removing their last element removes the key. Updating an existing collection preserves its expiration deadline. `SET` replaces any type with a string and clears its deadline.

Pushes return the new length. Adds and deletes return the number of newly added or removed items. Membership checks return `1` or `0`. Single pops and missing field, score, or rank lookups return a null bulk string when no result exists. Pops with a count return an array in removal order. Range indices are zero-based and inclusive, with negative indices measured from the end.

`SMEMBERS` sorts members by byte order. `HGETALL` returns alternating fields and values, sorted by field. `HMGET` follows request order and returns nulls for missing fields. Sorted sets order by finite score, then by member bytes. `ZSCORE` returns a bulk string, `ZRANK` returns the zero-based integer rank, and `WITHSCORES` returns alternating members and scores. Array replies that exceed protocol limits return an error. Use smaller ranges or pop counts for large lists and sorted sets.

## Vectors

| Command | Result |
|---|---|
| `VADD key member coordinate [coordinate ...]` | Adds or replaces a vector and returns `1` for a new member or `0` for a replacement. |
| `VGET key member` | Returns coordinates in order as bulk strings, or a null bulk reply if the member is absent. |
| `VREM key member [member ...]` | Returns the number of removed members. The key is deleted when its last member is removed. |
| `VSEARCH key count coordinate [coordinate ...]` | Returns up to `count` alternating members and cosine scores from highest to lowest, with ties ordered by member bytes. |

An index stores vectors of one dimension. Coordinates must be finite and each vector must have at least one nonzero coordinate. Search takes between 1 and 100 results, scans every member, and returns an empty array for a missing index. Writes use the same TTL, memory accounting, eviction, and recovery rules as other collections. `TYPE` returns `vector` for a vector index.

~~~sh
go run ./cmd/relay-cli 127.0.0.1:7000 VADD embeddings oak 1 0
go run ./cmd/relay-cli 127.0.0.1:7000 VADD embeddings pine 0.8 0.2
go run ./cmd/relay-cli 127.0.0.1:7000 VSEARCH embeddings 2 1 0
~~~

## Authentication and routing

`AUTH password` authenticates the current connection when the server has a password. Successful authentication returns `OK`. An unauthenticated request receives `NOAUTH`, and a bad password receives `WRONGPASS`.

In static cluster mode, `CLUSTER KEYSLOT key` returns the integer slot for a key. `CLUSTER SLOTS` returns repeating start slot, end slot, and advertised address entries, including any configured slot owner overrides. A node returns `MOVED slot host:port` when another node owns the key's slot. Multi-key commands require matching slots and return `CROSSSLOT` when keys differ. The CLI and SDK expose the response so callers can choose the destination. [Offline slot migration](DEPLOYMENT.md#offline-slot-migration)

## Replication status

`REPLSTATUS` returns alternating field names and values. Access follows the connection's usual authentication rules.

| Field | Meaning |
|---|---|
| `role` | `standalone`, `primary`, or `replica`. |
| `state` | `loading` before a replica's first checkpoint, `catching_up` when a completed poll leaves a backlog, `caught_up` when a completed poll reaches the reported primary offset, or `stale` when the latest poll failed after a replica loaded data. `ready` means the node is serving and has no applicable lag measurement. |
| `applied_offset_bytes` | The replica's last applied AOF offset. |
| `primary_offset_bytes` | The primary's current committed offset when queried directly, or the head sampled by the replica's latest successful poll. |
| `lag_bytes` | Sampled primary offset minus applied replica offset. |
| `last_success_unix_ms` | Unix time in milliseconds of the replica's last successful poll. |

Numeric fields are integers. A value of `-1` indicates no measurement. A replica can report `ready` with unavailable lag against older primaries or primaries without AOF persistence.

`REPLPREPARE FENCED` saves the replica's live dataset to a new AOF for manual promotion. It returns `OK` once the checkpoint is installed. Run it only after fencing the old primary. A replica configured for automatic failover rejects this command. [Manual promotion steps](DEPLOYMENT.md#manual-promotion)

## Pub/Sub

Pub/Sub is available over TCP on standalone and primary nodes outside static clustering. Subscriptions and messages are local to the node. AOF, replication, and failover do not carry them across nodes or restarts.

| Command | Behavior |
|---|---|
| `SUBSCRIBE channel [channel ...]` | Subscribe to exact, case-sensitive channel names. |
| `PSUBSCRIBE pattern [pattern ...]` | Subscribe to case-sensitive glob patterns with `*`, `?`, and character classes. Wildcards do not cross `/`. |
| `UNSUBSCRIBE [channel ...]` | Remove the named exact subscriptions, or all exact subscriptions if no names are given. |
| `PUNSUBSCRIBE [pattern ...]` | Remove the named pattern subscriptions, or all pattern subscriptions if no patterns are given. |
| `PUBLISH channel payload` | Queue a binary-safe payload. Returns the number of deliveries accepted into subscriber queues. Each matching subscription can receive a delivery. |

Each subscription command returns one acknowledgment array per name in the form `[command, name, count]`. The first field is the lowercase command, and the integer count includes both exact and pattern subscriptions on the connection. An argument-free unsubscribe with no matching subscriptions returns one acknowledgment with a null name.

Use a dedicated connection for subscriptions and read frames continuously. An exact subscription receives `["message", channel, payload]`. A pattern subscription receives `["pmessage", pattern, channel, payload]`. While subscribed, the connection accepts subscription commands, `PING`, and `QUIT`. After the last unsubscribe acknowledgment, it accepts ordinary commands again. Disconnecting removes all subscriptions on that connection. Publish from a separate connection, such as the Go client's `Do` method.

Each connection can hold up to 1,024 subscriptions. Channel and pattern names are limited to 1,024 bytes. An outgoing queue holds up to 128 deliveries and respects `protocol.max_client_output_bytes`. A full queue drops new deliveries to that subscriber so other clients can keep publishing. Delivery is best-effort with no redelivery.

## Transactions

Use one connection for the full transaction. Transactions are available on standalone and primary nodes outside static clustering.

| Command | Behavior |
|---|---|
| `WATCH key [key ...]` | Watch keys before `MULTI`, including keys that do not exist yet. Repeating `WATCH` for a key preserves its original watch. |
| `UNWATCH` | Clear all watches before `MULTI`. |
| `MULTI` | Start queuing data commands. Each accepted command returns `QUEUED`. |
| `EXEC` | Check the watched keys, then run queued commands in order as one isolated batch. Returns an array of replies, or a null array if a watched key changed or expired. |
| `DISCARD` | Drop all queued commands and clear watches. |

Reads inside a transaction see earlier writes from the same batch. Other clients cannot see partial changes. If a queued command is rejected, a command fails during execution, or the AOF commit fails, `EXEC` returns an `EXECABORT` error and rolls back all writes. A commit with AOF enabled is synced and replicated as one record. Upgrade the primary and replicas before sending transactions that write data.

`EXEC`, `DISCARD`, and disconnect clear the connection's watches and queue. Pub/Sub, compaction, and replication commands cannot be queued. Each connection can queue up to 256 commands and watch up to 1,024 keys. Queued commands and watched keys each have a 16 MiB budget including per-item overhead. The `EXEC` result must fit within one protocol frame.

## Key expiration

| Command | Result |
|---|---|
| `EXPIRE key seconds` | Sets or replaces a live key's deadline. Returns `1` on success and `0` for a missing key. |
| `PEXPIRE key milliseconds` | Same behavior as `EXPIRE`, with millisecond input. |
| `TTL key` | Returns remaining whole seconds, rounded down. Returns `-1` for a live key with no deadline or `-2` for a missing or expired key. |
| `PTTL key` | Same behavior as `TTL`, with millisecond output. |
| `PERSIST key` | Clears the deadline. Returns `1` if it cleared one and `0` if the key is missing, expired, or already persistent. |

Expiration intervals must be signed 64-bit integers. Zero or negative intervals delete an existing key immediately. If a positive interval would produce a deadline outside the supported range, the server returns an error without changing the key. Replacing a value with `SET` clears its old deadline.

Expired keys are unavailable as soon as their deadline passes. A background task also removes expired keys in bounded batches. With AOF enabled, Relay records absolute deadlines and deadline changes, so restarting the server does not extend a TTL.

## Limits

Default limits (configurable):

```text
max_frame_bytes       = 16 MiB
max_bulk_bytes        = 8 MiB
max_arguments         = 1,024
max_pipeline_inflight = 256
max_client_output     = 8 MiB
read_timeout          = 60 seconds
write_timeout         = 15 seconds
```

## Handshake

Begin with a simple `HELLO 1` command that returns the supported protocol version and server version:

```
*2\r\n
$5\r\n
HELLO\r\n
$1\r\n
1\r\n
```

Response:

```
*4\r\n
$4\r\n
HELO\r\n
$1\r\n
1\r\n
$6\r\n
Relay\r\n
$8\r\n
version\r\n
:1\r\n
```

## Protocol Versioning

- Protocol version 1: Initial release
- Server version: semantic version (e.g., "1.0.0")

## Error Response Format

Errors use the `-` prefix with an error type followed by a message:

```
-ERR unknown command\r\n
-ERR wrong number of arguments for 'SET'\r\n
-WAIT timeout\r\n
```

Standard error types:
- `ERR`: Generic error
- `WRONGTYPE`: Wrong type for key
- `NOAUTH`: Authentication required
- `LOADING`: Server is loading dataset
- `WAIT`: Replication wait timeout

## Pipeline Support

A client may send several commands back-to-back without waiting for replies.

The server must:
1. Parse each complete command
2. Assign an increasing request sequence number per connection
3. Enqueue commands without allowing unbounded in-flight requests
4. Collect results
5. Write responses in request sequence order
6. Stop reading or apply backpressure when the in-flight limit is reached

## Implementation Notes

### Parser

The parser is incremental and handles partial reads. When more data is required, it returns with an error that can be checked with `io.EOF` or `buffer.ErrBufferFull`.

### Encoder

The encoder buffers responses and flushes them on demand or when the buffer reaches a threshold.
