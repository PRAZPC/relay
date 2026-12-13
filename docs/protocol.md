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
