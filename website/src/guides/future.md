# Roadmap
@ roadmap | Roadmap | docs/ROADMAP.md
Separate working paths from open engineering questions.
## Available in this checkout
The TCP server and Go client support typed data, deadlines, append-only recovery, compaction and exact vector ranking. Standalone nodes and primaries outside static clusters support transactions and Pub/Sub. Replica polling and offline slot migration have dedicated tests.

## Open work
Measure pauses and memory at scale. Exercise failure recovery across nodes. Add streaming subscriptions, routing helpers and reproducible benchmarks. Online resharding, coordinated membership and automated client rediscovery remain future work.

## Relay Dashboard · proposed
The dashboard directory contains setup files. A working administration UI would first need authenticated telemetry wired to the active server. Useful views include replication staleness, error rates, disk growth and compaction duration.

## AI infrastructure · proposed
[Relay Gateway](/relay/roadmap/llm-gateway/) would combine response storage with embedding retrieval. Evaluate exact search on realistic dimensions before considering approximate indexes. Track recall, stale answers and tenant isolation alongside latency.

@ roadmap/llm-gateway | Relay Gateway | docs/ROADMAP.md | gateway
An LLM serving gateway with semantic caching powered by Relay.
## Proposed architecture
**Proposal only.** No gateway service, provider integration or measured savings ship here. Repeated prompts consume tokens and provider capacity. Similar password-reset questions may share an approved public answer, while a similar account-specific request needs fresh authorization.

<div id="lab"></div>

## Relay feature mapping
|Primitive|Proposed use|
|---|---|
|SET / GET and TTL|Store and expire generated responses|
|VADD / VSEARCH / VREM|Index prompt embeddings, retrieve candidates and clean stale members|
|INCR and hashes|Count requests and store model metadata|
|Transactions|Group local updates where supported|
|LRU / LFU|Bound logical cache usage|
|Pub/Sub|Best-effort invalidation hints|
|AOF and Go SDK|Recover permitted cache entries and connect from the gateway|

Expiring an answer key leaves its vector member behind. Re-read the response and validate freshness on every hit. Remove dangling members asynchronously and reconcile missed events.

## How requests move
The HTTP layer checks credentials, resolves the tenant and enforces request limits. The eligibility gate rejects unsafe reuse. Exact lookup compares the full scoped request. On an eligible miss, the embedding model converts the prompt into coordinates. Relay finds candidates and the validator checks their response keys against the current context.

The router chooses an allowed hosted or local model for misses. Only validated, complete responses enter storage. Record metrics on every path, including rejected cache hits and provider errors.

## Proposed HTTP interface
An OpenAI-compatible shape for a non-streaming request might look like this. Model names and headers are illustrative.

~~~http
POST /v1/chat/completions HTTP/1.1
Host: gateway.example
Content-Type: application/json
Authorization: Bearer DEMO

{"model":"example-v1","messages":[{"role":"user","content":"How do I reset my password?"}],"stream":false}
~~~

Proposed response on a validated semantic match:

~~~http
HTTP/1.1 200 OK
Content-Type: application/json
X-Relay-Cache: semantic-hit
X-Relay-Model: example-v1

{"id":"demo","object":"chat.completion","model":"example-v1","created":1800000000,"choices":[{"index":0,"message":{"role":"assistant","content":"Use Forgot password on the sign-in page."},"finish_reason":"stop"}]}
~~~

## Isolation and failure handling
Resolve the caller’s tenant and permissions before rate limiting. Partition exact keys and vector indexes by tenant, permissions, model revision, system prompt, embedding version and context. Include generation settings and conversation history in exact keys. Exclude sensitive prompts, personalized answers, tool calls and streams until separate policies exist. Never cache partial output.

Deduplicate only equivalent in-flight requests inside one scope. Require matching entities, quantities, intent, freshness and policy even after a high score. Version knowledge sources and invalidate on updates. On cache failure bypass to an authorized provider if quota allows. Use only policy-approved fallback models and return an error if none can serve. Avoid raw prompts in logs. Track tokens, estimated spend, cache outcomes, latency and rejected matches.

## Proposed phases
1. Forward HTTP requests to a model.
2. Store exact responses in Relay.
3. Integrate embeddings and retrieval using synthetic fixtures first.
4. Validate context, access and eligibility before allowing reuse.
5. Add quotas, metrics and in-flight deduplication.
6. Route between permitted providers and handle failures.
7. Measure retrieval quality, false reuse, cost and latency.
8. Evaluate approximate indexes and scaling strategies.

@ playground | Playground | internal/engine/engine.go | play | Interactive
Run the Go engine locally in WebAssembly. No external server or credentials are needed.
<div id="lab"></div>

## Browser support
A fresh tab has an empty 1 MiB logical dataset. Reloading resets it. The terminal splits on whitespace, checks expiration on access and uses one connection state. Data commands, PING and transactions run locally. Try Tab to complete a prefix and ↑ or ↓ for history. Enter submits.

Native-only operations require a real connection or disk. Refer to the [CLI](/relay/cli/), [Pub/Sub guide](/relay/concepts/pubsub/) and [replication guide](/relay/distributed/replication/). Local timings do not represent network or storage performance.
