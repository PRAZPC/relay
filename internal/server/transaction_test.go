package server

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/PRAZPC/relay/internal/config"
	"github.com/PRAZPC/relay/pkg/relayclient"
)

func TestTransactionsOverTCP(t *testing.T) {
	addr := runFeatureServer(t, &config.Config{
		ListenAddr: "127.0.0.1:0", DataDir: t.TempDir(), Persistence: config.PersistenceConfig{AOFEnabled: true},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	dial := func() *relayclient.Client {
		t.Helper()
		client, err := relayclient.Dial(ctx, addr, relayclient.Options{})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = client.Close() })
		return client
	}
	queued, peer := dial(), dial()
	do := func(client *relayclient.Client, command string, args ...string) relayclient.Reply {
		t.Helper()
		reply, err := client.Do(ctx, command, args...)
		if err != nil {
			t.Fatalf("%s: %v", command, err)
		}
		return reply
	}
	want := func(client *relayclient.Client, value, command string, args ...string) {
		t.Helper()
		if reply := do(client, command, args...); string(reply.Value) != value {
			t.Fatalf("%s = %q, want %q", command, reply.Value, value)
		}
	}
	conflict := func() {
		t.Helper()
		if reply := do(queued, "EXEC"); reply.Type != '*' || reply.Array != nil {
			t.Fatalf("watch conflict = %+v, want null array", reply)
		}
	}

	want(queued, "OK", "WATCH", "initially-missing")
	want(queued, "OK", "MULTI")
	want(queued, "QUEUED", "SET", "counter", "5")
	want(queued, "QUEUED", "INCR", "counter")
	want(queued, "QUEUED", "GET", "counter")
	want(peer, "0", "EXISTS", "counter")
	want(peer, "OK", "SET", "unrelated", "1")
	reply := do(queued, "EXEC")
	if reply.Type != '*' || len(reply.Array) != 3 || string(reply.Array[0].Value) != "OK" ||
		reply.Array[1].Type != ':' || string(reply.Array[1].Value) != "6" ||
		reply.Array[2].Type != '$' || string(reply.Array[2].Value) != "6" {
		t.Fatalf("EXEC replies = %+v", reply)
	}
	want(peer, "6", "GET", "counter")

	want(queued, "OK", "WATCH", "initially-missing")
	want(peer, "OK", "SET", "initially-missing", "temporary")
	want(peer, "1", "DEL", "initially-missing")
	want(queued, "OK", "MULTI")
	want(queued, "QUEUED", "DEL", "counter")
	conflict()
	want(peer, "6", "GET", "counter")

	want(peer, "OK", "SET", "expiring", "value")
	want(peer, "1", "PEXPIRE", "expiring", "500")
	want(queued, "OK", "WATCH", "expiring")
	for string(do(peer, "EXISTS", "expiring").Value) != "0" {
		time.Sleep(10 * time.Millisecond)
	}
	want(queued, "OK", "MULTI")
	conflict()

	want(queued, "OK", "WATCH", "counter")
	want(peer, "OK", "SET", "counter", "7")
	want(queued, "OK", "UNWATCH")
	want(queued, "OK", "MULTI")
	want(queued, "QUEUED", "GET", "counter")
	if reply := do(queued, "EXEC"); len(reply.Array) != 1 || string(reply.Array[0].Value) != "7" {
		t.Fatalf("UNWATCH did not clear conflict: %+v", reply)
	}
	want(queued, "OK", "WATCH", "counter")
	want(queued, "OK", "MULTI")
	want(queued, "QUEUED", "DEL", "counter")
	want(queued, "OK", "DISCARD")
	want(peer, "7", "GET", "counter")

	want(queued, "OK", "MULTI")
	want(queued, "QUEUED", "SET", "rejected", "value")
	if _, err := queued.Do(ctx, "PUBLISH", "events", "side effect"); err == nil {
		t.Fatal("PUBLISH was accepted inside MULTI")
	}
	if _, err := queued.Do(ctx, "EXEC"); err == nil || !strings.HasPrefix(err.Error(), "EXECABORT") {
		t.Fatalf("EXEC of rejected queue: %v", err)
	}
	want(peer, "0", "EXISTS", "rejected")

	want(queued, "OK", "MULTI")
	want(queued, "QUEUED", "SET", "runtime", "not-an-integer")
	want(queued, "QUEUED", "INCR", "runtime")
	if _, err := queued.Do(ctx, "EXEC"); err == nil || !strings.HasPrefix(err.Error(), "EXECABORT") {
		t.Fatalf("EXEC with runtime error: %v", err)
	}
	want(peer, "0", "EXISTS", "runtime")
	want(queued, "PONG", "PING")
	want(queued, "OK", "MULTI")
	if reply := do(queued, "EXEC"); reply.Type != '*' || reply.Array == nil || len(reply.Array) != 0 {
		t.Fatalf("empty EXEC = %+v, want an empty array", reply)
	}
}
