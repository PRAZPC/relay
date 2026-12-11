package storage

// HashCmds provides hash commands for the storage engine.
type HashCmds struct {
	db *DB
}

// NewHashCmds creates a new HashCmds instance.
func NewHashCmds(db *DB) *HashCmds {
	return &HashCmds{db: db}
}

// HSet sets field-value pairs in a hash.
func (h *HashCmds) HSet(key string, fields []string) (int, error) {
	val, exists, _ := h.db.Get(key)
	var m map[string]string

	if exists {
		m, _ = val.Data.(map[string]string)
		if m == nil {
			return 0, ErrWrongType
		}
	} else {
		m = make(map[string]string)
	}

	added := 0
	for i := 0; i < len(fields); i += 2 {
		if i+1 < len(fields) {
			field := fields[i]
			value := fields[i+1]
			if _, exists := m[field]; !exists {
				added++
			}
			m[field] = value
		}
	}

	h.db.Set(key, Value{Type: TypeHash, Data: m})
	return added, nil
}

// HGet gets the value of a field in a hash.
func (h *HashCmds) HGet(key string, field string) (string, bool, error) {
	val, exists, err := h.db.Get(key)
	if err != nil {
		return "", false, err
	}
	if !exists {
		return "", false, nil
	}

	m, ok := val.Data.(map[string]string)
	if !ok {
		return "", false, ErrWrongType
	}

	v, exists := m[field]
	return v, exists, nil
}

// HMGet gets the values of multiple fields in a hash.
func (h *HashCmds) HMGet(key string, fields []string) (map[string]string, error) {
	val, exists, err := h.db.Get(key)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, nil
	}

	m, ok := val.Data.(map[string]string)
	if !ok {
		return nil, ErrWrongType
	}

	result := make(map[string]string)
	for _, f := range fields {
		if v, exists := m[f]; exists {
			result[f] = v
		}
	}
	return result, nil
}

// HGetAll returns all field-value pairs of a hash.
func (h *HashCmds) HGetAll(key string) (map[string]string, error) {
	val, exists, err := h.db.Get(key)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, nil
	}

	m, ok := val.Data.(map[string]string)
	if !ok {
		return nil, ErrWrongType
	}

	// Return a copy
	result := make(map[string]string, len(m))
	for k, v := range m {
		result[k] = v
	}
	return result, nil
}

// HDel removes fields from a hash.
func (h *HashCmds) HDel(key string, fields []string) (int, error) {
	val, exists, _ := h.db.Get(key)
	if !exists {
		return 0, nil
	}

	m, ok := val.Data.(map[string]string)
	if !ok {
		return 0, ErrWrongType
	}

	removed := 0
	for _, f := range fields {
		if _, exists := m[f]; exists {
			delete(m, f)
			removed++
		}
	}

	h.db.Set(key, Value{Type: TypeHash, Data: m})
	return removed, nil
}

// HExists checks if a field exists in a hash.
func (h *HashCmds) HExists(key string, field string) (bool, error) {
	val, exists, err := h.db.Get(key)
	if err != nil {
		return false, err
	}
	if !exists {
		return false, nil
	}

	m, ok := val.Data.(map[string]string)
	if !ok {
		return false, ErrWrongType
	}

	_, exists = m[field]
	return exists, nil
}

// HLen returns the number of fields in a hash.
func (h *HashCmds) HLen(key string) (int, bool, error) {
	val, exists, err := h.db.Get(key)
	if err != nil {
		return 0, false, err
	}
	if !exists {
		return 0, false, nil
	}

	m, ok := val.Data.(map[string]string)
	if !ok {
		return 0, false, ErrWrongType
	}

	return len(m), true, nil
}

// HKeys returns all field names in a hash.
func (h *HashCmds) HKeys(key string) ([]string, error) {
	val, exists, err := h.db.Get(key)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, nil
	}

	m, ok := val.Data.(map[string]string)
	if !ok {
		return nil, ErrWrongType
	}

	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys, nil
}

// HVals returns all values in a hash.
func (h *HashCmds) HVals(key string) ([]string, error) {
	val, exists, err := h.db.Get(key)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, nil
	}

	m, ok := val.Data.(map[string]string)
	if !ok {
		return nil, ErrWrongType
	}

	vals := make([]string, 0, len(m))
	for _, v := range m {
		vals = append(vals, v)
	}
	return vals, nil
}
