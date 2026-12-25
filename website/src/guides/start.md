# Getting started
@ introduction | Introduction | cmd/relay-server/main.go
A Redis-inspired in-memory key-value database built in Go.
## Quick start
Run these commands from a clean checkout with Go 1.22 or later. Keep the server running in its own terminal.

<terminal-demo></terminal-demo>

## Explore Relay
<paths-grid></paths-grid>

## Features
Relay keeps live values in memory. The default append-only file records changes before the server acknowledges writes. Use strings for counters, lists for queues, sets for membership, hashes for fields, sorted sets for rankings and vectors for cosine search.

Independent client connections share an engine. Transactions group changes, expiration removes stale keys and eviction makes room under a logical byte limit. Read-only replicas can follow a primary asynchronously.

## Architecture
<architecture-map></architecture-map>

Follow [a single SET request](/relay/architecture/request-lifecycle/) from the CLI to disk. Relay speaks its own RESP-inspired protocol. Use Relay clients, as Redis client compatibility is outside this project.

@ overview | What is Relay? | internal/engine/engine.go
A small database you can trace from a TCP frame to a Go map and a durable record.
## When to use it
Try a local feature counter with INCR, a temporary session with SET EX or a nearest-neighbor lookup with VSEARCH. The server owns the data so separate programs can share a key without sharing process memory.

~~~relay
INCR views
INCR views
GET views
~~~

On a fresh dataset the replies are 1, 2 and the bulk string 2. Two clients doing separate GET and SET calls could lose an update. INCR holds the write lock across both steps.

## Why Relay?
The small command surface makes engineering trade-offs visible. A synchronous log simplifies recovery but adds storage latency. Exact vector search needs no index training but visits every member. A single engine lock simplifies atomic batches but makes large operations visible in other clients’ latency.

## Boundaries
Use a disposable environment for development and demos. Shared credentials, operator-managed failover, static routing and limited monitoring need review before any production use. [See the roadmap](/relay/roadmap/).

@ installation | Installation | go.mod
Build all four Go programs directly from source.
## Prerequisites
Install Git and Go 1.22 or newer. Check the selected toolchain inside the checkout. The module uses the standard library, so an empty download step is normal.

~~~bash
git clone https://github.com/PRAZPC/relay.git
cd relay
go version
go mod download
go build ./...
~~~

## Keep local binaries
Run these commands in Bash if you want reusable executables. The Makefile also offers make build. On Windows add .exe to output names.

~~~bash
mkdir -p bin
go build -o bin/relay-server ./cmd/relay-server
go build -o bin/relay-cli ./cmd/relay-cli
~~~

Continue to [Quick start](/relay/quick-start/) for a round trip. The documentation frontend runs separately and the database needs no Node runtime.

@ quick-start | Quick start | cmd/relay-cli/main.go
Write a value, read it back and give a session a deadline.
## Start two terminals
Use a fresh checkout without existing data or exported overrides. The default server creates data/relay-1/relay.aof. For a disposable run, use the [isolated server recipe](/relay/server/) instead of the first command.

<terminal-demo></terminal-demo>

## Check the result
GET name returns Prazwal. PING returns PONG. Run the next two commands within a minute of writing session and again after a minute.

~~~relay
TTL session
GET session
~~~

The countdown rounds down. After expiration expect −2 and (nil). Exit the CLI with lowercase quit. Stop the server with Ctrl+C. Restart with the same data directory and GET name again to check recovery.

@ server | Running the server | internal/server/server.go
Keep experiments separate from other persistent datasets.
## Isolated run
In Bash from the repository root, use a fresh temporary directory and a free loopback port. Start with no other Relay environment overrides.

~~~bash
demo=$(mktemp -d) || exit 1
printf '{}' > "$demo/demo.json"
RELAY_CONFIG="$demo/demo.json" RELAY_DATA_DIR="$demo" RELAY_LISTEN_ADDR=127.0.0.1:17000 go run ./cmd/relay-server
~~~

In a second shell run the following probe. Expect PONG. Reuse the first shell’s demo variable for restart testing.

~~~bash
go run ./cmd/relay-cli 127.0.0.1:17000 PING
~~~

## Shutdown
SIGINT or SIGTERM stops the listener and closes tracked clients. Wait for exit before reopening the same file. To skip recovery entirely set RELAY_AOF_ENABLED=false for that process. Changes then disappear on exit.

@ cli | Interactive CLI | cmd/relay-cli/main.go
Choose one-shot mode for shell quoting and interactive mode for session state.
## One connection
~~~bash
go run ./cmd/relay-cli -i 127.0.0.1:7000
~~~

The CLI accepts --interactive in the same position. It scans each line, splits on whitespace with strings.Fields and uppercases only the command. Quotes in this mode are ordinary characters. Lowercase quit, bye and exit stop locally.

~~~relay
MULTI
SET a 1
INCR a
EXEC
~~~

Expect OK, QUEUED, QUEUED and an array containing OK and 2. Separate one-shot calls cannot share a queue.

## Spaces in values
~~~bash
go run ./cmd/relay-cli 127.0.0.1:7000 SET greeting "Hello Relay"
go run ./cmd/relay-cli 127.0.0.1:7000 GET greeting
~~~

