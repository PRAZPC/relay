package engine

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/relayproj/relay/internal/eviction"
)

func TestCollectionReplayResetsAnExpiredTarget(t *testing.T) {
	path := filepath.Join(t.TempDir(), "relay.aof")
	e, err := OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Execute("LPUSH", []string{"list", "old"}); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Second).UnixNano()
	if err := e.logMutation(expireAtRecord, []string{"list", strconv.FormatInt(past, 10)}); err != nil {
		t.Fatal(err)
	}
	e.db.SetExpiration("list", past)
	if _, err := e.Execute("LPUSH", []string{"list", "new"}); err != nil {
		t.Fatal(err)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	reply, err := reopened.Execute("LRANGE", []string{"list", "0", "-1"})
	if err != nil || len(reply.Array) != 1 || string(reply.Array[0].Value) != "new" {
		t.Fatalf("recreated list after replay = %+v, %v", reply, err)
	}
}

func TestCollectionBudgetRejectsWritesAndRecoversEvictions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "relay.aof")
	e, err := OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	e.ConfigureMemory(195, eviction.POLICY_NO_EVICTION)
	if _, err := e.Execute("SET", []string{"victim", "v"}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Execute("HSET", []string{"hash", "a", "x"}); err != nil {
		t.Fatal(err)
	}
	change := []string{"hash", "a", strings.Repeat("y", 30)}
	if _, err := e.Execute("HSET", change); err != errMemoryLimit {
		t.Fatalf("HSET at budget = %v, want memory limit error", err)
	}
	if frame, err := e.Execute("HGET", []string{"hash", "a"}); err != nil || string(frame.Value) != "x" {
		t.Fatalf("rejected write changed hash: %+v, %v", frame, err)
	}
	e.ConfigureMemory(195, eviction.POLICY_ALLKEYS_LRU)
	if _, err := e.Execute("HSET", change); err != nil {
		t.Fatal(err)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if frame, err := reopened.Execute("EXISTS", []string{"victim"}); err != nil || string(frame.Value) != "0" {
		t.Fatalf("evicted key returned after replay: %+v, %v", frame, err)
	}
	if frame, err := reopened.Execute("HGET", []string{"hash", "a"}); err != nil || string(frame.Value) != change[2] {
		t.Fatalf("accepted hash write did not recover: %+v, %v", frame, err)
	}
}
