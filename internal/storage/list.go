package storage

import (
	"errors"
	"slices"
)

// Pop removes up to count items and returns them in removal order.
func (l *ListCmds) Pop(key string, count int, fromRight bool) ([]string, error) {
	value, exists, err := l.db.Get(key)
	if err != nil || !exists {
		return nil, err
	}
	list, ok := value.Data.([]string)
	if !ok {
		return nil, ErrWrongType
	}
	count = min(count, len(list))
	if count <= 0 {
		return nil, nil
	}
	var removed, remaining []string
	if fromRight {
		split := len(list) - count
		removed = slices.Clone(list[split:])
		slices.Reverse(removed)
		remaining = list[:split]
	} else {
		removed = list[:count]
		remaining = list[count:]
	}
	if len(remaining) == 0 {
		l.db.Delete(key)
	} else {
		l.db.SetKeepingExpiration(key, Value{Type: TypeList, Data: slices.Clone(remaining)})
	}
	return removed, nil
}

// ListCmds provides list commands for the storage engine.
type ListCmds struct {
	db *DB
}

// NewListCmds creates a new ListCmds instance.
func NewListCmds(db *DB) *ListCmds {
	return &ListCmds{db: db}
}

// LPush pushes values to the head of a list.
func (l *ListCmds) LPush(key string, values []string) (int, error) {
	_, exists, _ := l.db.Get(key)
	var list []string

	if exists {
		val, _, _ := l.db.Get(key)
		l, ok := val.Data.([]string)
		if !ok {
			return 0, ErrWrongType
		}
		list = l
	} else {
		list = make([]string, 0)
	}

	// Prepend values
	newList := make([]string, 0, len(values)+len(list))
	for i := len(values) - 1; i >= 0; i-- {
		newList = append(newList, values[i])
	}
	newList = append(newList, list...)

	l.db.Set(key, Value{Type: TypeList, Data: newList})
	return len(newList), nil
}

// RPush pushes values to the tail of a list.
func (l *ListCmds) RPush(key string, values []string) (int, error) {
	_, exists, _ := l.db.Get(key)
	var list []string

	if exists {
		val, _, _ := l.db.Get(key)
		l, ok := val.Data.([]string)
		if !ok {
			return 0, ErrWrongType
		}
		list = l
	} else {
		list = make([]string, 0)
	}

	list = append(list, values...)

	l.db.Set(key, Value{Type: TypeList, Data: list})
	return len(list), nil
}

// LPop removes and returns the first element of a list.
func (l *ListCmds) LPop(key string) (string, bool, error) {
	val, exists, err := l.db.Get(key)
	if err != nil {
		return "", false, err
	}
	if !exists {
		return "", false, nil
	}

	list, ok := val.Data.([]string)
	if !ok {
		return "", false, ErrWrongType
	}

	if len(list) == 0 {
		return "", false, nil
	}

	elem := list[0]
	list = list[1:]

	if len(list) == 0 {
		l.db.Delete(key)
	} else {
		l.db.Set(key, Value{Type: TypeList, Data: list})
	}

	return elem, true, nil
}

// RPop removes and returns the last element of a list.
func (l *ListCmds) RPop(key string) (string, bool, error) {
	val, exists, err := l.db.Get(key)
	if err != nil {
		return "", false, err
	}
	if !exists {
		return "", false, nil
	}

	list, ok := val.Data.([]string)
	if !ok {
		return "", false, ErrWrongType
	}

	if len(list) == 0 {
		return "", false, nil
	}

	idx := len(list) - 1
	elem := list[idx]
	list = list[:idx]

	if len(list) == 0 {
		l.db.Delete(key)
	} else {
		l.db.Set(key, Value{Type: TypeList, Data: list})
	}

	return elem, true, nil
}

// LRange returns a range of elements from a list.
func (l *ListCmds) LRange(key string, start, stop int) ([]string, error) {
	val, exists, err := l.db.Get(key)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, nil
	}

	list, ok := val.Data.([]string)
	if !ok {
		return nil, ErrWrongType
	}

	n := len(list)

	// Handle negative indices
	if start < 0 {
		start = n + start
	}
	if stop < 0 {
		stop = n + stop
	}

	// Clamp indices
	if start < 0 {
		start = 0
	}
	if stop >= n {
		stop = n - 1
	}

	// Handle empty range
	if start > stop || n == 0 {
		return nil, nil
	}

	return list[start : stop+1], nil
}

