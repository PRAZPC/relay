package storage

import (
	"sort"
)

// ZSetCmds provides sorted set commands for the storage engine.
type ZSetCmds struct {
	db *DB
}

// memberScore stores a member with its score.
type memberScore struct {
	member string
	score  float64
}

// NewZSetCmds creates a new ZSetCmds instance.
func NewZSetCmds(db *DB) *ZSetCmds {
	return &ZSetCmds{db: db}
}

// ZAdd adds members to a sorted set with scores.
func (z *ZSetCmds) ZAdd(key string, members []float64, memberNames []string) (int, error) {
	val, exists, _ := z.db.Get(key)
	var m map[string]float64

	if exists {
		m, _ = val.Data.(map[string]float64)
		if m == nil {
			return 0, ErrWrongType
		}
	} else {
		m = make(map[string]float64)
	}

	added := 0
	for i := 0; i < len(memberNames); i++ {
		name := memberNames[i]
		score := members[i]

		if _, exists := m[name]; !exists {
			added++
		}
		m[name] = score
	}

	z.db.Set(key, Value{Type: TypeSortedSet, Data: m})
	return added, nil
}

// ZRem removes members from a sorted set.
func (z *ZSetCmds) ZRem(key string, members []string) (int, error) {
	val, exists, _ := z.db.Get(key)
	if !exists {
		return 0, nil
	}

	m, ok := val.Data.(map[string]float64)
	if !ok {
		return 0, ErrWrongType
	}

	removed := 0
	for _, member := range members {
		if _, exists := m[member]; exists {
			delete(m, member)
			removed++
		}
	}

	z.db.Set(key, Value{Type: TypeSortedSet, Data: m})
	return removed, nil
}

// ZCard returns the cardinality of a sorted set.
func (z *ZSetCmds) ZCard(key string) (int, bool, error) {
	val, exists, err := z.db.Get(key)
	if err != nil {
		return 0, false, err
	}
	if !exists {
		return 0, false, nil
	}

	m, ok := val.Data.(map[string]float64)
	if !ok {
		return 0, false, ErrWrongType
	}

	return len(m), true, nil
}

// ZScore returns the score of a member in a sorted set.
func (z *ZSetCmds) ZScore(key string, member string) (float64, bool, error) {
	val, exists, err := z.db.Get(key)
	if err != nil {
		return 0, false, err
	}
	if !exists {
		return 0, false, nil
	}

	m, ok := val.Data.(map[string]float64)
	if !ok {
		return 0, false, ErrWrongType
	}

	score, exists := m[member]
	return score, exists, nil
}

// ZRank returns the rank of a member in a sorted set.
func (z *ZSetCmds) ZRank(key string, member string) (int, bool, error) {
	val, exists, err := z.db.Get(key)
	if err != nil {
		return -1, false, err
	}
	if !exists {
		return -1, false, nil
	}

	m, ok := val.Data.(map[string]float64)
	if !ok {
		return -1, false, ErrWrongType
	}

	score, exists := m[member]
	if !exists {
		return -1, false, nil
	}

	// Match range ordering for members that share a score.
	rank := 0
	for name, s := range m {
		if s < score || (s == score && name < member) {
			rank++
		}
	}

	return rank, true, nil
}

// ZRange returns a range of members in a sorted set.
func (z *ZSetCmds) ZRange(key string, start, stop int, withScores bool) ([]string, error) {
	val, exists, err := z.db.Get(key)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, nil
	}

	m, ok := val.Data.(map[string]float64)
	if !ok {
		return nil, ErrWrongType
	}

	// Sort members by score, then by name for ties
	type sortedMember struct {
		member string
		score  float64
	}
	members := make([]sortedMember, 0, len(m))
	for member, score := range m {
		members = append(members, sortedMember{member, score})
	}

	sort.Slice(members, func(i, j int) bool {
		if members[i].score != members[j].score {
			return members[i].score < members[j].score
		}
		return members[i].member < members[j].member
	})

	n := len(members)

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

	result := make([]string, 0, stop-start+1)
	for i := start; i <= stop; i++ {
		if withScores {
			result = append(result, members[i].member)
		} else {
			result = append(result, members[i].member)
		}
	}

	return result, nil
}

