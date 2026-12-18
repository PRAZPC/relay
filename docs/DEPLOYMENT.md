# Relay deployment

## TLS and authentication

Set `RELAY_PASSWORD` in the server process environment to require one shared password. Pass it to the CLI through the same environment variable or to the SDK through `relayclient.Options.Password`.

Configure a PEM certificate and key through `RELAY_TLS_CERT_FILE` and `RELAY_TLS_KEY_FILE` or through `tls.cert_file` and `tls.key_file` in the JSON configuration. A listener with these settings accepts TLS connections only. Use a certificate valid for the address clients dial.

For the CLI, set `RELAY_TLS=true` to use platform certificate roots. Set `RELAY_TLS_CA_FILE` to trust an additional PEM CA file. For the SDK, pass a `tls.Config` through `Options.TLSConfig`. The SDK provides `TLSWithCA` to load a CA file. Relay sends the password inside the transport, so enable TLS for connections that cross a network.

## Replication

Configure the writable node with `RELAY_ROLE=primary`. Set `RELAY_ROLE=replica` and `RELAY_PRIMARY_ADDR=primary.example:7000` on the read-only node. Both nodes need TLS certificates and the same `RELAY_PASSWORD`. A replica that needs a private CA for the primary can set `replication.primary_ca_file` in its JSON configuration.

The replica synchronizes on startup and polls at `replication.heartbeat_interval_ms`, which defaults to 1,000 milliseconds. With AOF enabled on the primary, the first sync loads a checkpoint and subsequent polls fetch only the committed records after the replica's cursor. The cursor advances after each complete mutation. If a connection drops, the next poll resumes at that cursor. Compaction or a primary restart causes a fresh checkpoint. A memory-only primary sends checkpoints.

Before the first successful sync, data commands return `LOADING`. During a primary outage, the replica serves its last applied state. Writes return `READONLY`. Replication is asynchronous and primary writes are acknowledged independently of replica progress.

Replica state is held in memory. Expired entries are hidden and may be retained in a replica until it installs a fresh checkpoint, since a delayed primary mutation can still refer to them. The primary holds a read lock during transfer. Incremental transfers serve bounded batches and can include one oversized mutation intact. Use standalone primary/replica deployments for this mode. Promotion and automatic failover remain planned.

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

Use a fixed node list and order for existing datasets. Changing either can remap keys. This mode provides routing with independent per-node persistence. Online migration, dynamic membership, and automatic failover remain planned.
