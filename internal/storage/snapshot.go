package storage

import (
	"errors"
	"math"
	"time"
)

// SnapshotEntry holds a binary-safe value, its deadline, and eviction state.
type SnapshotEntry struct {
	Key       string
	Type      ValueType
	Text      string
	List      []string
	Set       map[string]struct{}
	Hash      map[string]string
	Scores    map[string]float64
	Vectors   VectorIndex
	ExpiresAt int64
	Version   uint64
	LastUsed  uint64
	Accesses  uint64
}

// Snapshot visits live entries under a read lock. The visitor must consume
// the value before returning and must not mutate the database.
func (db *DB) Snapshot(now time.Time, visit func(SnapshotEntry) error) error {
	db.mu.RLock()
	defer db.mu.RUnlock()
	for key, entry := range db.data {
		if expired(entry, now) {
			continue
		}
		row := SnapshotEntry{
			Key: key, Type: entry.Value.Type, ExpiresAt: entry.ExpiresAt,
			Version: entry.Version, LastUsed: entry.lastUsed, Accesses: entry.accesses,
		}
		switch value := entry.Value.Data.(type) {
		case string:
			row.Text = value
		case []string:
			row.List = value
		case map[string]struct{}:
			row.Set = value
		case map[string]string:
			row.Hash = value
		case map[string]float64:
			row.Scores = value
		case VectorIndex:
			row.Vectors = value
		default:
			return errors.New("unsupported snapshot value")
		}
		if err := visit(row); err != nil {
			return err
		}
	}
	return nil
}

// RestoreSnapshot restores an entry before the newer AOF mutations are replayed.
func (db *DB) RestoreSnapshot(row SnapshotEntry) error {
	return db.restoreSnapshot(row, false)
}

// InstallMigratedEntry installs a record whose destination was checked before
// it was written. During replay an older, expired version may still be stored.
func (db *DB) InstallMigratedEntry(row SnapshotEntry) error {
	return db.restoreSnapshot(row, true)
}

func (db *DB) restoreSnapshot(row SnapshotEntry, replace bool) error {
	var value any
	switch row.Type {
	case TypeString:
		value = row.Text
	case TypeList:
		value = row.List
	case TypeSet:
		value = row.Set
	case TypeHash:
		value = row.Hash
	case TypeSortedSet:
		for _, score := range row.Scores {
			if math.IsNaN(score) || math.IsInf(score, 0) {
				return errors.New("invalid snapshot score")
			}
		}
		value = row.Scores
	case TypeVector:
		dimension := 0
		for _, vector := range row.Vectors {
			if dimension == 0 {
				dimension = len(vector)
			}
			if len(vector) != dimension {
				return errors.New("inconsistent snapshot vector dimensions")
			}
			var nonzero bool
			for _, coordinate := range vector {
				if math.IsNaN(coordinate) || math.IsInf(coordinate, 0) {
					return errors.New("invalid snapshot vector coordinate")
				}
				nonzero = nonzero || coordinate != 0
			}
			if !nonzero {
				return errors.New("invalid zero snapshot vector")
			}
		}
		value = row.Vectors
	default:
		return errors.New("unknown snapshot value type")
	}
	stored := Value{Type: row.Type, Data: value}
	if row.ExpiresAt < 0 || row.Version == 0 || row.LastUsed == 0 || row.Accesses == 0 || stored.EmptyCollection() {
		return errors.New("invalid snapshot entry")
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	if previous := db.data[row.Key]; previous != nil {
		if !replace {
			return errors.New("duplicate snapshot key")
		}
		db.deleteLocked(row.Key, previous)
	}
	entry := &Entry{
		Value: stored, Version: row.Version, lastUsed: row.LastUsed,
		accesses: row.Accesses, bytes: entryBytes(row.Key, value),
	}
	db.data[row.Key] = entry
	db.usedBytes += entry.bytes
	db.accessSequence = max(db.accessSequence, row.LastUsed)
	db.setDeadlineLocked(row.Key, entry, row.ExpiresAt)
	return nil
}
