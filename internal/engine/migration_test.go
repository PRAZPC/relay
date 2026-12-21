package engine

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/PRAZPC/relay/internal/cluster"
)

func TestMigrateSlotResumesAfterDestinationCommit(t *testing.T) {
	sourcePath := filepath.Join(t.TempDir(), "relay.aof")
	destinationPath := filepath.Join(t.TempDir(), "relay.aof")
	open := func(path string) *Engine {
		t.Helper()
		db, err := OpenEngine(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Close() })
		return db
	}
	closeDB := func(db *Engine) {
		t.Helper()
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
	command := func(db *Engine, name string, args ...string) string {
		t.Helper()
		reply, err := db.Execute(name, args)
		if err != nil {
			t.Fatal(err)
		}
		return string(reply.Value)
	}
	source, destination := open(sourcePath), open(destinationPath)
	key, hash, other := "{move}:key", "{move}:hash", "{stay}:key"
	payload := "binary\x00\r\n"
	command(source, "SET", key, payload, "EX", "600")
	command(source, "HSET", hash, "field", "value")
	command(source, "SET", other, "untouched")
	command(destination, "SET", key, "conflict")
	deadline, _ := source.db.Expiration(key, time.Now())
	slot := cluster.HashSlot(key)
	if cluster.HashSlot(other) == slot {
		t.Fatal("test keys share a slot")
	}
	if moved, err := source.moveSlot(destination, slot); moved != 0 || err == nil {
		t.Fatalf("destination conflict: moved %d, err %v", moved, err)
	}
	if got := command(destination, "EXISTS", hash); got != "0" {
		t.Fatal("conflict preflight moved another key")
	}
	command(destination, "DEL", key)
	// Keep only the durable destination write, as if the process stopped
	// just before deleting the key from the source.
	entries, err := source.slotEntries(slot, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := destination.writeMigratedEntry(entries[key]); err != nil {
		t.Fatal(err)
	}
	closeDB(destination)
	if moved, err := MigrateSlot(sourcePath, destinationPath, slot); moved != 0 || err == nil {
		t.Fatalf("migration with the source locked: moved %d, err %v", moved, err)
	}
	closeDB(source)
	if moved, err := MigrateSlot(sourcePath, destinationPath, slot); moved != 2 || err != nil {
		t.Fatalf("resume: moved %d, err %v", moved, err)
	}
	if moved, err := MigrateSlot(sourcePath, destinationPath, slot); moved != 0 || err != nil {
		t.Fatalf("repeat completed migration: moved %d, err %v", moved, err)
	}
	source, destination = open(sourcePath), open(destinationPath)
	if got := command(source, "EXISTS", key, hash); got != "0" {
		t.Fatalf("source retained migrated keys: %s", got)
	}
	if got := command(source, "GET", other); got != "untouched" {
		t.Fatalf("unrelated key: %q", got)
	}
	if got := command(destination, "GET", key); got != payload {
		t.Fatalf("migrated payload: %q", got)
	}
	if got := command(destination, "HGET", hash, "field"); got != "value" {
		t.Fatalf("migrated hash field: %q", got)
	}
	if got, live := destination.db.Expiration(key, time.Now()); !live || got != deadline {
		t.Fatalf("migrated deadline %d, live=%t, want %d", got, live, deadline)
	}
}
