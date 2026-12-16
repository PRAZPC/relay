package engine

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCheckpointAndTailRecover(t *testing.T) {
	path := filepath.Join(t.TempDir(), "relay.aof")
	e, err := OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = e.Close() }()
	binary := strings.Repeat("\x00\xff", snapshotChunkSize/2+10)
	for _, args := range [][]string{
		{"SET", "binary\x00\xff", binary},
		{"RPUSH", "list", "a", "b"},
		{"SADD", "set", "a", "b"},
		{"HSET", "hash", "a", "v"},
		{"ZADD", "scores", "1.5", "a"},
		{"SET", "deleted", strings.Repeat("x", snapshotChunkSize)},
		{"DEL", "deleted"},
		{"SET", "expired", "old"},
		{"EXPIRE", "hash", "600"},
	} {
		if _, err := e.Execute(args[0], args[1:]); err != nil {
			t.Fatalf("%s: %v", args[0], err)
		}
	}
	deadline, _ := e.db.Expiration("hash", time.Now())
	e.db.SetExpiration("expired", time.Now().Add(-time.Second).UnixNano())
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Execute("COMPACT", nil); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if after.Size() >= before.Size() {
		t.Fatalf("compaction did not shrink the log: %d -> %d", before.Size(), after.Size())
	}
	if _, err := e.Execute("HSET", []string{"hash", "b", "tail"}); err != nil {
		t.Fatal(err)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	e = reopened
	if at, found := e.db.Expiration("hash", time.Now()); !found || at != deadline {
		t.Fatalf("hash deadline = %d, %v, want %d", at, found, deadline)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"GET", "binary\x00\xff"}, binary},
		{[]string{"LLEN", "list"}, "2"},
		{[]string{"SCARD", "set"}, "2"},
		{[]string{"HGET", "hash", "a"}, "v"},
		{[]string{"HGET", "hash", "b"}, "tail"},
		{[]string{"ZSCORE", "scores", "a"}, "1.5"},
		{[]string{"EXISTS", "deleted", "expired"}, "0"},
	} {
		reply, err := e.Execute(tc.args[0], tc.args[1:])
		if err != nil || !bytes.Equal(reply.Value, []byte(tc.want)) {
			t.Errorf("%s %s after replay = %d bytes, %v, want %d bytes", tc.args[0], tc.args[1], len(reply.Value), err, len(tc.want))
		}
	}
}

func TestRecoveryRejectsIncompleteCheckpoint(t *testing.T) {
	path := filepath.Join(t.TempDir(), "relay.aof")
	e, err := OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Compact(); err != nil {
		t.Fatal(err)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, info.Size()-1); err != nil {
		t.Fatal(err)
	}
	e, err = OpenEngine(path)
	if err == nil {
		_ = e.Close()
		t.Fatal("recovered an incomplete checkpoint")
	}
	if !strings.Contains(err.Error(), "incomplete AOF checkpoint") {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil || after.Size() != info.Size()-1 {
		t.Fatalf("recovery changed the incomplete checkpoint: %v, %v", after, err)
	}
}
