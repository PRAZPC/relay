package engine

import (
	"bytes"
	"context"
	"encoding/gob"
	"errors"
	"io"
	"log/slog"
	"time"

	"github.com/PRAZPC/relay/internal/storage"
)

const (
	snapshotStart         byte = 2
	snapshotChunk         byte = 3
	snapshotEntry         byte = 4
	snapshotEnd           byte = 5
	snapshotFormatVersion byte = 1
	snapshotChunkSize          = 1 << 20
)

func (e *Engine) compactCommand() error {
	if e.aof == nil {
		return errors.New("compaction requires AOF persistence")
	}
	if err := e.Compact(); err != nil {
		slog.Error("AOF compaction failed", "error", err)
		return errors.New("AOF compaction failed")
	}
	return nil
}

// Compact writes a checkpoint in place of the accumulated mutation history.
func (e *Engine) Compact() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.aof == nil {
		return errors.New("compaction requires AOF persistence")
	}
	return e.aof.Rewrite(e.writeCheckpoint)
}

// ExportCheckpoint streams a consistent image under the engine read lock.
func (e *Engine) ExportCheckpoint(appendRecord func([]byte) error) error {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.writeCheckpoint(appendRecord)
}

func (e *Engine) writeCheckpoint(appendRecord func([]byte) error) error {
	now := time.Now()
	if err := appendRecord([]byte{snapshotStart, snapshotFormatVersion}); err != nil {
		return err
	}
	if err := e.db.Snapshot(now, func(row storage.SnapshotEntry) error {
		var data bytes.Buffer
		if err := gob.NewEncoder(&data).Encode(row); err != nil {
			return err
		}
		for data.Len() > snapshotChunkSize {
			record := append([]byte{snapshotChunk}, data.Next(snapshotChunkSize)...)
			if err := appendRecord(record); err != nil {
				return err
			}
		}
		return appendRecord(append([]byte{snapshotEntry}, data.Bytes()...))
	}); err != nil {
		return err
	}
	return appendRecord([]byte{snapshotEnd})
}

// ImportCheckpoint builds a new database. A failed or incomplete transfer
// never changes an existing engine.
func ImportCheckpoint(next func() ([]byte, error)) (*Engine, error) {
	e := NewEngine()
	e.db.RetainExpired()
	var replay snapshotReplay
	for {
		payload, err := next()
		if err == io.EOF {
			if !replay.started || replay.active {
				return nil, errors.New("incomplete replication checkpoint")
			}
			return e, nil
		}
		if err != nil {
			return nil, err
		}
		if len(payload) == 0 || payload[0] < snapshotStart || payload[0] > snapshotEnd {
			return nil, errors.New("invalid replication checkpoint record")
		}
		if err := replay.apply(e, payload); err != nil {
			return nil, err
		}
	}
}

// RunCompaction periodically checks the interval and append-only log threshold.
func (e *Engine) RunCompaction(ctx context.Context, interval time.Duration, threshold uint64) {
	if e.aof == nil || (interval == 0 && threshold == 0) {
		return
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	lastAttempt := time.Now()
	var retryAt time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if time.Now().Before(retryAt) {
				continue
			}
			growth := e.aof.BytesSinceRewrite()
			if growth == 0 || !(threshold > 0 && growth >= threshold ||
				interval > 0 && time.Since(lastAttempt) >= interval) {
				continue
			}
			if err := e.Compact(); err != nil {
				slog.Error("AOF compaction failed", "error", err)
				retryAt = time.Now().Add(30 * time.Second)
			}
			lastAttempt = time.Now()
		}
	}
}

type snapshotReplay struct {
	started bool
	active  bool
	data    bytes.Buffer
}

func (s *snapshotReplay) apply(e *Engine, payload []byte) error {
	if len(payload) == 0 {
		return errors.New("empty AOF record")
	}
	switch payload[0] {
	case snapshotStart:
		if s.started || len(payload) != 2 || payload[1] != snapshotFormatVersion {
			return errors.New("invalid AOF checkpoint start")
		}
		s.started, s.active = true, true
		return nil
	case snapshotChunk, snapshotEntry:
		if !s.active || len(payload) < 2 || len(payload) > snapshotChunkSize+1 {
			return errors.New("invalid AOF checkpoint entry")
		}
		_, _ = s.data.Write(payload[1:])
		if payload[0] == snapshotChunk {
			return nil
		}
		decoder := gob.NewDecoder(&s.data)
		var row storage.SnapshotEntry
		if err := decoder.Decode(&row); err != nil {
			return err
		}
		if err := decoder.Decode(&row); err != io.EOF {
			return errors.New("unexpected data after checkpoint entry")
		}
		s.data = bytes.Buffer{}
		return e.db.RestoreSnapshot(row)
	case snapshotEnd:
		if !s.active || len(payload) != 1 || s.data.Len() != 0 {
			return errors.New("invalid AOF checkpoint end")
		}
		s.active = false
		return nil
	default:
		if s.active {
			return errors.New("mutation before AOF checkpoint end")
		}
		s.started = true
		return e.replayMutation(payload)
	}
}