// ZRangeWithScores returns a range with scores.
func (z *ZSetCmds) ZRangeWithScores(key string, start, stop int) ([]string, []float64, error) {
	val, exists, err := z.db.Get(key)
	if err != nil {
		return nil, nil, err
	}
	if !exists {
		return nil, nil, nil
	}

	m, ok := val.Data.(map[string]float64)
	if !ok {
		return nil, nil, ErrWrongType
	}

	// Sort members by score, then by name for ties
	type sortedMember struct {
		member string
		score  float64
	}
	members := make([]sortedMember, 0, len(m))
	for member, score := range m {
		members = append(members, sortedMember{member, score})
	}

	sort.Slice(members, func(i, j int) bool {
		if members[i].score != members[j].score {
			return members[i].score < members[j].score
		}
		return members[i].member < members[j].member
	})

	n := len(members)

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
		return nil, nil, nil
	}

	membersResult := make([]string, 0, stop-start+1)
	scoresResult := make([]float64, 0, stop-start+1)
	for i := start; i <= stop; i++ {
		membersResult = append(membersResult, members[i].member)
		scoresResult = append(scoresResult, members[i].score)
	}

	return membersResult, scoresResult, nil
}

// ZRevRange returns a range in reverse order.
func (z *ZSetCmds) ZRevRange(key string, start, stop int) ([]string, error) {
	val, exists, err := z.db.Get(key)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, nil
	}

	m, ok := val.Data.(map[string]float64)
	if !ok {
		return nil, ErrWrongType
	}

	// Sort members by score (descending), then by name for ties
	type sortedMember struct {
		member string
		score  float64
	}
	members := make([]sortedMember, 0, len(m))
	for member, score := range m {
		members = append(members, sortedMember{member, score})
	}

	sort.Slice(members, func(i, j int) bool {
		if members[i].score != members[j].score {
			return members[i].score > members[j].score
		}
		return members[i].member < members[j].member
	})

	n := len(members)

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

	result := make([]string, 0, stop-start+1)
	for i := start; i <= stop; i++ {
		result = append(result, members[i].member)
	}

	return result, nil
}

// ZCount counts members in a score range.
func (z *ZSetCmds) ZCount(key string, min, max float64) (int, error) {
	val, exists, err := z.db.Get(key)
	if err != nil {
		return 0, err
	}
	if !exists {
		return 0, nil
	}

	m, ok := val.Data.(map[string]float64)
	if !ok {
		return 0, ErrWrongType
	}

	count := 0
	for _, score := range m {
		if score >= min && score <= max {
			count++
		}
	}

	return count, nil
}

// ZPopMin removes and returns the minimum score member.
func (z *ZSetCmds) ZPopMin(key string, count int) ([]string, []float64, error) {
	val, exists, err := z.db.Get(key)
	if err != nil {
		return nil, nil, err
	}
	if !exists {
		return nil, nil, nil
	}

	m, ok := val.Data.(map[string]float64)
	if !ok {
		return nil, nil, ErrWrongType
	}

	// Sort by score ascending
	type sortedMember struct {
		member string
		score  float64
	}
	members := make([]sortedMember, 0, len(m))
	for member, score := range m {
		members = append(members, sortedMember{member, score})
	}

	sort.Slice(members, func(i, j int) bool {
		if members[i].score != members[j].score {
			return members[i].score < members[j].score
		}
		return members[i].member < members[j].member
	})

	// Take up to count members
	actualCount := count
	if actualCount > len(members) {
		actualCount = len(members)
	}

	resultMembers := make([]string, 0, actualCount)
	resultScores := make([]float64, 0, actualCount)
	for i := 0; i < actualCount; i++ {
		resultMembers = append(resultMembers, members[i].member)
		resultScores = append(resultScores, members[i].score)
		delete(m, members[i].member)
	}

	z.db.Set(key, Value{Type: TypeSortedSet, Data: m})
	return resultMembers, resultScores, nil
}
