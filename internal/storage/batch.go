package storage

type batchJournal struct {
	entries        map[string]*Entry
	changed        map[*watchRevision]struct{}
	usedBytes      uint64
	accessSequence uint64
}

// BeginBatch records the original state of touched entries. The caller must
// exclude other database operations until FinishBatch returns.
func (db *DB) BeginBatch() {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.batch = &batchJournal{
		entries: make(map[string]*Entry), changed: make(map[*watchRevision]struct{}),
		usedBytes: db.usedBytes, accessSequence: db.accessSequence,
	}
}

func (db *DB) saveEntryLocked(key string, entry *Entry) {
	if db.batch == nil {
		return
	}
	if _, saved := db.batch.entries[key]; saved {
		return
	}
	if entry == nil {
		db.batch.entries[key] = nil
		return
	}
	// Engine writes replace collection values with detached copies.
	before := *entry
	before.expiry = nil
	db.batch.entries[key] = &before
}

// FinishBatch either publishes watch invalidations or restores the before images.
func (db *DB) FinishBatch(commit bool) {
	db.mu.Lock()
	defer db.mu.Unlock()
	batch := db.batch
	db.batch = nil
	if commit {
		for revision := range batch.changed {
			revision.version++
		}
		return
	}
	for key, before := range batch.entries {
		if current := db.data[key]; current != nil {
			db.setDeadlineLocked(key, current, 0)
		}
		if before == nil {
			delete(db.data, key)
			continue
		}
		db.data[key] = before
		db.setDeadlineLocked(key, before, before.ExpiresAt)
	}
	db.usedBytes = batch.usedBytes
	db.accessSequence = batch.accessSequence
}
