package storage

import "time"

type watchRevision struct {
	version uint64
	refs    int
}

// Watch tracks committed writes and expiration for one key until released.
type Watch struct {
	db       *DB
	key      string
	revision *watchRevision
	version  uint64
	present  bool
}

func (db *DB) Watch(key string) *Watch {
	db.mu.Lock()
	defer db.mu.Unlock()
	present := db.liveEntryLocked(key) != nil
	if db.watches == nil {
		db.watches = make(map[string]*watchRevision)
	}
	revision := db.watches[key]
	if revision == nil {
		revision = &watchRevision{}
		db.watches[key] = revision
	}
	revision.refs++
	return &Watch{db: db, key: key, revision: revision, version: revision.version, present: present}
}

func (w *Watch) Changed(now time.Time) bool {
	w.db.mu.RLock()
	defer w.db.mu.RUnlock()
	entry := w.db.data[w.key]
	present := entry != nil && !expired(entry, now)
	return w.version != w.revision.version || w.present != present
}

func (w *Watch) Release() {
	w.db.mu.Lock()
	defer w.db.mu.Unlock()
	w.revision.refs--
	if w.revision.refs == 0 {
		delete(w.db.watches, w.key)
	}
}

func (db *DB) invalidateWatchesLocked(key string) {
	revision := db.watches[key]
	if revision == nil {
		return
	}
	if db.batch != nil {
		db.batch.changed[revision] = struct{}{}
		return
	}
	revision.version++
}
