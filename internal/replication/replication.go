package replication

import (
	"encoding/binary"
	"fmt"
	"net"
	"sync"
	"time"
)

// Role represents the node's role in replication.
type Role string

const (
	RoleStandalone Role = "standalone"
	RolePrimary    Role = "primary"
	RoleReplica    Role = "replica"
)

// Info contains replication state information.
type Info struct {
	ReplicationID         string
	Role                  Role
	PrimaryAddr           string
	PrimaryEpoch          uint64
	LastAppliedOffset     uint64
	LastAckOffset         uint64
	ConnectedReplicas     int
	ReplicationLagRecords uint64
	ReplicationLagBytes   uint64
	LastAckTime           time.Time
	FullSyncCount         uint64
	PartialSyncCount      uint64
}

// Connection tracks a replica connection.
type Connection struct {
	Conn              net.Conn
	LastAppliedOffset uint64
	AckOffset         uint64
	LastAckTime       time.Time
	BacklogOffset     uint64
}

// Manager handles primary/replica replication.
type Manager struct {
	mu sync.RWMutex

	Info Info

	role      Role
	replicas  map[string]*Connection
	backlog   []byte // Ring buffer of recent mutations
	backlogMu sync.Mutex

	writtenOffset uint64
	readOffset    uint64

	primaryConn net.Conn
	heartbeatMu sync.Mutex
}

// New creates a new replication manager.
func New(role Role, primaryAddr string) *Manager {
	return &Manager{
		Info: Info{
			Role:          role,
			PrimaryAddr:   primaryAddr,
			ReplicationID: generateReplicationID(),
		},
		replicas: make(map[string]*Connection),
		backlog:  make([]byte, 0, 64*1024*1024), // 64 MB backlog
	}
}

func generateReplicationID() string {
	return fmt.Sprintf("repl-%d", time.Now().UnixNano())
}

// SetRole sets the node's role.
func (m *Manager) SetRole(role Role) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Info.Role = role
}

// GetRole returns the current role.
func (m *Manager) GetRole() Role {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.Info.Role
}

// WriteMutation writes a mutation to AOF and replication stream.
func (m *Manager) WriteMutation(data []byte) (uint64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.writtenOffset += uint64(len(data) + 8) // Record size includes offset

	// Append to AOF
	m.backlogMu.Lock()
	m.backlog = append(m.backlog, data...)
	if len(m.backlog) > 64*1024*1024 {
		// Trim old data
		m.backlog = m.backlog[len(m.backlog)-64*1024*1024:]
	}
	m.backlogMu.Unlock()

	// Notify replicas
	m.notifyReplicas(data)

	return m.writtenOffset, nil
}

// notifyReplicas sends mutation to all connected replicas.
func (m *Manager) notifyReplicas(data []byte) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, conn := range m.replicas {
		// Send mutation data
		binary.Write(conn.Conn, binary.BigEndian, uint32(len(data)))
		conn.Conn.Write(data)
	}
}

// AddReplica adds a new replica connection.
func (m *Manager) AddReplica(conn net.Conn) {
	m.mu.Lock()
	defer m.mu.Unlock()

	replica := &Connection{
		Conn: conn,
	}
	m.replicas[conn.RemoteAddr().String()] = replica
	m.Info.ConnectedReplicas++
}

// RemoveReplica removes a replica connection.
func (m *Manager) RemoveReplica(addr string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if conn, exists := m.replicas[addr]; exists {
		conn.Conn.Close()
		delete(m.replicas, addr)
		m.Info.ConnectedReplicas--
	}
}

// AckReplica receives an acknowledgement from a replica.
func (m *Manager) AckReplica(addr string, offset uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if conn, exists := m.replicas[addr]; exists {
		conn.AckOffset = offset
		conn.LastAckTime = time.Now()
		conn.LastAppliedOffset = offset
		m.Info.LastAckOffset = offset

		// Update lag
		if offset < m.readOffset {
			m.Info.ReplicationLagRecords = m.readOffset - offset
		}
	}
}

// StartPrimary starts the primary role.
func (m *Manager) StartPrimary() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.Info.Role = RolePrimary
	return nil
}

// Stop stops the replication manager.
func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, conn := range m.replicas {
		conn.Conn.Close()
	}
	m.replicas = make(map[string]*Connection)
	m.Info.ConnectedReplicas = 0
}

// GetInfo returns replication info.
func (m *Manager) GetInfo() *Info {
	m.mu.RLock()
	defer m.mu.RUnlock()
	info := m.Info
	info.LastAckTime = m.Info.LastAckTime
	return &info
}
