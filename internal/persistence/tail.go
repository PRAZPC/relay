package persistence

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
)

// Cursor identifies a position in one primary log generation.
type Cursor struct {
	Generation string
	Offset     int64
}

func (a *AOF) Position() Cursor {
	a.mu.Lock()
	defer a.mu.Unlock()
	return Cursor{Generation: a.generation, Offset: a.offset}
}

// ReadTail emits complete records in order. It returns false for an expired
// cursor. Large records are sent intact even when they exceed the batch target.
func (a *AOF) ReadTail(cursor Cursor, begin func() error, emit func([]byte, int64) error) (bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if cursor.Generation != a.generation || cursor.Offset < a.rewriteOffset || cursor.Offset > a.offset {
		return false, nil
	}
	if a.file == nil || a.lock == nil {
		return false, errors.New("AOF is unavailable")
	}
	if err := begin(); err != nil {
		return true, err
	}
	const targetBytes = 8 * 1024 * 1024
	for offset := cursor.Offset; offset < a.offset && offset-cursor.Offset < targetBytes; {
		var header [headerSize]byte
		if _, err := a.file.ReadAt(header[:], offset); err != nil {
			return true, err
		}
		if string(header[:4]) != Magic || header[4] != AOFVersion ||
			crc32.ChecksumIEEE(header[:17]) != binary.BigEndian.Uint32(header[17:21]) {
			return true, errors.New("invalid replication record header")
		}
		length := int64(binary.BigEndian.Uint32(header[13:17]))
		offset += headerSize
		if length == 0 || length > int64(a.maxRecordSize) || length > a.offset-offset {
			return true, errors.New("invalid replication record size")
		}
		payload := make([]byte, length)
		if _, err := a.file.ReadAt(payload, offset); err != nil {
			return true, err
		}
		if crc32.ChecksumIEEE(payload) != binary.BigEndian.Uint32(header[21:25]) {
			return true, errors.New("invalid replication record checksum")
		}
		offset += length
		if err := emit(payload, offset); err != nil {
			return true, err
		}
	}
	return true, nil
}
