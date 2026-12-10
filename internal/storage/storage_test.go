package storage

import (
	"testing"
	"time"
)

func TestDB_SetAndGet(t *testing.T) {
	db := New()

	// Test setting a value
	db.Set("key1", Value{Type: TypeString, Data: "hello"})

	val, exists, err := db.Get("key1")
	if err != nil {
		t.Fatal(err)
	}
	if !exists {
		t.Fatal("expected key to exist")
	}
	if val.Type != TypeString {
		t.Errorf("expected TypeString, got %v", val.Type)
	}
	if val.Data.(string) != "hello" {
		t.Errorf("expected 'hello', got %v", val.Data)
	}

	// Test non-existent key
	_, exists, _ = db.Get("nonexistent")
	if exists {
		t.Fatal("expected key to not exist")
	}
}

func TestDBExpiredKeyIsRemovedOnAccess(t *testing.T) {
	db := New()
	db.Set("expired", Value{Type: TypeString, Data: "old"})
	db.mu.Lock()
	db.data["expired"].ExpiresAt = time.Now().Add(-time.Second).UnixNano()
	db.mu.Unlock()

	if _, exists, err := db.Get("expired"); err != nil || exists {
		t.Fatalf("Get(expired) = (exists %v, error %v), want absent", exists, err)
	}
	if db.Exists("expired") {
		t.Fatal("Exists(expired) = true, want false")
	}
	if db.Type("expired") != "none" {
		t.Fatalf("Type(expired) = %q, want none", db.Type("expired"))
	}
	if db.DBSize() != 0 {
		t.Fatalf("DBSize() = %d, want 0", db.DBSize())
	}
	if db.Delete("expired") {
		t.Fatal("Delete(expired) = true, want false")
	}
}

func TestDBSetClearsExistingExpiration(t *testing.T) {
	db := New()
	db.Set("key", Value{Type: TypeString, Data: "old"})
	db.mu.Lock()
	db.data["key"].ExpiresAt = time.Now().Add(time.Hour).UnixNano()
	db.mu.Unlock()
	db.Set("key", Value{Type: TypeString, Data: "new"})

	value, exists, err := db.Get("key")
	if err != nil || !exists || value.Data != "new" {
		t.Fatalf("Get(key) = (%v, %v, %v), want new value", value, exists, err)
	}
	if db.data["key"].ExpiresAt != 0 {
		t.Fatal("SET-style replacement should clear the previous expiration")
	}
}

func TestDB_Delete(t *testing.T) {
	db := New()
	db.Set("key1", Value{Type: TypeString, Data: "hello"})

	if !db.Delete("key1") {
		t.Fatal("expected delete to return true")
	}

	_, exists, _ := db.Get("key1")
	if exists {
		t.Fatal("expected key to be deleted")
	}

	if db.Delete("nonexistent") {
		t.Fatal("expected delete to return false for nonexistent key")
	}
}

func TestDB_Type(t *testing.T) {
	db := New()
	db.Set("str", Value{Type: TypeString, Data: "hello"})
	db.Set("list", Value{Type: TypeList, Data: []string{"a", "b"}})

	if db.Type("str") != "string" {
		t.Errorf("expected 'string', got %v", db.Type("str"))
	}
	if db.Type("list") != "list" {
		t.Errorf("expected 'list', got %v", db.Type("list"))
	}
	if db.Type("nonexistent") != "none" {
		t.Errorf("expected 'none', got %v", db.Type("nonexistent"))
	}
}

func TestStringCmds_IncrDecr(t *testing.T) {
	db := New()
	cmds := NewStringCmds(db)

	// Test INCR on new key
	val, err := cmds.Incr("counter")
	if err != nil {
		t.Fatal(err)
	}
	if val != 1 {
		t.Errorf("expected 1, got %d", val)
	}

	// Increment again
	val, err = cmds.Incr("counter")
	if err != nil {
		t.Fatal(err)
	}
	if val != 2 {
		t.Errorf("expected 2, got %d", val)
	}

	// Test DECR
	val, err = cmds.Decr("counter")
	if err != nil {
		t.Fatal(err)
	}
	if val != 1 {
		t.Errorf("expected 1, got %d", val)
	}
}

func TestStringCmds_Append(t *testing.T) {
	db := New()
	cmds := NewStringCmds(db)

	// Append to existing string
	length, err := cmds.Append("key", "world")
	if err != nil {
		t.Fatal(err)
	}
	if length != 5 {
		t.Errorf("expected length 5, got %d", length)
	}

	val, exists, _ := cmds.Get("key")
	if !exists || val != "world" {
		t.Errorf("expected 'world', got %v", val)
	}

	// Append again
	length, err = cmds.Append("key", "!")
	if err != nil {
		t.Fatal(err)
	}
	if length != 6 {
		t.Errorf("expected length 6, got %d", length)
	}

	val, exists, _ = cmds.Get("key")
	if !exists || val != "world!" {
		t.Errorf("expected 'world!', got %v", val)
	}
}

func TestStringCmds_MSetMGet(t *testing.T) {
	db := New()
	cmds := NewStringCmds(db)

	// Test MSet
	err := cmds.MSet(map[string]string{
		"key1": "value1",
		"key2": "value2",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Test MGet
	result, err := cmds.MGet([]string{"key1", "key2", "key3"})
	if err != nil {
		t.Fatal(err)
	}

	if result["key1"] != "value1" {
		t.Errorf("expected 'value1', got %v", result["key1"])
	}
	if result["key2"] != "value2" {
		t.Errorf("expected 'value2', got %v", result["key2"])
	}
	if _, ok := result["key3"]; ok {
		t.Error("key3 should not be in result")
	}
}

func TestDB_DBSize(t *testing.T) {
	db := New()
	if db.DBSize() != 0 {
		t.Errorf("expected empty db to have size 0, got %d", db.DBSize())
	}

	db.Set("key1", Value{Type: TypeString, Data: "val1"})
	db.Set("key2", Value{Type: TypeString, Data: "val2"})
	db.Set("key3", Value{Type: TypeString, Data: "val3"})

	if db.DBSize() != 3 {
		t.Errorf("expected size 3, got %d", db.DBSize())
	}
}
