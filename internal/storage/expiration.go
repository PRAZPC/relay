package storage

import (
	"container/heap"
	"time"
)

// Expiration returns the absolute deadline (zero for persistent keys) and
// whether the key is live at now.
func (db *DB) Expiration(key string, now time.Time) (int64, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	entry, ok := db.data[key]
	if !ok || expired(entry, now) {
		return 0, false
	}
	return entry.ExpiresAt, true
}

// SetExpiration updates an existing entry's deadline. Callers either validate
// liveness before recording the mutation or apply a previously recorded write.
func (db *DB) SetExpiration(key string, at int64) bool {
	db.mu.Lock()
	defer db.mu.Unlock()
	entry, ok := db.data[key]
	if !ok {
		return false
	}
	db.saveEntryLocked(key, entry)
	db.invalidateWatchesLocked(key)
	db.setDeadlineLocked(key, entry, at)
	entry.Version++
	return true
}

// ExpireKeys removes up to limit expired entries in deadline order.
func (db *DB) ExpireKeys(now time.Time, limit int) {
	db.mu.Lock()
	defer db.mu.Unlock()
	for i := 0; i < limit; i++ {
		if !db.expireNextLocked(now) {
			return
		}
	}
}

func (db *DB) expireNextLocked(now time.Time) bool {
	if len(db.deadlines) == 0 || !expired(db.deadlines[0].entry, now) {
		return false
	}
	next := db.deadlines[0]
	db.deleteLocked(next.key, next.entry)
	return true
}

func (db *DB) deleteLocked(key string, entry *Entry) {
	db.saveEntryLocked(key, entry)
	db.invalidateWatchesLocked(key)
	db.setDeadlineLocked(key, entry, 0)
	delete(db.data, key)
	db.usedBytes -= entry.bytes
}

func (db *DB) setDeadlineLocked(key string, entry *Entry, at int64) {
	entry.ExpiresAt = at
	switch {
	case entry.expiry != nil && at == 0:
		heap.Remove(&db.deadlines, entry.expiry.index)
		entry.expiry = nil
	case entry.expiry != nil:
		heap.Fix(&db.deadlines, entry.expiry.index)
	case at != 0:
		entry.expiry = &deadline{key: key, entry: entry}
		heap.Push(&db.deadlines, entry.expiry)
	}
}

type deadline struct {
	key   string
	entry *Entry
	index int
}

type deadlineQueue []*deadline

func (q deadlineQueue) Len() int { return len(q) }

func (q deadlineQueue) Less(i, j int) bool {
	return q[i].entry.ExpiresAt < q[j].entry.ExpiresAt
}

func (q deadlineQueue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
	q[i].index, q[j].index = i, j
}

func (q *deadlineQueue) Push(value any) {
	item := value.(*deadline)
	item.index = len(*q)
	*q = append(*q, item)
}

func (q *deadlineQueue) Pop() any {
	last := len(*q) - 1
	item := (*q)[last]
	(*q)[last] = nil
	*q = (*q)[:last]
	return item
}
