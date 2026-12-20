// Package storage implements the in-memory key-value store with typed values.
package storage

import (
	"errors"
	"math"
	"sync"
	"time"
)

// ValueType represents the type of a stored value.
type ValueType int

const (
	TypeString ValueType = iota
	TypeList
	TypeSet
	TypeHash
	TypeSortedSet
	TypeVector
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
	expiry    *deadline
	bytes     uint64
	lastUsed  uint64
	accesses  uint64
}

// DB represents an in-memory database.
type DB struct {
	mu             sync.RWMutex
	data           map[string]*Entry
	deadlines      deadlineQueue
	usedBytes      uint64
	accessSequence uint64
	retainExpired  bool
	batch          *batchJournal
	watches        map[string]*watchRevision
}

// New creates a new in-memory database.
func New() *DB {
	return &DB{
		data: make(map[string]*Entry),
	}
}

// RetainExpired keeps expired entries available to historical replication
// writes while hiding them from reads. Set this before exposing a replica.
func (db *DB) RetainExpired() {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.retainExpired = true
}

// Get retrieves a value by key. Returns false if key doesn't exist or is expired.
func (db *DB) Get(key string) (Value, bool, error) {
	db.mu.Lock()
	defer db.mu.Unlock()

	entry := db.liveEntryLocked(key)
	if entry == nil {
		return Value{}, false, nil
	}
	db.saveEntryLocked(key, entry)
	db.recordAccessLocked(entry)
	return entry.Value, true, nil
}

func (db *DB) liveEntryLocked(key string) *Entry {
	entry := db.data[key]
	if entry != nil && expired(entry, time.Now()) {
		if !db.retainExpired {
			db.deleteLocked(key, entry)
		}
		return nil
	}
	return entry
}

func (db *DB) recordAccessLocked(entry *Entry) {
	db.accessSequence++
	entry.lastUsed = db.accessSequence
	if entry.accesses < math.MaxUint64 {
		entry.accesses++
	}
}

// Set stores a value by key.
func (db *DB) Set(key string, value Value) {
	db.SetWithExpiration(key, value, 0)
}

// SetKeepingExpiration replaces a value while retaining its existing deadline.
func (db *DB) SetKeepingExpiration(key string, value Value) {
	db.set(key, value, 0, true)
}

// SetWithExpiration stores a value with an absolute deadline. Zero clears it.
func (db *DB) SetWithExpiration(key string, value Value, expiresAt int64) {
	db.set(key, value, expiresAt, false)
}

func (db *DB) set(key string, value Value, expiresAt int64, keepExpiration bool) {
	db.mu.Lock()
	defer db.mu.Unlock()

	entry, exists := db.data[key]
	db.saveEntryLocked(key, entry)
	db.invalidateWatchesLocked(key)
	if !exists {
		entry = &Entry{}
		db.data[key] = entry
	}
	if !keepExpiration {
		db.setDeadlineLocked(key, entry, expiresAt)
	}
	db.usedBytes -= entry.bytes
	entry.Value = value
	entry.bytes = entryBytes(key, value.Data)
	entry.Version++
	db.usedBytes += entry.bytes
	db.recordAccessLocked(entry)
}

// Delete removes a key from the database.
func (db *DB) Delete(key string) bool {
	db.mu.Lock()
	defer db.mu.Unlock()

	if entry, exists := db.data[key]; exists {
		wasLive := !expired(entry, time.Now())
		db.deleteLocked(key, entry)
		return wasLive
	}
	return false
}

// Exists checks if a key exists (and is not expired).
func (db *DB) Exists(key string) bool {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.liveEntryLocked(key) != nil
}

// Type returns the type of a key.
func (db *DB) Type(key string) string {
	db.mu.Lock()
	defer db.mu.Unlock()
	entry := db.liveEntryLocked(key)
	if entry == nil {
		return "none"
	}
	return entry.Value.Type.String()
}

// DBSize returns the number of keys in the database.
func (db *DB) DBSize() int {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.removeExpiredLocked(time.Now())
	return len(db.data)
}

// AllKeys returns all keys in the database (for admin API).
func (db *DB) AllKeys() []string {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.removeExpiredLocked(time.Now())

	keys := make([]string, 0, len(db.data))
	for k := range db.data {
		keys = append(keys, k)
	}
	return keys
}

func expired(entry *Entry, now time.Time) bool {
	return entry.ExpiresAt > 0 && entry.ExpiresAt <= now.UnixNano()
}

func (db *DB) removeExpiredLocked(now time.Time) {
	for key, entry := range db.data {
		if expired(entry, now) {
			db.deleteLocked(key, entry)
		}
	}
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
	case TypeVector:
		return "vector"
	default:
		return "unknown"
	}
}

// Errors for command failures.
var (
	ErrWrongType   = errors.New("wrong type")
	ErrKeyNotFound = errors.New("key not found")
)
