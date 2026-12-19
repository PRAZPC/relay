package engine

import (
	"io"
	"path/filepath"
	"testing"
	"time"
)

func TestIncrementalReplicationUsesCursorAndResetsAfterCompaction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "relay.aof")
	primary, err := OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	defer primary.Close()
	for _, args := range [][]string{
		{"HSET", "hash", "first", "old"},
		{"EXPIRE", "hash", "600"},
	} {
		if _, err := primary.Execute(args[0], args[1:]); err != nil {
			t.Fatal(err)
		}
	}
	var cursor ReplicationCursor
	var checkpoint [][]byte
	start := func(full bool, position, head ReplicationCursor) error {
		if !full || position.Generation == "" {
			t.Fatalf("expected checkpoint, got full=%v cursor=%+v", full, position)
		}
		cursor = position
		if head != position {
			t.Fatalf("checkpoint cursor and head differ: %+v, %+v", position, head)
		}
		return nil
	}
	add := func(payload []byte, _ int64) error {
		checkpoint = append(checkpoint, payload)
		return nil
	}
	if err := primary.ExportReplication(cursor, start, add); err != nil {
		t.Fatal(err)
	}
	replica, err := ImportCheckpoint(func() ([]byte, error) {
		if len(checkpoint) == 0 {
			return nil, io.EOF
		}
		data := checkpoint[0]
		checkpoint = checkpoint[1:]
		return data, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// Model a replica reading after the old deadline while the primary's
	// pre-deadline PERSIST and subsequent collection mutation are in flight.
	replica.db.SetExpiration("hash", time.Now().Add(-time.Second).UnixNano())
	if reply, err := replica.Execute("EXISTS", []string{"hash"}); err != nil || string(reply.Value) != "0" {
		t.Fatalf("expired key visible before catch-up: %+v, %v", reply, err)
	}
	for _, args := range [][]string{{"PERSIST", "hash"}, {"HSET", "hash", "second", "new"}} {
		if _, err := primary.Execute(args[0], args[1:]); err != nil {
			t.Fatal(err)
		}
	}
	var mutations int
	var announcedHead ReplicationCursor
	if err := primary.ExportReplication(cursor, func(full bool, position, head ReplicationCursor) error {
		if full || position != cursor {
			t.Fatalf("incremental cursor not honored: %v, %+v", full, position)
		}
		announcedHead = head
		return nil
	}, func(record []byte, offset int64) error {
		if offset <= cursor.Offset {
			t.Fatalf("offset did not advance: %d", offset)
		}
		if err := replica.ApplyReplicatedMutation(record); err != nil {
			return err
		}
		cursor.Offset = offset
		mutations++
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if mutations != 2 || cursor != announcedHead {
		t.Fatalf("received %d mutations at %+v, want 2 at %+v", mutations, cursor, announcedHead)
	}
	for field, want := range map[string]string{"first": "old", "second": "new"} {
		if reply, err := replica.Execute("HGET", []string{"hash", field}); err != nil || string(reply.Value) != want {
			t.Fatalf("replica field %q = %+v, %v", field, reply, err)
		}
	}
	if err := primary.ExportReplication(cursor, func(full bool, position, head ReplicationCursor) error {
		if full || position != cursor || head != cursor {
			t.Fatalf("unexpected idle sync mode or cursor")
		}
		return nil
	}, func([]byte, int64) error {
		t.Fatal("idle sync sent a mutation")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := primary.Compact(); err != nil {
		t.Fatal(err)
	}
	old := cursor
	if err := primary.ExportReplication(old, start, add); err != nil {
		t.Fatal(err)
	}
	if old.Generation == cursor.Generation || len(checkpoint) == 0 {
		t.Fatal("compaction did not invalidate the old cursor")
	}
}
