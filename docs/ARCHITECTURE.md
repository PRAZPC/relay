# Relay Architecture

## Overview

Relay is a distributed in-memory data store with persistence, replication, and messaging capabilities.

## Component Diagram

```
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
Clients                         |                         Other nodes
  |                             |                              |
  | Custom TCP protocol         |                              | Replication TCP
  v                             v                              v
+-------------------------------------------------------------------------+
|                              Relay Node                                 |
|                                                                         |
|  +------------------+/      +--------------------+            +--------+|
|  | TCP Accept Loop  |------>| Protocol Parser    |            | Admin API |
|  +----------------++/      | frame/limits       |            | /metrics  |
|                             +----------+---------+            +--------+|
|                                        |                               |
|                             +----------v---------+                   |
|                             | Command Dispatcher |                   |
|                             | auth/validation    |                   |
|                             +----------+---------+                   |
|                                        |                             |
|            +--------------------------+-------------------------+    |
|            |                          |                         |    |
|    +-------v-------+          +-------v-------+         +-------v---+
|    | Shard 0 Loop  |          | Shard N Loop  |   ...   | Shard M Loop|
|    | keyspace      |          | keyspace      |         | keyspace   |
|    +-------+-------+          +-------+-------+         +-------+---+
|            |                          |                         |    |
|    +-------v-------+          +-------v-------+         +-------v---+
|    | TTL/Eviction  |          | TTL/Eviction |         | TTL/Eviction
|    +-------+-------+          +-------+-------+         +-------+---+
|            |                          |                         |    |
|            +--------------------------+-------------------------+    |
|                                        |                             |
|            +------------------+------------------+      +-----------+|
|            |                                   |      |             ||
|     +------v------+                     +------v------+ |    +------v---+
|     | AOF / RDB   |                     | Replication | |    | Pub/Sub Hub |
|     | Persistence |                     | Stream      | |    +-------------+
|     +-------------+                     +-------------+ |
|                                                         | |
|     +------------------+/      +--------------------+   | |
|     | Cluster Manager  |      | Transaction Engine |   | |
|     +------------------+      +--------------------+   | |
|                                                         | |
+-------------------------------------------------------------------------+
```

## Key Design Principles

1. **One Owner per Key**: Each key belongs to exactly one shard.
2. **Serialized Mutations**: Each shard processes commands sequentially.
3. **Separation of Concerns**: Network I/O is separate from storage ownership.
4. **Persistent Order**: AOF and replication are ordered by sequence.
5. **Bounded Memory**: All queues and buffers have size limits.

## Data Flow

### Write Path

```
Client Request
    ↓
TCP Accept Loop
    ↓
Protocol Parser
    ↓
Command Dispatcher → Shard Event Loop
    ↓                       ↓
  Response              AOF Writer → Disk
                         ↓
                    Replication Stream → Replica(s)
```

### Read Path

```
Client Request
    ↓
TCP Accept Loop
    ↓
Protocol Parser
    ↓
Command Dispatcher → Shard Event Loop
    ↓
  Response
```

## Memory Model

- Each shard owns its keyspace
- Read operations are lock-free for the most part
- Write operations go through a bounded channel
- Memory is tracked per-data-type for eviction decisions

## Persistence Model

The single-node engine serializes `SET` and `DEL`. It appends and syncs one checksummed record per command, updates the database, and returns the reply. Startup holds an exclusive log lock and replays records in sequence before handling requests.

Snapshot recovery and AOF compaction are planned. See the [restart recovery instructions](../README.md#restart-recovery) for configuration and failure behavior.

## Replication Model

- **Asynchronous**: Primary streams after write
- **Offsets**: Monotonically increasing sequence numbers
- **Backlog**: Bounded buffer for partial resync
- **Manual Failover**: Safe promotion with fencing
- **Automatic Failover**: A designated replica can promote itself after a sustained TCP outage and confirmation from an external fencing command. The promoted AOF records the new primary's state across restarts.
