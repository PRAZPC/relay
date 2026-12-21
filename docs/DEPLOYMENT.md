# Relay deployment

## TLS and authentication

Set `RELAY_PASSWORD` in the server process environment to require one shared password. Pass it to the CLI through the same environment variable or to the SDK through `relayclient.Options.Password`.

Configure a PEM certificate and key through `RELAY_TLS_CERT_FILE` and `RELAY_TLS_KEY_FILE` or through `tls.cert_file` and `tls.key_file` in the JSON configuration. A listener with these settings accepts TLS connections only. Use a certificate valid for the address clients dial.

For the CLI, set `RELAY_TLS=true` to use platform certificate roots. Set `RELAY_TLS_CA_FILE` to trust an additional PEM CA file. For the SDK, pass a `tls.Config` through `Options.TLSConfig`. The SDK provides `TLSWithCA` to load a CA file. Relay sends the password inside the transport, so enable TLS for connections that cross a network.

## Replication

Configure the writable node with `RELAY_ROLE=primary`. Set `RELAY_ROLE=replica` and `RELAY_PRIMARY_ADDR=primary.example:7000` on the read-only node. Both nodes need TLS certificates and the same `RELAY_PASSWORD`. A replica that needs a private CA for the primary can set `replication.primary_ca_file` in its JSON configuration.

The replica synchronizes on startup and polls at `replication.heartbeat_interval_ms`, which defaults to 1,000 milliseconds. With AOF enabled on the primary, the first sync loads a checkpoint and subsequent polls fetch only the committed records after the replica's cursor. The cursor advances after each complete mutation. If a connection drops, the next poll resumes at that cursor. Compaction or a primary restart causes a fresh checkpoint. A memory-only primary sends checkpoints.

Before the first successful sync, data commands return `LOADING`. During a primary outage, the replica serves its last applied state. Writes return `READONLY`. Replication is asynchronous and primary writes are acknowledged independently of replica progress.

