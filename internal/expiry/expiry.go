package expiry

import (
	"sync"
	"time"
)

// ExpiryManager handles TTL and expiration for keys.
type ExpiryManager struct {
	mu    sync.RWMutex
	ttl   map[string]int64   // key -> expiresAt (unix nano)
	cron  chan time.Time
	stop  chan struct{}
}

// New creates a new ExpiryManager.
func New() *ExpiryManager {
	e := &ExpiryManager{
		ttl:   make(map[string]int64),
		cron:  make(chan time.Time, 1),
		stop:  make(chan struct{}),
	}

	// Start the active expiration goroutine
	go e.activeExpireLoop()

	return e
}

// SetTTL sets a TTL on a key.
func (e *ExpiryManager) SetTTL(key string, expiresAt int64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.ttl[key] = expiresAt
}

// GetTTL returns the TTL for a key.
func (e *ExpiryManager) GetTTL(key string) (int64, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	expiresAt, ok := e.ttl[key]
	return expiresAt, ok
}

// RemoveTTL removes the TTL for a key.
func (e *ExpiryManager) RemoveTTL(key string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.ttl, key)
}

// Remove removes a key from expiration tracking.
func (e *ExpiryManager) Remove(key string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.ttl, key)
}

// ActiveExpireLoop runs periodic TTL cleanup.
func (e *ExpiryManager) activeExpireLoop() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-e.stop:
			return
		case t := <-ticker.C:
			e.activeExpire(t)
		case t := <-e.cron:
			e.activeExpire(t)
		}
	}
}

// activeExpire performs a pass of TTL expiration.
func (e *ExpiryManager) activeExpire(now time.Time) {
	e.mu.Lock()
	defer e.mu.Unlock()

	nowNano := now.UnixNano()
	expired := make([]string, 0)

	for key, expiresAt := range e.ttl {
		if expiresAt <= nowNano {
			expired = append(expired, key)
		}
	}

	// Remove expired keys (limited sample for bounded work)
	maxExpired := 100
	if len(expired) > maxExpired {
		expired = expired[:maxExpired]
	}

	for _, key := range expired {
		delete(e.ttl, key)
	}
}

// Stop stops the expiration manager.
func (e *ExpiryManager) Stop() {
	close(e.stop)
}