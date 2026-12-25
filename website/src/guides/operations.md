# Clients
@ clients/go | Go SDK | pkg/relayclient/client.go
Use a context-aware client for the Relay TCP protocol.
## Connections and timeouts
Start with the [runnable Go application](/relay/first-application/). Dial accepts a context and Options. NewClient opens plain TCP with a background context. Close after use. One client serializes Do calls through a gate. Use dedicated connections for transactions and separate clients for parallel I/O.

~~~go
ctx, cancel := context.WithTimeout(context.Background(), time.Second)
defer cancel()
reply, err := client.Do(ctx, "SET", "session", "demo", "NX", "EX", "60")
if err != nil {
    var commandErr relayclient.CommandError
    if errors.As(err, &commandErr) {
        log.Print(commandErr)
    }
    return err
}
if reply.Type == '$' && reply.Value == nil {
    log.Print("already exists")
}
~~~

## Handling responses
Do validates argument count and frame sizes, writes one array, flushes and reads one reply. Inspect Type, Value and Array. CommandError means the server replied with an error. Missing bulk values have nil Value. Get exposes a found flag. Del and Exists return int64 counts.

## Cancellation and authentication
Cancellation while waiting for the gate can return without writing. During exchange cancellation sets a deadline. Failed exchanges close the connection because response alignment is uncertain. Reconnect and reconcile state before retrying. Supply Options.Password and a verified TLSConfig for secured nodes. The SDK has no transparent MOVED routing or streaming subscription helper.

@ clients/protocol | Writing a custom client | internal/protocol/parser.go
Implement explicit byte framing and ordered response handling.
## Minimal Go probe
This teaching example handles a single fixed PING reply on a default local server. Save as probe.go and run go run probe.go.

~~~go
package main
import ("fmt"; "io"; "net"; "time")
func main() {
    c, err := net.DialTimeout("tcp", "127.0.0.1:7000", time.Second)
    if err != nil { panic(err) }
    defer c.Close()
    if err := c.SetDeadline(time.Now().Add(time.Second)); err != nil { panic(err) }
    if _, err := io.WriteString(c, "*1\r\n$4\r\nPING\r\n"); err != nil { panic(err) }
    var reply [7]byte
    if _, err := io.ReadFull(c, reply[:]); err != nil { panic(err) }
    fmt.Printf("%q\n", reply)
}
~~~

## Generalize the reader
Expect +PONG followed by CRLF. Variable replies require a bounded buffered parser. Parse lengths before allocating, distinguish null and empty, read exact bytes and validate terminators. Test partial reads, concatenated frames and errors. [Inspect wire bytes](/relay/architecture/protocol/). Only the Go SDK ships here.

@ operations/settings | Configuration reference | internal/config/config.go | none | Operations
Defaults and effective environment overrides for the Go server.
## Environment variables
|JSON path|Variable|Default|
|---|---|---|
|File selection|RELAY_CONFIG|configs/relay.json then relay.json|
|node_id|RELAY_NODE_ID|relay-1|
|role|RELAY_ROLE|standalone|
|listen_addr|RELAY_LISTEN_ADDR|127.0.0.1:7000|
|admin_addr|RELAY_ADMIN_ADDR|127.0.0.1:7100, reserved|
|data_dir|RELAY_DATA_DIR|data/{node_id}|
|max_memory_bytes|RELAY_MAX_MEMORY_BYTES|536870912|
|eviction_policy|RELAY_EVICTION_POLICY|noeviction|
|persistence.aof_enabled|RELAY_AOF_ENABLED|true|
|persistence.aof_fsync|RELAY_AOF_FSYNC|always, everysec also syncs each append|
|logging.level|RELAY_LOG_LEVEL|info|
|replication.primary_addr|RELAY_PRIMARY_ADDR|empty|
|Environment only|RELAY_PASSWORD|empty|
|tls.cert_file|RELAY_TLS_CERT_FILE|empty|
|tls.key_file|RELAY_TLS_KEY_FILE|empty|

## JSON-only settings
|Field|Default and effect|
|---|---|
|persistence.snapshot_interval_seconds|300, zero disables time trigger|
|persistence.aof_rewrite_threshold_bytes|67108864, zero disables growth trigger|
|protocol.max_client_output_bytes|8388608 for subscriber queues|
|protocol.max_frame_bytes / max_bulk_bytes / max_arguments / max_pipeline_inflight|16777216 / 8388608 / 1024 / 256. Parser uses constants and the handler is serial. These fields do not tune request handling.|
|replication.heartbeat_interval_ms|1000 between polls|
|replication.primary_ca_file|empty, system trust|
|replication.backlog_bytes|67108864 configured, cursor sync reads AOF|
|replication.failover_after_ms / fence_command|0 / empty, disabled|
|cluster_nodes / cluster_slot_owners / cluster_address|empty, static routing off|
|shards / logging.format|1 / json. Server opens one engine for ordinary standalone use and sets a JSON handler.|