The shell passes one argument for the quoted text. Missing values print (nil). The Go client is more suitable for binary data and typed arrays.

@ configuration | Configuration | internal/config/config.go
Select a JSON file, then override individual settings through the process environment.
## Load order
Relay starts with defaults, reads the first applicable file (RELAY_CONFIG, configs/relay.json, relay.json), then applies nonempty environment overrides. It does not load .env automatically. The sample in configs/relay.example.json is opt-in.

~~~bash
RELAY_CONFIG=configs/relay.example.json RELAY_AOF_ENABLED=false go run ./cmd/relay-server
~~~

## Local JSON example
Use this as a new file and set RELAY_CONFIG to its path. Choose an unused directory.

~~~json
{"node_id":"demo","listen_addr":"127.0.0.1:17000","data_dir":"./demo-data","max_memory_bytes":1048576,"eviction_policy":"allkeys-lru"}
~~~

The byte budget must be positive. Authentication comes from RELAY_PASSWORD only. Review the [full reference](/relay/operations/settings/) before changing roles.

@ docker | Running with Docker | docker-compose.yml
Run a disposable development container from a checkout.
## Local recipe
The root Compose definition expects a Dockerfile that is absent. This Bash example uses a Go development image with a read-only checkout and container-local temporary data. It publishes only to host loopback.

~~~bash
docker run --rm -it -p 127.0.0.1:17000:7000 \
  -v "$PWD:/src:ro" -w /src \
  -e RELAY_LISTEN_ADDR=0.0.0.0:7000 -e RELAY_DATA_DIR=/tmp/demo \
  golang:1.22 go run ./cmd/relay-server
~~~

## Probe and stop
~~~bash
go run ./cmd/relay-cli 127.0.0.1:17000 PING
~~~

Ctrl+C stops the demo. The container filesystem is temporary. For recovery experiments mount a dedicated empty volume at /tmp/demo and reuse it. No admin HTTP service starts on 7100.

@ first-application | First application | pkg/relayclient/client.go
Read and write a binary-safe string with Go.
## Run from source
Start a default local server. Save the program as demo/main.go in a new directory under the Relay checkout, then run go run ./demo. This uses the checked-out module directly.

~~~go
package main

import (
    "context"
    "fmt"
    "log"
    "time"
    "github.com/PRAZPC/relay/pkg/relayclient"
)

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel()
    c, err := relayclient.Dial(ctx, "127.0.0.1:7000", relayclient.Options{})
    if err != nil { log.Fatal(err) }
    defer c.Close()
    if err := c.Set(ctx, "demo:greeting", []byte("Hello Relay")); err != nil { log.Fatal(err) }
    value, found, err := c.Get(ctx, "demo:greeting")
    if err != nil { log.Fatal(err) }
    fmt.Println(found, string(value))
}
~~~

## Interpret the result
Expect true Hello Relay. Always check err before found. A missing key has found=false while an empty stored string still exists. Use [Do](/relay/clients/go/) to add options.

@ troubleshooting | Troubleshooting | cmd/relay-cli/main.go
Diagnose the connection, then check command shape and server state.
## Missing command
With a reachable server this incorrect invocation produces **(error) a Relay command is required**.

~~~bash
go run ./cmd/relay-cli 127.0.0.1:7000
~~~

The first argument selected one-shot mode. Put the interactive flag before the address. After the address it is interpreted as a command.

~~~bash
go run ./cmd/relay-cli -i 127.0.0.1:7000
~~~

## Wrong number of arguments
GET name Prazwal supplies two arguments. GET accepts exactly one key. SET accepts the key and value. Use one-shot shell quoting for spaces.

~~~relay
SET name Prazwal
GET name
~~~

## Diagnostic checklist
|Symptom|Action|
|---|---|
|go missing or unsupported|Check PATH and go version. Select Go 1.22 or later. No module dependencies to download is normal.|
|Address already in use|Choose a free RELAY_LISTEN_ADDR and adjust the client. Give each process its own data directory.|
|Connection refused|Check stderr for bind, TLS and replay failures. Verify host and port.|
|Connection closed after idle|Reconnect after the ordinary 60-second read deadline. Recreate connection state.|
|Unknown command|Check the [inventory](/relay/commands/). KEYS and DBSIZE have no TCP handler.|
|Wrong type or dimensions|Use TYPE, then the matching command. Count VGET coordinates before VADD or VSEARCH.|
|Missing key|TTL −2 means absent, expired or removed. Check eviction policy and node ownership.|
|Memory limit exceeded|Reduce the write or free space in a disposable dataset. Review the logical budget.|
|AOF lock|Find the process using this path. Stop it normally or choose a separate directory.|
|Corrupt record|Preserve the file and investigate storage. Restore a verified backup in isolation.|
|Persistence write failed|Inspect free space, permissions and stderr. Resolve the fault before restarting and reconcile uncertain writes.|
|READONLY or LOADING|Use the primary for writes. Check REPLSTATUS and wait for a full checkpoint.|
|NOAUTH or WRONGPASS|Match RELAY_PASSWORD on both processes. Reconnect after correcting it.|
|TLS handshake|Check the cert/key pair, trust chain and hostname. Use RELAY_TLS_CA_FILE on the CLI.|
