package persistence

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func openLocked(path string, flags int) (*os.File, error) {
	file, err := os.OpenFile(path, flags, 0600)
	if err != nil {
		return nil, err
	}
	if err := lockFile(file); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("locking %q: %w", path, err)
	}
	return file, nil
}

// BytesSinceRewrite returns the number of log bytes accumulated since rewrite.
func (a *AOF) BytesSinceRewrite() uint64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return uint64(a.offset - a.rewriteOffset)
}

// Rewrite streams checkpoint records to a replacement log in the same
// directory. The caller serializes checkpoint generation with live mutations.
func (a *AOF) Rewrite(checkpoint func(appendRecord func([]byte) error) error) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.writeErr != nil {
		return a.writeErr
	}
	if a.lock == nil {
		return os.ErrClosed
	}
	generation, err := newGeneration()
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(a.path), ".relay-rewrite-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	var sequence uint64
	var offset int64
	if err := checkpoint(func(payload []byte) error {
		if len(payload) == 0 || len(payload) > a.maxRecordSize {
			return fmt.Errorf("invalid checkpoint record length %d", len(payload))
		}
		sequence++
		header := recordHeader(sequence, payload)
		if _, err := tmp.Write(header[:]); err != nil {
			return err
		}
		if _, err := tmp.Write(payload); err != nil {
			return err
		}
		offset += headerSize + int64(len(payload))
		return nil
	}); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	// Keep the separate lock held while changing file handles. Windows
	// requires the previous handle to be closed before replacement.
	closeErr := a.file.Close()
	var replaceErr error
	if closeErr == nil {
		var replaced bool
		replaced, replaceErr = replaceLog(tmp.Name(), a.path)
		if replaced {
			a.sequence, a.offset, a.rewriteOffset = sequence, offset, offset
			a.generation = generation
			if replaceErr != nil {
				a.writeErr = fmt.Errorf("cannot confirm log replacement durability: %w", replaceErr)
			}
		}
	}
	a.file, err = openLocked(a.path, os.O_RDWR)
	if err != nil {
		a.writeErr = fmt.Errorf("cannot reopen append-only log: %w", err)
	}
	return errors.Join(closeErr, replaceErr, err)
}
