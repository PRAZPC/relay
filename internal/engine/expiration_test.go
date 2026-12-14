package engine

import (
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestReplayAppliesPersistBeforeCheckingOldDeadlines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "relay.aof")
	e, err := OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	deadline := strconv.FormatInt(time.Now().Add(-time.Hour).UnixNano(), 10)
	for _, key := range []string{"saved", "expired"} {
		if err := e.logMutation("SET", []string{key, "value"}); err != nil {
			t.Fatal(err)
		}
		if err := e.logMutation(expireAtRecord, []string{key, deadline}); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.logMutation("PERSIST", []string{"saved"}); err != nil {
		t.Fatal(err)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	e, err = OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for key, want := range map[string]string{"saved": "-1", "expired": "-2"} {
		reply, err := e.Execute("PTTL", []string{key})
		if err != nil || string(reply.Value) != want {
			t.Errorf("PTTL %s = %q, %v, want %s", key, reply.Value, err, want)
		}
	}
}