CLI-only variables RELAY_TLS=true and RELAY_TLS_CA_FILE activate TLS. The CLI also uses RELAY_PASSWORD. [See secure setup](/relay/operations/security/).

@ operations/security | Authentication and TLS | internal/server/server.go
Separate transport encryption from connection authentication.
## Server
Start on loopback. Provide RELAY_PASSWORD through your environment without committing it. Set both paths to an existing PEM certificate and matching key. The certificate must cover the hostname clients use.

~~~bash
RELAY_TLS_CERT_FILE=server.pem RELAY_TLS_KEY_FILE=server.key go run ./cmd/relay-server
~~~

## Client
With the same password supplied in the second shell, trust the issuing CA. The CLI authenticates during Dial.

~~~bash
RELAY_TLS_CA_FILE=ca.pem go run ./cmd/relay-cli localhost:7000 PING
~~~

A password alone does not encrypt traffic. The listener sets a TLS 1.2 minimum. Primary and replica roles require credentials and TLS. There are no per-user permissions. Keep the listener on a trusted network, restrict access to data files and follow SECURITY.md for private reports.

@ operations/recovery | Backup and recovery | internal/persistence/rewrite.go
Treat the active AOF as a single-writer file.
## Cold backup
Quiesce writers, stop the node and wait for shutdown. Record its role, revision and settings. Copy the complete data directory to independent storage with restricted access. Preserve promoted files. Keep an earlier known-good backup through upgrades.

## Restore drill
Use a copy in a fresh directory with no other process using it. For an ordinary standalone relay.aof, set RELAY_DATA_DIR to the copy, enable AOF and choose an unused loopback port. Check representative strings, collections and expected expiration. Confirm a new write survives a second restart on the copy.

## Failures
A lock failure can mean a second writer. A checksum failure on a complete record stops startup. Preserve evidence before attempting recovery and restore from a verified backup. COMPACT rewrites history in place and does not provide an independent backup. [See replay](/relay/architecture/persistence/).

@ operations/performance | Monitoring and benchmarking | cmd/relay-bench/main.go
Build a reproducible baseline before choosing limits.
## Observe a node
Capture JSON stderr from relay-server. Check PING latency from the client, REPLSTATUS lag and age, process RSS, disk free space and AOF growth. Admin and metrics scaffolding is disconnected. There is no default HTTP dashboard or live metrics endpoint.

## Design a measurement
relay-bench only prints usage. No throughput figure is established. Use a separate client harness with persistent connections and a clean temporary dataset. Record commit, hardware, filesystem, Go version, value sizes, hit ratio, concurrency, warmup and sample duration. Report successful operations per second, p50/p95/p99 latency and error counts separately.

Repeat with AOF on and off, keeping the durability difference explicit. Vary one dimension at a time. Measure tail latency during COMPACT, pressure scans and full replica sync. Avoid counting go run compilation as request latency.

## Readiness
This is a prototype. Test restore, fencing, clock behavior, network partitions and resource exhaustion before considering deployment. Budget for map copies and runtime overhead above logical bytes. Large sorted ranges and vector scans prolong lock holds.

@ development | Contributing | docs/CONTRIBUTING.md | none | Development
Use a focused change and demonstrate it over the public interface.
## Build and test
~~~bash
go build ./...
go test ./...
go vet ./...
go test -race ./...
go test -count=1 ./internal/server ./internal/engine
go test -run TestPipelinedFrames ./internal/protocol
~~~

Race testing requires cgo and a matching C compiler. Server tests include binary commands, process-kill recovery and shutdown. Use temporary directories and loopback listeners. The Makefile names a fuzz target that is absent. Add a Fuzz function before using that recipe.

## Submit a pull request
Follow docs/CONTRIBUTING.md, the conduct policy and PR template. Format touched files with gofmt. Explain behavior, compatibility, limits and test evidence. Update protocol examples and metadata. Exclude secrets, data and binaries. Use private disclosure for security issues.

## Changelog
The root [changelog](https://github.com/PRAZPC/relay/blob/HEAD/CHANGELOG.md) records release history. This site follows the checkout, so use the source links to identify behavior. See [how to extend Relay](/relay/development/extend/).

@ development/extend | Adding a command or type | internal/engine/collections.go
Follow existing dispatch, durability and recovery boundaries.
## Add a command
Define arity, reply shape, absent keys, wrong types and size limits first. Trace Engine.Execute or collectionCommands and runCollection. Update ValidateQueuedCommand, replicaRead and commandKeys. Review whether the command is allowed during subscriptions. A registry entry alone cannot expose a command.

## Add a type
Extend ValueType and its string name, private copying, empty checks, entryBytes, snapshots and restoration. Plan TTL and victim handling before mutating. Specify a replayable format and version compatibility. Test compaction, failover, migration and rollback as well as the happy path.

## Test the boundary
Exercise fragmented frames, pipelined errors, repeated keys and invalid input. For writes add a failed-sync test and restart test. Benchmark target sizes and update the website command metadata and native fixtures.
