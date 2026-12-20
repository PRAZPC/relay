package engine

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/PRAZPC/relay/internal/eviction"
	"github.com/PRAZPC/relay/internal/transaction"
)

func TestTransactionReplayAndReplicationUseOneRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "relay.aof")
	primary, err := OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	defer primary.Close()
	before := primary.ReplicationPosition()
	reply, err := primary.ExecuteBatch([]transaction.Command{
		{Name: "SET", Args: []string{"key", "value", "EX", "3600"}},
		{Name: "HSET", Args: []string{"hash", "field", "old"}},
		{Name: "HSET", Args: []string{"hash", "field", "new"}},
		{Name: "GET", Args: []string{"key"}},
	}, nil)
	if err != nil || len(reply.Array) != 4 || string(reply.Array[3].Value) != "value" {
		t.Fatalf("exec = %+v, %v", reply, err)
	}
	replica := NewEngine()
	var records int
	err = primary.ExportReplication(before, func(full bool, position, head ReplicationCursor) error {
		if full || position != before || head.Offset <= before.Offset {
			t.Fatalf("unexpected replication start %v, %+v, %+v", full, position, head)
		}
		return nil
	}, func(record []byte, _ int64) error {
		records++
		// A record whose final mutation is incomplete must apply none of it.
		if err := replica.ApplyReplicatedMutation(record[:len(record)-1]); err == nil {
			t.Fatal("replica accepted incomplete batch")
		}
		if reply, err := replica.Execute("EXISTS", []string{"key", "hash"}); err != nil || string(reply.Value) != "0" {
			t.Fatalf("replica applied a partial batch: %+v, %v", reply, err)
		}
		return replica.ApplyReplicatedMutation(record)
	})
	if err != nil || records != 1 {
		t.Fatalf("transaction tail = %d records, %v", records, err)
	}
	after := primary.ReplicationPosition()
	if err := primary.Close(); err != nil {
		t.Fatal(err)
	}
	recovered, err := OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	defer recovered.Close()
	for _, db := range []*Engine{replica, recovered} {
		if reply, err := db.Execute("HGET", []string{"hash", "field"}); err != nil || string(reply.Value) != "new" {
			t.Fatalf("replayed hash = %+v, %v", reply, err)
		}
		if ttl, ok := db.db.Expiration("key", time.Now()); !ok || ttl <= time.Now().UnixNano() {
			t.Fatalf("replayed expiration = %d, %v", ttl, ok)
		}
	}
	if err := recovered.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, after.Offset-1); err != nil {
		t.Fatal(err)
	}
	incomplete, err := OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	defer incomplete.Close()
	if reply, err := incomplete.Execute("EXISTS", []string{"key", "hash"}); err != nil || string(reply.Value) != "0" {
		t.Fatalf("restart replayed a partial batch: %+v, %v", reply, err)
	}
}

func TestTransactionRollbackRestoresEvictionAndWatches(t *testing.T) {
	db := NewEngine()
	if _, err := db.Execute("SET", []string{"a", "1", "EX", "3600"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Execute("SET", []string{"b", "1"}); err != nil {
		t.Fatal(err)
	}
	deadline, _ := db.db.Expiration("a", time.Now())
	db.ConfigureMemory(132, eviction.POLICY_ALLKEYS_LRU)
	watches := db.WatchKeys([]string{"a", "b"})
	defer watches[0].Release()
	defer watches[1].Release()
	if _, err := db.ExecuteBatch([]transaction.Command{
		{Name: "SET", Args: []string{"b", "bad"}}, // This growth evicts a.
		{Name: "INCR", Args: []string{"b"}},
	}, nil); err == nil {
		t.Fatal("invalid INCR did not abort the transaction")
	}
	if now, ok := db.db.Expiration("a", time.Now()); !ok || now != deadline {
		t.Fatalf("rollback did not restore deadline: %d, %t", now, ok)
	}
	if reply, err := db.Execute("GET", []string{"b"}); err != nil || string(reply.Value) != "1" {
		t.Fatalf("rollback did not restore b: %+v, %v", reply, err)
	}
	for _, watch := range watches {
		if watch.Changed(time.Now()) {
			t.Fatal("rollback invalidated a watch")
		}
	}
}

func TestTransactionRollsBackOnAOFWriteFailure(t *testing.T) {
	db, err := OpenEngine(filepath.Join(t.TempDir(), "relay.aof"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecuteBatch([]transaction.Command{{Name: "SET", Args: []string{"key", "value"}}}, nil)
	if !errors.Is(err, errPersistenceWrite) {
		t.Fatalf("expected AOF error, got %v", err)
	}
	if reply, err := db.Execute("GET", []string{"key"}); err != nil || reply.Value != nil {
		t.Fatalf("failed AOF commit published key: %+v, %v", reply, err)
	}
}