// LLen returns the length of a list.
func (l *ListCmds) LLen(key string) (int, bool, error) {
	val, exists, err := l.db.Get(key)
	if err != nil {
		return 0, false, err
	}
	if !exists {
		return 0, false, nil
	}

	list, ok := val.Data.([]string)
	if !ok {
		return 0, false, ErrWrongType
	}

	return len(list), true, nil
}

// LIndex returns the element at an index.
func (l *ListCmds) LIndex(key string, index int) (string, bool, error) {
	val, exists, err := l.db.Get(key)
	if err != nil {
		return "", false, err
	}
	if !exists {
		return "", false, nil
	}

	list, ok := val.Data.([]string)
	if !ok {
		return "", false, ErrWrongType
	}

	n := len(list)

	// Handle negative indices
	if index < 0 {
		index = n + index
	}

	if index < 0 || index >= n {
		return "", false, nil
	}

	return list[index], true, nil
}

// LRem removes elements equal to a value.
func (l *ListCmds) LRem(key string, count int, value string) (int, error) {
	val, exists, err := l.db.Get(key)
	if err != nil {
		return 0, err
	}
	if !exists {
		return 0, nil
	}

	list, ok := val.Data.([]string)
	if !ok {
		return 0, ErrWrongType
	}

	removed := 0
	if count == 0 {
		// Remove all occurrences
		newList := make([]string, 0, len(list))
		for _, elem := range list {
			if elem == value {
				removed++
			} else {
				newList = append(newList, elem)
			}
		}
		l.db.Set(key, Value{Type: TypeList, Data: newList})
		return removed, nil
	}

	if count > 0 {
		// Remove from head
		newList := make([]string, 0, len(list))
		for _, elem := range list {
			if elem == value && removed < count {
				removed++
				continue
			}
			newList = append(newList, elem)
		}
		l.db.Set(key, Value{Type: TypeList, Data: newList})
	} else {
		// Remove from tail (count is negative)
		newList := make([]string, 0, len(list))
		for i := len(list) - 1; i >= 0; i-- {
			elem := list[i]
			if elem == value && removed < -count {
				removed++
				continue
			}
			newList = append(newList, elem)
		}
		// Reverse the list
		for i, j := 0, len(newList)-1; i < j; i, j = i+1, j-1 {
			newList[i], newList[j] = newList[j], newList[i]
		}
		l.db.Set(key, Value{Type: TypeList, Data: newList})
	}

	return removed, nil
}

// LSet sets the value at an index.
func (l *ListCmds) LSet(key string, index int, value string) error {
	val, exists, err := l.db.Get(key)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("list key not found")
	}

	list, ok := val.Data.([]string)
	if !ok {
		return ErrWrongType
	}

	n := len(list)

	// Handle negative indices
	if index < 0 {
		index = n + index
	}

	if index < 0 || index >= n {
		return errors.New("index out of range")
	}

	list[index] = value
	l.db.Set(key, Value{Type: TypeList, Data: list})
	return nil
}

// LTrim trims a list to the specified range.
func (l *ListCmds) LTrim(key string, start, stop int) error {
	val, exists, err := l.db.Get(key)
	if err != nil {
		return err
	}
	if !exists {
		return nil // Trim on non-existent key is a no-op
	}

	list, ok := val.Data.([]string)
	if !ok {
		return ErrWrongType
	}

	n := len(list)

	// Handle negative indices
	if start < 0 {
		start = n + start
	}
	if stop < 0 {
		stop = n + stop
	}

	// Clamp indices
	if start < 0 {
		start = 0
	}
	if stop >= n {
		stop = n - 1
	}

	// Handle empty range
	if start > stop || n == 0 {
		l.db.Delete(key)
		return nil
	}

	newList := list[start : stop+1]
	l.db.Set(key, Value{Type: TypeList, Data: newList})
	return nil
}
