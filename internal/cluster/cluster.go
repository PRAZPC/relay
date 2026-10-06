// Package cluster implements hash-slot based sharding and cluster management.
package cluster

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"sync"
)

const (
	// NumSlots is the total number of hash slots (compatible with Redis Cluster).
	NumSlots = 16384
)

// SlotOwner represents ownership of a slot by a node.
type SlotOwner struct {
	NodeID    string
	NodeAddr  string
	Epoch     uint64
}

// SlotStates track the migration state of slots.
type SlotStates struct {
	mu sync.RWMutex

	// Stable slot -> owner
	stable map[uint16]SlotOwner
	// Slots being migrated (source -> destination)
	migrating map[uint16]string
	// Slots being imported
	importing map[uint16]string
}

// Node represents a cluster node.
type Node struct {
	ID       string
	Addr     string
	Role     string // standalone, primary, replica
	Health   string // healthy, degraded, down
}

// Cluster represents the cluster state.
type Cluster struct {
	mu sync.RWMutex

	NodeID       string
	ClusterID    string
	Nodes        map[string]*Node
	Slots        *SlotStates
	Epoch        uint64
}

// New creates a new cluster manager.
func New(nodeID, clusterID string) *Cluster {
	return &Cluster{
		NodeID:   nodeID,
		ClusterID: clusterID,
		Nodes:     make(map[string]*Node),
		Slots:     NewSlotStates(),
	}
}

// NewSlotStates creates a new slot state tracker.
func NewSlotStates() *SlotStates {
	return &SlotStates{
		stable:    make(map[uint16]SlotOwner),
		migrating: make(map[uint16]string),
		importing: make(map[uint16]string),
	}
}

// HashSlot computes the slot for a key using CRC16.
func HashSlot(key string) uint16 {
	// Check for hash tag
	tagStart := -1
	tagEnd := -1
	for i := 0; i < len(key); i++ {
		if key[i] == '{' {
			if tagStart < 0 {
				tagStart = i + 1
			} else {
				// Multiple { found, invalid
				return 0
			}
		}
		if key[i] == '}' {
			if tagStart >= 0 && tagEnd < 0 {
				tagEnd = i
			}
		}
	}

	// If tag found, hash only the tag
	var hashKey []byte
	if tagStart > 0 && tagEnd > tagStart {
		hashKey = []byte(key[tagStart:tagEnd])
	} else {
		hashKey = []byte(key)
	}

	// CRC16 (same algorithm as Redis)
	h := crc16Cisco(hashKey)
	return uint16(h % NumSlots)
}

// crc16Cisco computes CRC16 using Cisco checksum algorithm.
func crc16Cisco(data []byte) uint16 {
	var crc uint16 = 0xFFFF
	for _, b := range data {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

// GetSlotOwner returns the current owner of a slot.
func (cs *SlotStates) GetSlotOwner(slot uint16) (SlotOwner, bool) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	owner, exists := cs.stable[slot]
	return owner, exists
}

// SetSlotOwner sets the owner of a slot.
func (cs *SlotStates) SetSlotOwner(slot uint16, owner SlotOwner) {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	cs.stable[slot] = owner
	// Clear migration state
	delete(cs.migrating, slot)
	delete(cs.importing, slot)
}

// MarkSlotMigrating marks a slot as migrating from source to dest.
func (cs *SlotStates) MarkSlotMigrating(slot uint16, destNodeID string) {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	cs.migrating[slot] = destNodeID
}

// MarkSlotImporting marks a slot as importing to a node.
func (cs *SlotStates) MarkSlotImporting(slot uint16, nodeID string) {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	cs.importing[slot] = nodeID
}

// GetMigrationState returns the migration state of a slot.
func (cs *SlotStates) GetMigrationState(slot uint16) (string, string, bool) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	migratingTo, isMigrating := cs.migrating[slot]
	return migratingTo, "migrating", isMigrating
}

// AssignSlots assigns all slots to a single node (useful for single-shard dev).
func (c *Cluster) AssignAllSlots(nodeID, nodeAddr string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i := 0; i < NumSlots; i++ {
		c.Slots.stable[uint16(i)] = SlotOwner{
			NodeID:   nodeID,
			NodeAddr: nodeAddr,
			Epoch:    c.Epoch,
		}
	}
}

// GetOwnerForCommand returns the owner for a key used in a command.
func (c *Cluster) GetOwnerForCommand(key string) (SlotOwner, bool) {
	slot := HashSlot(key)
	return c.Slots.GetSlotOwner(slot)
}

// RouteCommand routes a key-based command to its owner.
func (c *Cluster) RouteCommand(key string) (string, error) {
	owner, exists := c.Slots.GetSlotOwner(HashSlot(key))
	if !exists {
		return "", fmt.Errorf("no slot owner for key %s", key)
	}
	return owner.NodeAddr, nil
}

// AddNode adds a node to the cluster.
func (c *Cluster) AddNode(node *Node) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Nodes[node.ID] = node
}

// RemoveNode removes a node from the cluster.
func (c *Cluster) RemoveNode(nodeID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.Nodes, nodeID)
}

// GetNode returns a node by ID.
func (c *Cluster) GetNode(nodeID string) (*Node, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	node, exists := c.Nodes[nodeID]
	return node, exists
}

// UpgradeSlot performs the slot migration workflow.
// This is a simplified version; production would need more states.
type MigrationWorkflow struct {
	Cluster  *Cluster
	Source   string
	Dest     string
	Slot     uint16
}

// Execute performs the migration.
func (m *MigrationWorkflow) Execute() error {
	// 1. Mark as migrating
	m.Cluster.Slots.MarkSlotMigrating(m.Slot, m.Dest)
	// 2. Copy keys (would need access to storage)
	// 3. Verify destination
	// 4. Update slot map
	m.Cluster.Slots.SetSlotOwner(m.Slot, SlotOwner{
		NodeID:   m.Dest,
		NodeAddr: m.Cluster.Nodes[m.Dest].Addr,
		Epoch:    m.Cluster.Epoch + 1,
	})
	return nil
}