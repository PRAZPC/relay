package storage

import (
	"maps"
	"slices"
	"time"
)

// CopyForWrite returns a detached value for preparing a mutation. A zero time
// reads stored state during AOF replay, before historical deadlines are applied.
func (db *DB) CopyForWrite(key string, now time.Time) (Value, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	entry := db.data[key]
	if entry == nil || (!now.IsZero() && expired(entry, now)) {
		return Value{}, false
	}
	value := entry.Value
	switch data := value.Data.(type) {
	case []string:
		value.Data = slices.Clone(data)
	case map[string]struct{}:
		value.Data = maps.Clone(data)
	case map[string]string:
		value.Data = maps.Clone(data)
	case map[string]float64:
		value.Data = maps.Clone(data)
	case VectorIndex:
		value.Data = maps.Clone(data)
	}
	return value, true
}

// EmptyCollection reports whether a collection has no elements.
func (v Value) EmptyCollection() bool {
	switch data := v.Data.(type) {
	case []string:
		return len(data) == 0
	case map[string]struct{}:
		return len(data) == 0
	case map[string]string:
		return len(data) == 0
	case map[string]float64:
		return len(data) == 0
	case VectorIndex:
		return len(data) == 0
	default:
		return false
	}
}
