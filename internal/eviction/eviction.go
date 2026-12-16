package eviction

// EvictionPolicy controls which keys a write may evict under memory pressure.
type EvictionPolicy string

const (
	POLICY_NO_EVICTION  EvictionPolicy = "noeviction"
	POLICY_ALLKEYS_LRU  EvictionPolicy = "allkeys-lru"
	POLICY_VOLATILE_LRU EvictionPolicy = "volatile-lru"
	POLICY_ALLKEYS_LFU  EvictionPolicy = "allkeys-lfu"
	POLICY_VOLATILE_LFU EvictionPolicy = "volatile-lfu"
)

func (p EvictionPolicy) Valid() bool {
	switch p {
	case POLICY_NO_EVICTION, POLICY_ALLKEYS_LRU, POLICY_VOLATILE_LRU, POLICY_ALLKEYS_LFU, POLICY_VOLATILE_LFU:
		return true
	default:
		return false
	}
}

func (p EvictionPolicy) Allows(hasTTL bool) bool {
	switch p {
	case POLICY_ALLKEYS_LRU, POLICY_ALLKEYS_LFU:
		return true
	case POLICY_VOLATILE_LRU, POLICY_VOLATILE_LFU:
		return hasTTL
	default:
		return false
	}
}

func (p EvictionPolicy) ByFrequency() bool {
	return p == POLICY_ALLKEYS_LFU || p == POLICY_VOLATILE_LFU
}
