package persistence

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"sync"
)

const (
	// Magic bytes identifying a Relay AOF record
	Magic = "RELA"
	// Current AOF version
	AOFVersion = 2
	headerSize = 25
)

// AOF handles the append-only file persistence.
type AOF struct {
	mu            sync.Mutex
	file          *os.File
	path          string
	sequence      uint64
	offset        int64
	maxRecordSize int
	writeErr      error
}

// OpenAOF locks the log and replays its records before allowing appends.
func OpenAOF(path string, maxRecordSize int, apply func([]byte) error) (*AOF, error) {
	if maxRecordSize <= 0 || uint64(maxRecordSize) > math.MaxUint32 {
		return nil, fmt.Errorf("invalid AOF record size limit %d", maxRecordSize)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, fmt.Errorf("creating AOF directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, fmt.Errorf("opening AOF file: %w", err)
	}
	if err := lockFile(file); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("locking AOF %q: %w", path, err)
	}
	aof := &AOF{file: file, path: path, maxRecordSize: maxRecordSize}
	if err := aof.replay(apply); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("recovering AOF %q at byte %d: %w", path, aof.offset, err)
	}
	return aof, nil
}

func (a *AOF) replay(apply func([]byte) error) error {
	info, err := a.file.Stat()
	if err != nil {
		return err
	}
	var header [headerSize]byte
	for a.offset < info.Size() {
		if info.Size()-a.offset < headerSize {
			return a.trimTail()
		}
		if _, err := a.file.ReadAt(header[:], a.offset); err != nil {
			return err
		}
		if string(header[:4]) != Magic || header[4] != AOFVersion {
			return errors.New("invalid record magic or version")
		}
		if crc32.ChecksumIEEE(header[:17]) != binary.BigEndian.Uint32(header[17:21]) {
			return errors.New("record header checksum mismatch")
		}
		sequence := binary.BigEndian.Uint64(header[5:13])
		if sequence == 0 || sequence != a.sequence+1 {
			return fmt.Errorf("unexpected record sequence %d after %d", sequence, a.sequence)
		}
		length := int64(binary.BigEndian.Uint32(header[13:17]))
		if length == 0 || length > int64(a.maxRecordSize) {
			return fmt.Errorf("invalid record length %d", length)
		}
		payloadOffset := a.offset + headerSize
		if length > info.Size()-payloadOffset {
			return a.trimTail()
		}
		payload := make([]byte, length)
		if _, err := a.file.ReadAt(payload, payloadOffset); err != nil {
			return err
		}
		if crc32.ChecksumIEEE(payload) != binary.BigEndian.Uint32(header[21:25]) {
			return errors.New("record payload checksum mismatch")
		}
		if err := apply(payload); err != nil {
			return fmt.Errorf("applying record %d: %w", sequence, err)
		}
		a.sequence = sequence
		a.offset = payloadOffset + length
	}
	return nil
}

func (a *AOF) trimTail() error {
	if err := a.file.Truncate(a.offset); err != nil {
		return fmt.Errorf("truncating incomplete record: %w", err)
	}
	return a.file.Sync()
}

// Append syncs a complete mutation record before returning its sequence.
func (a *AOF) Append(payload []byte) (uint64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.writeErr != nil {
		return 0, a.writeErr
	}
	if len(payload) == 0 || len(payload) > a.maxRecordSize {
		return 0, fmt.Errorf("invalid record length %d", len(payload))
	}
	sequence := a.sequence + 1
	if sequence == 0 {
		return 0, errors.New("AOF sequence exhausted")
	}
	var header [headerSize]byte
	copy(header[:4], Magic)
	header[4] = AOFVersion
	binary.BigEndian.PutUint64(header[5:13], sequence)
	binary.BigEndian.PutUint32(header[13:17], uint32(len(payload)))
	binary.BigEndian.PutUint32(header[17:21], crc32.ChecksumIEEE(header[:17]))
	binary.BigEndian.PutUint32(header[21:25], crc32.ChecksumIEEE(payload))
	if err := a.writeRecord(header[:], payload); err != nil {
		a.writeErr = fmt.Errorf("AOF writes disabled until restart: %w", errors.Join(err, a.trimTail()))
		slog.Error("AOF write failed", "path", a.path, "error", a.writeErr)
		return 0, a.writeErr
	}

	a.sequence = sequence
	a.offset += headerSize + int64(len(payload))
	return sequence, nil
}

func (a *AOF) writeRecord(header, payload []byte) error {
	if _, err := a.file.WriteAt(header, a.offset); err != nil {
		return fmt.Errorf("writing record header: %w", err)
	}
	if _, err := a.file.WriteAt(payload, a.offset+headerSize); err != nil {
		return fmt.Errorf("writing record payload: %w", err)
	}
	if err := a.file.Sync(); err != nil {
		return fmt.Errorf("syncing record: %w", err)
	}
	return nil
}

// GetSequence returns the current sequence number.
func (a *AOF) GetSequence() uint64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sequence
}

// Close closes the AOF file.
func (a *AOF) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.file != nil {
		return a.file.Close()
	}
	return nil
}

// Path returns the AOF file path.
func (a *AOF) Path() string {
	return a.path
}

// Snapshot represents a database snapshot.
type Snapshot struct {
	Magic     [4]byte
	Version   byte
	Sequence  uint64
	Timestamp int64
	KeyCount  int
	Keys      []string
	Values    []byte // JSON-encoded key-value pairs
	CRC32     uint32
}

// Writer handles snapshot creation.
type Writer struct {
	aof *AOF
}

// NewWriter creates a new snapshot writer.
func NewWriter(aof *AOF) *Writer {
	return &Writer{aof: aof}
}

// WriteSnapshot creates a snapshot file atomically.
func (w *Writer) WriteSnapshot(data []byte, lastSequence uint64) error {
	w.aof.mu.Lock()
	defer w.aof.mu.Unlock()

	// Write to temp file
	tmpPath := w.aof.path + ".tmp"

	// Create temp file with proper permissions
	tmpFile, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}

	// Create snapshot record
	snap := Snapshot{
		Magic:     [4]byte{'R', 'E', 'L', 'A'},
		Version:   AOFVersion + 10, // Use different version for snapshots
		Sequence:  lastSequence,
		Timestamp: 0, // Will be set below
		KeyCount:  0,
		Values:    data,
	}

	// Write snapshot header
	if err := binary.Write(tmpFile, binary.BigEndian, snap.Magic); err != nil {
		tmpFile.Close()
		os.Remove(tmpPath)
		return err
	}

	// Write as JSON for simplicity in snapshot format
	enc := json.NewEncoder(tmpFile)
	snap.Version = 2
	snap.Timestamp = 0

	if err := enc.Encode(snap); err != nil {
		tmpFile.Close()
		os.Remove(tmpPath)
		return err
	}

	if err := tmpFile.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}

	// Sync temp file
	if err := w.aof.file.Sync(); err != nil {
		os.Remove(tmpPath)
		return err
	}

	// Atomic rename
	if err := os.Rename(tmpPath, w.aof.path+".snap"); err != nil {
		return fmt.Errorf("renaming snapshot: %w", err)
	}

	return nil
}
