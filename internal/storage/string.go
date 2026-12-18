package storage

import (
	"errors"
	"math"
	"strconv"
	"time"
)

// StringCmds provides string commands for the storage engine.
type StringCmds struct {
	db *DB
}

// NewStringCmds creates a new StringCmds instance.
func NewStringCmds(db *DB) *StringCmds {
	return &StringCmds{db: db}
}

// Set stores a string value. NX and XX options can be passed as flags.
func (s *StringCmds) Set(key, value string, nx, xx bool) (bool, error) {
	// Check XX constraint
	if xx {
		_, exists, _ := s.db.Get(key)
		if !exists {
			return false, nil
		}
	}

	// Check NX constraint
	if nx {
		_, exists, _ := s.db.Get(key)
		if exists {
			return false, nil
		}
	}

	s.db.Set(key, Value{Type: TypeString, Data: value})
	return true, nil
}

// Get retrieves a string value.
func (s *StringCmds) Get(key string) (string, bool, error) {
	val, exists, err := s.db.Get(key)
	if err != nil {
		return "", false, err
	}
	if !exists {
		return "", false, nil
	}

	str, ok := val.Data.(string)
	if !ok {
		return "", false, ErrWrongType
	}
	return str, true, nil
}

// ReadForWrite reads the current string without affecting eviction priority.
// The caller serializes preparation with the subsequent write.
func (s *StringCmds) ReadForWrite(key string, now time.Time) (string, int64, bool, error) {
	s.db.mu.RLock()
	defer s.db.mu.RUnlock()
	entry := s.db.data[key]
	if entry == nil || expired(entry, now) {
		return "", 0, false, nil
	}
	value, ok := entry.Value.Data.(string)
	if !ok {
		return "", 0, true, ErrWrongType
	}
	return value, entry.ExpiresAt, true, nil
}

// Delete removes a key.
func (s *StringCmds) Delete(key string) bool {
	return s.db.Delete(key)
}

// Exists checks if a key exists.
func (s *StringCmds) Exists(key string) bool {
	return s.db.Exists(key)
}

// Type returns the type of a key.
func (s *StringCmds) Type(key string) string {
	return s.db.Type(key)
}

// Incr increments an integer value and returns the new value.
func (s *StringCmds) Incr(key string) (int64, error) {
	return s.changeInteger(key, 1)
}

// Decr decrements an integer value and returns the new value.
func (s *StringCmds) Decr(key string) (int64, error) {
	return s.changeInteger(key, -1)
}

func (s *StringCmds) changeInteger(key string, step int64) (int64, error) {
	value, exists, err := s.Get(key)
	if err != nil {
		return 0, err
	}
	if !exists {
		value = "0"
	}
	newVal, err := StepInteger(value, step)
	if err != nil {
		return 0, err
	}
	s.db.Set(key, Value{Type: TypeString, Data: strconv.FormatInt(newVal, 10)})
	return newVal, nil
}

// StepInteger parses a decimal string and increments or decrements it by one.
func StepInteger(value string, step int64) (int64, error) {
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil || (step == 1 && n == math.MaxInt64) || (step == -1 && n == math.MinInt64) {
		return 0, errors.New("value is not an integer or out of range")
	}
	return n + step, nil
}

// Append appends a value to a string.
func (s *StringCmds) Append(key, value string) (int, error) {
	val, exists, _ := s.db.Get(key)
	var current string

	if exists {
		str, ok := val.Data.(string)
		if !ok {
			return 0, ErrWrongType
		}
		current = str
	}

	newVal := current + value
	s.db.Set(key, Value{Type: TypeString, Data: newVal})
	return len(newVal), nil
}

// StrLen returns the length of a string value.
func (s *StringCmds) StrLen(key string) (int, bool, error) {
	val, exists, err := s.db.Get(key)
	if err != nil {
		return 0, false, err
	}
	if !exists {
		return 0, false, nil
	}

	str, ok := val.Data.(string)
	if !ok {
		return 0, false, ErrWrongType
	}
	return len(str), true, nil
}

// MSet sets multiple key-value pairs atomically within a slot.
func (s *StringCmds) MSet(kv map[string]string) error {
	for k, v := range kv {
		s.db.Set(k, Value{Type: TypeString, Data: v})
	}
	return nil
}

// MGet gets multiple string values.
func (s *StringCmds) MGet(keys []string) (map[string]string, error) {
	result := make(map[string]string)
	for _, k := range keys {
		val, exists, err := s.db.Get(k)
		if err != nil {
			return nil, err
		}
		if exists {
			str, ok := val.Data.(string)
			if ok {
				result[k] = str
			}
		}
	}
	return result, nil
}

// StrLenAll returns lengths of multiple strings.
func (s *StringCmds) StrLenAll(keys []string) (map[string]int, error) {
	result := make(map[string]int)
	for _, k := range keys {
		len, exists, err := s.StrLen(k)
		if err != nil {
			return nil, err
		}
		if exists {
			result[k] = len
		}
	}
	return result, nil
}