Run `REPLSTATUS` on the replica to see its state, applied byte offset, primary byte offset, lag in bytes, and timestamp of the last successful poll. The primary offset and lag describe the most recent successful poll. A failed poll reports `stale` and marks the primary offset and lag unavailable. Offsets refer to one log generation and can change after compaction or restart. [Reply fields](protocol.md#replication-status)

Replica state is normally held in memory. Expired entries are hidden and may be retained in a replica until it installs a fresh checkpoint, since a delayed primary mutation can still refer to them. The primary holds a read lock during transfer. Incremental transfers serve bounded batches and can include one oversized mutation intact. Use standalone primary/replica deployments for this mode.

### Manual promotion

1. Stop client writes and check that the chosen replica has caught up to the primary's final offset. If the primary is unavailable, writes it acknowledged may be missing from the replica.
2. Fence the old primary by stopping it or isolating it so it cannot accept writes. Relay relies on the operator to enforce this fence.
3. On the replica, run `REPLPREPARE FENCED` over the usual authenticated TLS connection. The replica needs AOF enabled and a data directory without an existing `relay.aof`. Relay writes and syncs its current live dataset as a checkpoint.
4. Restart the replica with `RELAY_ROLE=primary`, AOF enabled, and the same data directory, TLS settings, and password. Verify its role with `REPLSTATUS` before directing clients and other replicas to it.

The preparation command leaves the running replica read-only. An existing AOF blocks preparation to protect its contents.

### Automatic failover

Enable automatic failover on one designated replica with AOF enabled and its own data directory. The directory should have no existing `relay.aof`. Add these fields to the replica's JSON configuration alongside its normal replication settings.

~~~json
{
  "replication": {
    "primary_addr": "primary.example:7000",
    "failover_after_ms": 10000,
    "fence_command": ["/usr/local/bin/relay-fence", "--deployment=example"]
  }
}
~~~

Relay waits for a complete initial checkpoint, then measures the outage from the first failed TCP connection. A poll that reaches the primary resets the timer, including polls that fail at TLS, authentication, or replication. DNS failures also reset the timer. Polling frequency and TCP connection timeouts can extend the time to fail over.

Provide a trusted fencing executable through an absolute path. Relay invokes it directly with the configured arguments followed by the old primary's `host:port`, and allows up to 30 seconds for it to exit. The command must return zero only after infrastructure has prevented the old primary from accepting writes and will keep it fenced across restarts and network recovery. The command must be idempotent. A timeout, failed exit, or inability to verify the fence leaves the replica read-only. Relay may retry after a fresh outage interval. `REPLPREPARE FENCED` is disabled on the designated replica while automatic failover is configured.

After fencing, Relay stops polling the old primary and installs `relay-promoted.aof` before accepting writes. Restarting with the same configuration and data directory resumes as a primary. Verify `role=primary` with `REPLSTATUS`, then direct clients and other replicas to the promoted node. Keep the old primary fenced until it has been rebuilt from the new primary. Endpoint changes and failback are operator-managed.

The new primary has the replica's last applied data. Asynchronous replication can lose writes acknowledged by the old primary before they reached the replica. If the designated replica also exits before it saves the promotion checkpoint, its in-memory copy is lost and recovery requires an operator. Keep backups and test the fence against your deployment before enabling failover.

## Static clustering

Give each node the same ordered `cluster_nodes` list and its own `listen_addr`, `data_dir`, and, if needed, `cluster_address`. The advertised address defaults to `listen_addr`. For example, these fields configure the first of two nodes:

~~~json
{
  "listen_addr": "127.0.0.1:7000",
  "data_dir": "./data/shard-1",
  "cluster_nodes": ["127.0.0.1:7000", "127.0.0.1:7001"]
}
~~~

Configure the second with listen port 7001 and its own data directory. Start both with `RELAY_CONFIG` pointing to their respective JSON files. Relay divides 16,384 slots into contiguous ranges. Query `CLUSTER SLOTS` to discover owners or follow `MOVED` errors. For multi-key commands, a shared nonempty hash tag such as `{account}:balance` and `{account}:name` puts keys in the same slot.

Use a fixed node list and order for existing datasets. Changing either can remap keys. This mode provides routing with independent per-node persistence. Online migration, dynamic membership, and cluster failover remain planned.

### Offline slot migration

1. Run `CLUSTER KEYSLOT key` to find the slot and `CLUSTER SLOTS` to confirm its current owner. Choose a destination from the existing `cluster_nodes` list and verify it has enough memory and disk space for the incoming keys.
2. Stop all cluster nodes and back up the source and destination AOFs. Use the current Relay version for the migration and for both nodes afterward. Make both existing AOFs available to the migration process. If you transfer the files to a maintenance host, restart the cluster only after installing the resulting AOFs back on both nodes.
3. Run the move from the repository root. The example moves slot `1234` from `shard-1` to `shard-2`.

   ~~~sh
   go run ./cmd/relay-migrate -source ./data/shard-1/relay.aof -destination ./data/shard-2/relay.aof -slot 1234
   ~~~

4. After success, add `"cluster_slot_owners": {"1234": "127.0.0.1:7001"}` to every node's JSON configuration, merging with any existing overrides. Restart the nodes and verify the new owner with `CLUSTER SLOTS` before resuming traffic.

The tool takes both AOF locks and syncs each destination entry before syncing its source deletion. It preserves binary values, collection types, and absolute expiration deadlines. It checks for conflicting live values or deadlines before starting. If interrupted or a write fails, keep the nodes stopped and rerun with the same slot and AOF files. On retry, an identical destination entry allows the pending source deletion to finish. Keys already removed from the source stay at the destination. A conflicting value requires operator review. If you abandon an incomplete move, restore both backups before restarting with the original routing.

The move applies to an entire hash slot. A key whose encoded entry exceeds the 64 MiB AOF record limit cannot be transferred by this tool. The destination's normal memory policy resumes when it restarts. Fragmented overrides can produce at most 341 ranges in `CLUSTER SLOTS`.
