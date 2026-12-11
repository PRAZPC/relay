package storage

import (
	"sort"
)

// SetCmds provides set commands for the storage engine.
type SetCmds struct {
	db *DB
}

// NewSetCmds creates a new SetCmds instance.
func NewSetCmds(db *DB) *SetCmds {
	return &SetCmds{db: db}
}

// SAdd adds members to a set.
func (s *SetCmds) SAdd(key string, members []string) (int, error) {
	val, exists, _ := s.db.Get(key)
	var set map[string]struct{}

	if exists {
		set, _ = val.Data.(map[string]struct{})
		if set == nil {
			return 0, ErrWrongType
		}
	} else {
		set = make(map[string]struct{})
	}

	added := 0
	for _, m := range members {
		if _, alreadyExists := set[m]; !alreadyExists {
			set[m] = struct{}{}
			added++
		}
	}

	s.db.Set(key, Value{Type: TypeSet, Data: set})
	return added, nil
}

// SRem removes members from a set.
func (s *SetCmds) SRem(key string, members []string) (int, error) {
	val, exists, _ := s.db.Get(key)
	if !exists {
		return 0, nil
	}

	set, ok := val.Data.(map[string]struct{})
	if !ok {
		return 0, ErrWrongType
	}

	removed := 0
	for _, m := range members {
		if _, exists := set[m]; exists {
			delete(set, m)
			removed++
		}
	}

	s.db.Set(key, Value{Type: TypeSet, Data: set})
	return removed, nil
}

// SISMember checks if a member is a member of a set.
func (s *SetCmds) SISMember(key string, member string) (bool, error) {
	val, exists, err := s.db.Get(key)
	if err != nil {
		return false, err
	}
	if !exists {
		return false, nil
	}

	set, ok := val.Data.(map[string]struct{})
	if !ok {
		return false, ErrWrongType
	}

	_, exists = set[member]
	return exists, nil
}

// SMembers returns all members of a set.
func (s *SetCmds) SMembers(key string) ([]string, error) {
	val, exists, err := s.db.Get(key)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, nil
	}

	set, ok := val.Data.(map[string]struct{})
	if !ok {
		return nil, ErrWrongType
	}

	members := make([]string, 0, len(set))
	for m := range set {
		members = append(members, m)
	}

	// Sort for deterministic output
	sort.Strings(members)
	return members, nil
}

// SCard returns the cardinality of a set.
func (s *SetCmds) SCard(key string) (int, bool, error) {
	val, exists, err := s.db.Get(key)
	if err != nil {
		return 0, false, err
	}
	if !exists {
		return 0, false, nil
	}

	set, ok := val.Data.(map[string]struct{})
	if !ok {
		return 0, false, ErrWrongType
	}

	return len(set), true, nil
}

// SDiff returns the difference between sets.
func (s *SetCmds) SDiff(keys []string) ([]string, error) {
	if len(keys) == 0 {
		return nil, nil
	}

	// Get first set
	result, err := s.SMembers(keys[0])
	if err != nil {
		return nil, err
	}

	resultSet := make(map[string]struct{})
	for _, m := range result {
		resultSet[m] = struct{}{}
	}

	// Remove members from other sets
	for i := 1; i < len(keys); i++ {
		other, err := s.SMembers(keys[i])
		if err != nil {
			return nil, err
		}
		for _, m := range other {
			delete(resultSet, m)
		}
	}

	return sortKeys(resultSet), nil
}

// SUnion returns the union of sets.
func (s *SetCmds) SUnion(keys []string) ([]string, error) {
	resultSet := make(map[string]struct{})

	for _, key := range keys {
		members, err := s.SMembers(key)
		if err != nil {
			return nil, err
		}
		for _, m := range members {
			resultSet[m] = struct{}{}
		}
	}

	return sortKeys(resultSet), nil
}

// SInter returns the intersection of sets.
func (s *SetCmds) SInter(keys []string) ([]string, error) {
	if len(keys) == 0 {
		return nil, nil
	}

	// Get first set as the base
	result, err := s.SMembers(keys[0])
	if err != nil {
		return nil, err
	}

	resultSet := make(map[string]struct{})
	for _, m := range result {
		resultSet[m] = struct{}{}
	}

	// Intersect with other sets
	for i := 1; i < len(keys); i++ {
		other, err := s.SMembers(keys[i])
		if err != nil {
			return nil, err
		}
		otherSet := make(map[string]struct{})
		for _, m := range other {
			otherSet[m] = struct{}{}
		}

		// Remove members not in other set
		for m := range resultSet {
			if _, exists := otherSet[m]; !exists {
				delete(resultSet, m)
			}
		}
	}

	return sortKeys(resultSet), nil
}

func sortKeys(m map[string]struct{}) []string {
	result := make([]string, 0, len(m))
	for k := range m {
		result = append(result, k)
	}
	sort.Strings(result)
	return result
}
