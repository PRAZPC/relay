package storage

import (
	"sort"
	"time"

	"github.com/PRAZPC/relay/internal/eviction"
)

// entryOverhead is a fixed dataset charge per stored key, in bytes.
const entryOverhead = 64

func entryBytes(key string, value any) uint64 {
	size := uint64(entryOverhead + len(key))
	switch data := value.(type) {
	case string:
		size += uint64(len(data))
	case []string:
		for _, item := range data {
			size += 16 + uint64(len(item))
		}
	case map[string]struct{}:
		for item := range data {
			size += 32 + uint64(len(item))
		}
	case map[string]string:
		for field, value := range data {
			size += 48 + uint64(len(field)) + uint64(len(value))
		}
	case map[string]float64:
		for item := range data {
			size += 40 + uint64(len(item))
		}
	case VectorIndex:
		for member, vector := range data {
			size += 56 + uint64(len(member)) + 8*uint64(len(vector))
		}
	}
	return size
}

// PlanWrite checks the budget before the write is recorded. It may
// reclaim expired keys but only selects live victims. The caller must
// serialize planning, logging, and applying the write.
func (db *DB) PlanWrite(key string, value any, limit uint64, now time.Time, policy eviction.EvictionPolicy) ([]string, bool) {
	return db.planWrites(map[string]uint64{key: entryBytes(key, value)}, limit, now, policy)
}

// PlanStringWrites checks the final dataset size for a batch of string values.
func (db *DB) PlanStringWrites(pairs []string, limit uint64, now time.Time, policy eviction.EvictionPolicy) ([]string, bool) {
	sizes := make(map[string]uint64, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		sizes[pairs[i]] = entryBytes(pairs[i], pairs[i+1])
	}
	return db.planWrites(sizes, limit, now, policy)
}

func (db *DB) planWrites(sizes map[string]uint64, limit uint64, now time.Time, policy eviction.EvictionPolicy) ([]string, bool) {
	db.mu.Lock()
	defer db.mu.Unlock()

	var previous, size uint64
	for key, charge := range sizes {
		size += charge
		if entry := db.data[key]; entry != nil {
			if expired(entry, now) {
				db.deleteLocked(key, entry)
			} else {
				previous += entry.bytes
			}
		}
	}
	if size <= previous {
		// A recovered dataset may already exceed a newly lowered budget.
		return nil, true
	}
	if size > limit {
		return nil, false
	}
	for db.usedBytes-previous > limit-size && db.expireNextLocked(now) {
	}
	if db.usedBytes-previous <= limit-size {
		return nil, true
	}
	if !policy.Allows(true) || db.usedBytes > limit {
		// Preserve recovered keys if the configured budget was lowered.
		return nil, false
	}

	needed := db.usedBytes - previous - (limit - size)
	type candidate struct {
		key   string
		entry *Entry
	}
	var candidates []candidate
	var reclaimable uint64
	for victim, entry := range db.data {
		if _, replaced := sizes[victim]; !replaced && policy.Allows(entry.ExpiresAt != 0) {
			candidates = append(candidates, candidate{victim, entry})
			reclaimable += entry.bytes
		}
	}
	if reclaimable < needed {
		return nil, false
	}
	byFrequency := policy.ByFrequency()
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i].entry, candidates[j].entry
		if byFrequency && a.accesses != b.accesses {
			return a.accesses < b.accesses
		}
		return a.lastUsed < b.lastUsed
	})
	var victims []string
	for _, candidate := range candidates {
		victims = append(victims, candidate.key)
		if candidate.entry.bytes >= needed {
			break
		}
		needed -= candidate.entry.bytes
	}
	return victims, true
}
