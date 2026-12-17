package engine

import "github.com/PRAZPC/relay/internal/persistence"

// ReplicationCursor identifies a mutation boundary in the primary AOF.
type ReplicationCursor = persistence.Cursor

// ExportReplication sends either new log records or a fresh checkpoint and its
// matching log position. The engine lock keeps the checkpoint and cursor aligned.
func (e *Engine) ExportReplication(
	cursor ReplicationCursor,
	begin func(full bool, position ReplicationCursor) error,
	emit func(payload []byte, offset int64) error,
) error {
	e.mu.RLock()
	defer e.mu.RUnlock()
	var position ReplicationCursor
	if e.aof != nil {
		handled, err := e.aof.ReadTail(cursor, func() error { return begin(false, cursor) }, emit)
		if handled || err != nil {
			return err
		}
		position = e.aof.Position()
	}
	if err := begin(true, position); err != nil {
		return err
	}
	return e.writeCheckpoint(func(record []byte) error {
		return emit(record, 0)
	})
}

// ApplyReplicatedMutation applies one complete primary mutation. Its caller
// tracks the cursor and runs no write commands on this engine.
func (e *Engine) ApplyReplicatedMutation(payload []byte) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.replayMutation(payload)
}
