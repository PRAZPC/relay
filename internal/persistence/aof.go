package persistence

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"sync"
)

const (
	// Magic bytes identifying a Relay AOF record
	Magic = "RELA"
	// Current AOF version
	AOFVersion = 1
)

// Record represents an AOF mutation record.
type Record struct {
	Magic      [4]byte
	Version    byte
	Sequence   uint64
	PayloadLen uint32
	CRC32      uint32
	Payload    []byte
}

// AOF handles the append-only file persistence.
type AOF struct {
	mu            sync.Mutex
	file          *os.File
	path          string
	sequence      uint64
	maxRecordSize uint32
}

// NewAOF creates a new AOF handler.
func NewAOF(path string) (*AOF, error) {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("creating AOF directory: %w", err)
	}

	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("opening AOF file: %w", err)
	}

	return &AOF{
		file:          file,
		path:          path,
		sequence:      0,
		maxRecordSize: 1024 * 1024, // 1 MB max record
	}, nil
}

// Append writes a mutation record to the AOF.
func (a *AOF) Append(payload []byte) (uint64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.sequence++

	record := Record{
		Magic:      [4]byte{'R', 'E', 'L', 'A'},
		Version:    AOFVersion,
		Sequence:   a.sequence,
		PayloadLen: uint32(len(payload)),
		Payload:    payload,
	}

	// Calculate CRC32 of sequence + payload
	checksum := crc32.NewIEEE()
	binary.Write(checksum, binary.BigEndian, a.sequence)
	checksum.Write(payload)
	record.CRC32 = checksum.Sum32()

	// Write record
	if err := binary.Write(a.file, binary.BigEndian, record.Magic); err != nil {
		return 0, fmt.Errorf("writing magic: %w", err)
	}
	if err := binary.Write(a.file, binary.BigEndian, record.Version); err != nil {
		return 0, fmt.Errorf("writing version: %w", err)
	}
	if err := binary.Write(a.file, binary.BigEndian, record.Sequence); err != nil {
		return 0, fmt.Errorf("writing sequence: %w", err)
	}
	if err := binary.Write(a.file, binary.BigEndian, record.PayloadLen); err != nil {
		return 0, fmt.Errorf("writing payload length: %w", err)
	}
	if err := binary.Write(a.file, binary.BigEndian, record.CRC32); err != nil {
		return 0, fmt.Errorf("writing checksum: %w", err)
	}
	if _, err := a.file.Write(payload); err != nil {
		return 0, fmt.Errorf("writing payload: %w", err)
	}

	// Flush after each write (fsync mode: always)
	if err := a.file.Sync(); err != nil {
		return 0, fmt.Errorf("syncing: %w", err)
	}

	return a.sequence, nil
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
