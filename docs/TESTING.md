# Testing Strategy

## Test Pyramid

| Test Type | What it proves | Examples |
|-----------|---------------|----------|
| Unit | Local function behavior | parser lengths, hash slots, list operations |
| Property/model | Invariants over many operations | sorted-set order, set uniqueness, TTL behavior |
| Fuzz | Robustness against arbitrary input | protocol parser, snapshot decoder |
| Integration | Components work together | TCP command, AOF restart, replica sync |
| End-to-end | User workflow works | dashboard key browser, benchmark run |
| Chaos/failure | Behavior under faults | process kill, delay, disk error, migration interruption |
| Performance | Measured capacity and regressions | pipelining, mixed workload, pub/sub fan-out |

## Essential Correctness Properties

- A key has exactly one type at a time.
- A missing or expired key behaves consistently across all commands.
- A shard processes its mutations in a well-defined order.
- AOF sequence numbers never move backward.
- Replay of the same committed AOF stream produces the same logical state.
- A valid snapshot plus its AOF tail equals full AOF replay.
- A replica never applies an offset twice or out of order.
- A watched-key version change aborts the transaction.
- A slow subscriber cannot block unrelated publishers indefinitely.
- A key's slot calculation is identical in server and client implementations.
- A stale primary epoch cannot commit writes after promotion fencing.
- Every externally influenced queue and frame allocation is bounded.

## Test Commands

```bash
# Run all tests
go test ./...

# Run with race detector
go test -race ./...

# Run fuzz tests
go test -fuzz=FuzzParseFrame -fuzztime=120s ./internal/protocol

# Run specific tests
go test -v ./internal/storage/...
go test -v ./internal/replication/...
```

## Fuzzing

Fuzz tests are critical for protocol robustness:

- `FuzzParseFrame`: Tests frame parser with arbitrary input
- `FuzzAOFDecode`: Tests snapshot/AOF deserialization
- `FuzzHashSlot`: Tests slot computation edge cases

Run with:
```bash
go test -fuzz=FuzzParseFrame -fuzztime=60s ./internal/protocol
```

## Chaos Testing

Use Docker to simulate failure scenarios:

- Kill nodes during writes and replication
- Inject network delay and packet loss
- Test disk-full conditions
- Verify slow consumer handling
- Test slot migration interruption

## Performance Testing

```bash
# Run benchmarks
go test -bench=. ./internal/storage/...

# Profile CPU
go test -cpuprofile=cpu.prof -bench=. ./internal/storage

# Profile memory
go test -memprofile=mem.prof -bench=. ./internal/storage
```