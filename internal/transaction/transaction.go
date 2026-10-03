package transaction

import (
	"sync"
)

// WatchedKey tracks a watched key for optimistic locking.
type WatchedKey struct {
	Key     string
	Version uint64
}

// ConnectionState represents a client's transaction state.
type ConnectionState struct {
	mu sync.Mutex

	Watching     []string
	Watched      map[string]uint64
	InMulti      bool
	QueuedCmds   []Command
	Aborted      bool
}

// Command represents a queued command during MULTI.
type Command struct {
	Name string
	Args []string
	// Error stores any validation error during queuing
	Error error
}

// StateManager manages transaction state for connections.
type StateManager struct {
	mu      sync.RWMutex
	clients map[string]*ConnectionState
}

// New creates a new StateManager with a connection ID.
func New() *StateManager {
	return &StateManager{
		clients: make(map[string]*ConnectionState),
	}
}

// GetState returns or creates the state for a connection.
func (sm *StateManager) GetState(connID string) *ConnectionState {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if state, exists := sm.clients[connID]; exists {
		return state
	}

	state := &ConnectionState{
		Watched: make(map[string]uint64),
	}
	sm.clients[connID] = state
	return state
}

// Unwatch removes all watched keys for a connection.
func (cs *ConnectionState) Unwatch() {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	cs.Watched = make(map[string]uint64)
	cs.Watching = nil
}

// Watch adds a key to the watch list.
func (cs *ConnectionState) Watch(key string, version uint64) {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.Watched[key] = version
	cs.Watching = append(cs.Watching, key)
}

// CheckWatches checks if any watched keys have changed.
// Returns true if all versions match (transaction can proceed).
func (cs *ConnectionState) CheckWatches(currentVersions map[string]uint64) bool {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	for key, watchedVersion := range cs.Watched {
		if currentVersion, exists := currentVersions[key]; exists {
			if currentVersion != watchedVersion {
				return false
			}
		} else {
			// Key no longer exists
			return false
		}
	}
	return true
}

// Multi starts a transaction.
func (cs *ConnectionState) Multi() {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.InMulti = true
	cs.QueuedCmds = nil
	cs.Aborted = false
}

// Queue adds a command to the transaction queue.
func (cs *ConnectionState) Queue(cmd Command) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.QueuedCmds = append(cs.QueuedCmds, cmd)
}

// Exec commits the transaction.
// Returns the queued commands and whether they can be executed.
func (cs *ConnectionState) Exec() ([]Command, bool) {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	if !cs.InMulti {
		return nil, false
	}

	cs.InMulti = false
	cmds := cs.QueuedCmds
	cs.QueuedCmds = nil

	return cmds, !cs.Aborted
}

// Discard cancels the transaction.
func (cs *ConnectionState) Discard() {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	cs.InMulti = false
	cs.QueuedCmds = nil
	cs.Aborted = false
}

// Abort marks the transaction as aborted (due to watch failure).
func (cs *ConnectionState) Abort() {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.Aborted = true
}