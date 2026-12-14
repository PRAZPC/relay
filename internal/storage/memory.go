package storage

import "time"

// entryOverhead is a fixed dataset charge per stored key, in bytes.
const entryOverhead = 64

func entryBytes(key string, value any) uint64 {
	text, _ := value.(string)
	return entryOverhead + uint64(len(key)) + uint64(len(text))
}

// CanSetString checks the budget before a string write is recorded. It can
// reclaim expired keys. The caller must serialize this check with the write.
func (db *DB) CanSetString(key, value string, limit uint64, now time.Time) bool {
	db.mu.Lock()
	defer db.mu.Unlock()

	var previous uint64
	if entry := db.data[key]; entry != nil {
		if expired(entry, now) {
			db.deleteLocked(key, entry)
		} else {
			previous = entry.bytes
		}
	}
	size := entryBytes(key, value)
	if size <= previous {
		// A recovered dataset may already exceed a newly lowered budget.
		return true
	}
	if size > limit {
		return false
	}
	for db.usedBytes-previous > limit-size {
		if !db.expireNextLocked(now) {
			return false
		}
	}
	return true
}
