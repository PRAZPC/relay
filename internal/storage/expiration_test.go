package storage

import (
	"testing"
	"time"
)

func TestExpireKeysKeepsUpdatedAndPersistentEntries(t *testing.T) {
	db := New()
	now := time.Now()
	past, future := now.Add(-time.Second).UnixNano(), now.Add(time.Hour).UnixNano()
	value := Value{Type: TypeString, Data: "v"}
	for _, key := range []string{"first", "second", "extended", "persisted", "replaced", "deleted"} {
		db.Set(key, value)
		db.SetExpiration(key, past)
	}
	db.SetExpiration("first", past-1)
	db.SetExpiration("extended", future)
	db.SetExpiration("persisted", 0)
	db.Set("replaced", value)
	db.Delete("deleted")

	db.ExpireKeys(now, 1)
	if db.data["first"] != nil || db.data["second"] == nil {
		t.Fatal("cleanup did not honor the deadline order and work budget")
	}
	db.ExpireKeys(now, 1)
	if db.data["second"] != nil || len(db.deadlines) != 1 {
		t.Fatal("cleanup retained an expired entry or a stale deadline")
	}
	for _, key := range []string{"extended", "persisted", "replaced"} {
		if !db.Exists(key) {
			t.Errorf("cleanup removed live key %q", key)
		}
	}
}
