package eviction

import (
	"sync"
)

// EvictionPolicy defines the eviction policy type.
type EvictionPolicy string

const (
	POLICY_NO_EVICTION   EvictionPolicy = "noeviction"
	POLICY_ALLKEYS_LRU EvictionPolicy = "allkeys-lru"
	POLICY_VOLATILE_LRU EvictionPolicy = "volatile-lru"
	POLICY_ALLKEYS_LFU EvictionPolicy = "allkeys-lfu"
	POLICY_VOLATILE_LFU EvictionPolicy = "volatile-lfu"
)

// MemoryManager handles memory tracking and eviction.
type MemoryManager struct {
	mu            sync.RWMutex
	usedBytes     uint64
	maxBytes      uint64
	policy        EvictionPolicy
	accessTime    map[string]int64  // key -> last access time
	accessCount   map[string]uint16 // key -> access count
	evictedKeys   []string
}

// New creates a new MemoryManager.
func New(maxBytes uint64, policy EvictionPolicy) *MemoryManager {
	return &MemoryManager{
		maxBytes:     maxBytes,
		policy:       policy,
		accessTime:   make(map[string]int64),
		accessCount:  make(map[string]uint16),
		evictedKeys:  make([]string, 0),
	}
}

// UpdateMemory updates the memory counter for a key.
func (m *MemoryManager) UpdateMemory(key string, delta int64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if delta > 0 {
		m.usedBytes += uint64(delta)
	} else {
		newVal := int64(m.usedBytes) + delta
		if newVal >= 0 {
			m.usedBytes = uint64(newVal)
		} else {
			m.usedBytes = 0
		}
	}
}

// GetUsedBytes returns the current memory usage.
func (m *MemoryManager) GetUsedBytes() uint64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.usedBytes
}

// GetMaxBytes returns the memory limit.
func (m *MemoryManager) GetMaxBytes() uint64 {
	return m.maxBytes
}

// GetCurrentPolicy returns the current eviction policy.
func (m *MemoryManager) GetCurrentPolicy() EvictionPolicy {
	return m.policy
}

// CanEvict returns true if eviction is enabled.
func (m *MemoryManager) CanEvict() bool {
	return m.policy != POLICY_NO_EVICTION
}

// RecordAccess records access for LRU/LFU calculations.
func (m *MemoryManager) RecordAccess(key string, accessType string, now int64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if accessType == "r" { // read
		m.accessTime[key] = now
		m.accessCount[key]++
	}
}

// SampleKeys returns a sample of keys for potential eviction.
func (m *MemoryManager) SampleKeys(keys []string, count int) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(keys) <= count {
		return keys
	}

	// For LRU, select keys with oldest access
	// For LFU, select keys with lowest access count
	return keys[:count]
}

// EvictEvictionCandidates returns keys to evict.
func (m *MemoryManager) EvictEvictionCandidates(sample []string, need int) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	evict := make([]string, 0, need)
	for _, key := range sample {
		if len(evict) >= need {
			break
		}
		evict = append(evict, key)
	}
	return evict
}

// SetPolicy sets the eviction policy.
func (m *MemoryManager) SetPolicy(policy EvictionPolicy) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.policy = policy
}

// Get evicted keys (for metrics)
func (m *MemoryManager) GetEvictedKeys() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]string, len(m.evictedKeys))
	copy(result, m.evictedKeys)
	return result
}