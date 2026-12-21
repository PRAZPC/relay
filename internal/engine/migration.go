package engine

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"sort"
	"time"

	"github.com/PRAZPC/relay/internal/cluster"
	"github.com/PRAZPC/relay/internal/storage"
)

const migrationRecordTag byte = 8

// MigrateSlot moves the live keys of one slot between two offline AOFs.
// An error can leave progress on disk. Keep both nodes stopped and retry
// with the same paths before changing the routing configuration.
func MigrateSlot(sourcePath, destinationPath string, slot uint16) (moved int, err error) {
	if slot >= cluster.NumSlots {
		return 0, errors.New("slot is outside the cluster slot range")
	}
	sourceInfo, err := os.Stat(sourcePath)
	if err != nil {
		return 0, fmt.Errorf("stat source AOF: %w", err)
	}
	destinationInfo, err := os.Stat(destinationPath)
	if err != nil {
		return 0, fmt.Errorf("stat destination AOF: %w", err)
	}
	if !sourceInfo.Mode().IsRegular() || !destinationInfo.Mode().IsRegular() || os.SameFile(sourceInfo, destinationInfo) {
		return 0, errors.New("migration requires two distinct regular AOF files")
	}
	source, err := OpenEngine(sourcePath)
	if err != nil {
		return 0, fmt.Errorf("open source AOF: %w", err)
	}
	defer func() { err = errors.Join(err, source.Close()) }()
	destination, err := OpenEngine(destinationPath)
	if err != nil {
		return 0, fmt.Errorf("open destination AOF: %w", err)
	}
	defer func() { err = errors.Join(err, destination.Close()) }()
	return source.moveSlot(destination, slot)
}

// Both engines are private to the offline process while AOF locks are held.
func (e *Engine) moveSlot(destination *Engine, slot uint16) (int, error) {
	now := time.Now()
	sources, err := e.slotEntries(slot, now)
	if err != nil {
		return 0, err
	}
	destinations, err := destination.slotEntries(slot, now)
	if err != nil {
		return 0, err
	}
	keys := make([]string, 0, len(sources))
	for key, source := range sources {
		if target, exists := destinations[key]; exists && !sameMigratedValue(source, target) {
			return 0, fmt.Errorf("destination has a different live value or expiration for key %q", key)
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for i, key := range keys {
		if _, exists := destinations[key]; !exists {
			if err := destination.writeMigratedEntry(sources[key]); err != nil {
				return i, fmt.Errorf("save destination key %q: %w", key, err)
			}
		}
		// Both logs sync their appends. A crash between the calls can leave two
		// identical values, which the next attempt verifies before deleting.
		if err := e.logMutation("DEL", []string{key}); err != nil {
			return i, fmt.Errorf("remove source key %q: %w", key, err)
		}
		e.db.Delete(key)
	}
	return len(keys), nil
}

func (e *Engine) slotEntries(slot uint16, now time.Time) (map[string]storage.SnapshotEntry, error) {
	entries := make(map[string]storage.SnapshotEntry)
	err := e.db.Snapshot(now, func(row storage.SnapshotEntry) error {
		if cluster.HashSlot(row.Key) == slot {
			entries[row.Key] = row
		}
		return nil
	})
	return entries, err
}

func sameMigratedValue(a, b storage.SnapshotEntry) bool {
	a.Version, a.LastUsed, a.Accesses = 0, 0, 0
	b.Version, b.LastUsed, b.Accesses = 0, 0, 0
	return reflect.DeepEqual(a, b)
}

func (e *Engine) writeMigratedEntry(row storage.SnapshotEntry) error {
	var payload bytes.Buffer
	_ = payload.WriteByte(migrationRecordTag)
	if err := gob.NewEncoder(&payload).Encode(row); err != nil {
		return err
	}
	if payload.Len() > maxAOFRecordBytes {
		return errors.New("key exceeds migration record limit")
	}
	if err := e.appendMutation(payload.Bytes()); err != nil {
		return err
	}
	return e.db.InstallMigratedEntry(row)
}

func (e *Engine) replayMigratedEntry(payload []byte) error {
	decoder := gob.NewDecoder(bytes.NewReader(payload))
	var row storage.SnapshotEntry
	if err := decoder.Decode(&row); err != nil {
		return err
	}
	if err := decoder.Decode(&row); err != io.EOF {
		return errors.New("unexpected data after migrated entry")
	}
	return e.db.InstallMigratedEntry(row)
}
