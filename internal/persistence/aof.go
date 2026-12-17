package persistence

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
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
	lock          *os.File
	rewriteOffset int64
	path          string
	sequence      uint64
	offset        int64
	maxRecordSize int
	writeErr      error
	generation    string
}

// OpenAOF locks the log and replays its records before allowing appends.
func OpenAOF(path string, maxRecordSize int, apply func([]byte) error) (*AOF, error) {
	return OpenAOFChecked(path, maxRecordSize, apply, func() error { return nil })
}

// OpenAOFChecked also validates replay state before repairing an incomplete tail.
func OpenAOFChecked(path string, maxRecordSize int, apply func([]byte) error, finish func() error) (*AOF, error) {
	if maxRecordSize <= 0 || uint64(maxRecordSize) > math.MaxUint32 {
		return nil, fmt.Errorf("invalid AOF record size limit %d", maxRecordSize)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, fmt.Errorf("creating AOF directory: %w", err)
	}
	generation, err := newGeneration()
	if err != nil {
		return nil, err
	}
	lock, err := openLocked(path+".lock", os.O_CREATE|os.O_RDWR)
	if err != nil {
		return nil, err
	}
	file, err := openLocked(path, os.O_CREATE|os.O_RDWR)
	if err != nil {
		_ = lock.Close()
		return nil, err
	}
	aof := &AOF{file: file, lock: lock, path: path, maxRecordSize: maxRecordSize, generation: generation}
	if err := aof.replay(apply, finish); err != nil {
		_ = aof.Close()
		return nil, fmt.Errorf("recovering AOF %q at byte %d: %w", path, aof.offset, err)
	}
	return aof, nil
}

func (a *AOF) replay(apply func([]byte) error, finish func() error) error {
	info, err := a.file.Stat()
	if err != nil {
		return err
	}
	var header [headerSize]byte
	for a.offset < info.Size() {
		if info.Size()-a.offset < headerSize {
			break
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
			break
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
	if err := finish(); err != nil {
		return err
	}
	if a.offset < info.Size() {
		return a.trimTail()
	}
	return nil
}

func newGeneration() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", fmt.Errorf("generate AOF identity: %w", err)
	}
	return hex.EncodeToString(id[:]), nil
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
	header := recordHeader(sequence, payload)
	if err := a.writeRecord(header[:], payload); err != nil {
		a.writeErr = fmt.Errorf("AOF writes disabled until restart: %w", errors.Join(err, a.trimTail()))
		slog.Error("AOF write failed", "path", a.path, "error", a.writeErr)
		return 0, a.writeErr
	}

	a.sequence = sequence
	a.offset += headerSize + int64(len(payload))
	return sequence, nil
}

func recordHeader(sequence uint64, payload []byte) [headerSize]byte {
	var header [headerSize]byte
	copy(header[:4], Magic)
	header[4] = AOFVersion
	binary.BigEndian.PutUint64(header[5:13], sequence)
	binary.BigEndian.PutUint32(header[13:17], uint32(len(payload)))
	binary.BigEndian.PutUint32(header[17:21], crc32.ChecksumIEEE(header[:17]))
	binary.BigEndian.PutUint32(header[21:25], crc32.ChecksumIEEE(payload))
	return header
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
	if a.lock == nil {
		return nil
	}
	var err error
	if a.file != nil {
		err = a.file.Close()
	}
	err = errors.Join(err, a.lock.Close())
	a.lock = nil
	return err
}

// Path returns the AOF file path.
func (a *AOF) Path() string {
	return a.path
}
