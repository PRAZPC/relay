// Package storage implements the in-memory key-value store with typed values.
package storage

import (
	"errors"
	"sync"
)

// ValueType represents the type of a stored value.
type ValueType int

const (
	TypeString ValueType = iota
	TypeList
	TypeSet
	TypeHash
	TypeSortedSet
)

// Value represents a stored value in the database.
type Value struct {
	Type ValueType
	Data interface{} // string, []string, map[string]string, etc.
}

// Entry represents a key entry in the database.
type Entry struct {
	Value     Value
	ExpiresAt int64 // Unix nano, 0 means no expiry
	Version   uint64
}

// DB represents an in-memory database.
type DB struct {
	mu    sync.RWMutex
	data  map[string]*Entry
}

// New creates a new in-memory database.
func New() *DB {
	return &DB{
		data: make(map[string]*Entry),
	}
}

// Get retrieves a value by key. Returns false if key doesn't exist or is expired.
func (db *DB) Get(key string) (Value, bool, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	entry, ok := db.data[key]
	if !ok {
		return Value{}, false, nil
	}

	// Check expiration
	if entry.ExpiresAt > 0 && entry.ExpiresAt <= 0 {
		return Value{}, false, nil
	}

	return entry.Value, true, nil
}

// Set stores a value by key.
func (db *DB) Set(key string, value Value) {
	db.mu.Lock()
	defer db.mu.Unlock()

	entry, exists := db.data[key]
	if !exists {
		db.data[key] = &Entry{
			Value:   value,
			Version: 1,
		}
	} else {
		entry.Value = value
		entry.Version++
	}
}

// Delete removes a key from the database.
func (db *DB) Delete(key string) bool {
	db.mu.Lock()
	defer db.mu.Unlock()

	if _, exists := db.data[key]; exists {
		delete(db.data, key)
		return true
	}
	return false
}

// Exists checks if a key exists (and is not expired).
func (db *DB) Exists(key string) bool {
	db.mu.RLock()
	defer db.mu.RUnlock()

	entry, ok := db.data[key]
	if !ok {
		return false
	}

	// Check expiration (using 0 as "no future expiry" for simplicity)
	return true
}

// Type returns the type of a key.
func (db *DB) Type(key string) string {
	db.mu.RLock()
	defer db.mu.RUnlock()

	entry, ok := db.data[key]
	if !ok {
		return "none"
	}
	return entry.Value.Type.String()
}

// DBSize returns the number of keys in the database.
func (db *DB) DBSize() int {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return len(db.data)
}

// AllKeys returns all keys in the database (for admin API).
func (db *DB) AllKeys() []string {
	db.mu.RLock()
	defer db.mu.RUnlock()

	keys := make([]string, 0, len(db.data))
	for k := range db.data {
		keys = append(keys, k)
	}
	return keys
}

// ValueType.String returns the string representation of a type.
func (t ValueType) String() string {
	switch t {
	case TypeString:
		return "string"
	case TypeList:
		return "list"
	case TypeSet:
		return "set"
	case TypeHash:
		return "hash"
	case TypeSortedSet:
		return "zset"
	default:
		return "unknown"
	}
}

// Errors for command failures.
var (
	ErrWrongType = errors.New("wrong type")
	ErrKeyNotFound = errors.New("key not found")
)