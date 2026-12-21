package config

import (
	"fmt"
	"math"
	"net"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/PRAZPC/relay/internal/cluster"
	"github.com/PRAZPC/relay/internal/protocol"
)

func (c *Config) ValidateTopology() error {
	switch c.Role {
	case "primary":
		if c.Password == "" || c.TLS.CertFile == "" || c.TLS.KeyFile == "" {
			return fmt.Errorf("primary replication requires RELAY_PASSWORD and TLS")
		}
	case "replica":
		if c.Password == "" || c.Replication.PrimaryAddr == "" || c.TLS.CertFile == "" || c.TLS.KeyFile == "" {
			return fmt.Errorf("replica requires RELAY_PASSWORD, a primary address, and TLS")
		}
	}
	if c.Replication.FailoverAfterMs != 0 || len(c.Replication.FenceCommand) != 0 {
		if c.Role != "replica" || !c.Persistence.AOFEnabled || c.DataDir == "" {
			return fmt.Errorf("automatic failover requires a replica with AOF and a data directory")
		}
		if delay := c.Replication.FailoverAfterMs; delay <= 0 || delay > math.MaxInt64/int64(time.Millisecond) {
			return fmt.Errorf("automatic failover requires a positive failover_after_ms within the supported duration range")
		}
		if command := c.Replication.FenceCommand; len(command) == 0 || !filepath.IsAbs(command[0]) {
			return fmt.Errorf("automatic failover requires a fence_command with an absolute executable path")
		}
	}
	if len(c.ClusterNodes) == 0 {
		if len(c.ClusterSlotOwners) != 0 {
			return fmt.Errorf("cluster_slot_owners requires cluster_nodes")
		}
		return nil
	}
	if c.Role != "" && c.Role != "standalone" {
		return fmt.Errorf("static clustering requires the standalone role")
	}
	if len(c.ClusterNodes) > 256 || !slices.Contains(c.ClusterNodes, c.AdvertisedAddress()) {
		return fmt.Errorf("cluster_nodes must contain the local advertised address and at most 256 entries")
	}
	seen := make(map[string]bool)
	for _, addr := range c.ClusterNodes {
		host, port, err := net.SplitHostPort(addr)
		if err != nil || host == "" || port == "" || strings.ContainsAny(addr, " \t\r\n") || seen[addr] {
			return fmt.Errorf("invalid or duplicate cluster address %q", addr)
		}
		seen[addr] = true
	}
	for slot, owner := range c.ClusterSlotOwners {
		if slot >= cluster.NumSlots || !seen[owner] {
			return fmt.Errorf("invalid owner %q for cluster slot %d", owner, slot)
		}
	}
	if ranges := c.ClusterSlotRanges(); len(ranges) > protocol.MaxArguments/3 {
		return fmt.Errorf("cluster_slot_owners produces too many ranges for CLUSTER SLOTS")
	}
	return nil
}

type SlotRange struct {
	Start, End uint16
	Owner      string
}

// ClusterSlotOwner resolves a slot when static clustering is configured.
func (c *Config) ClusterSlotOwner(slot uint16) string {
	if owner := c.ClusterSlotOwners[slot]; owner != "" {
		return owner
	}
	return c.ClusterNodes[int(slot)*len(c.ClusterNodes)/cluster.NumSlots]
}

func (c *Config) ClusterSlotRanges() []SlotRange {
	ranges := []SlotRange{{Owner: c.ClusterSlotOwner(0)}}
	for slot := uint16(1); slot < cluster.NumSlots; slot++ {
		owner := c.ClusterSlotOwner(slot)
		last := &ranges[len(ranges)-1]
		if owner == last.Owner {
			last.End = slot
		} else {
			ranges = append(ranges, SlotRange{Start: slot, End: slot, Owner: owner})
		}
	}
	return ranges
}

func (c *Config) AdvertisedAddress() string {
	if c.ClusterAddress != "" {
		return c.ClusterAddress
	}
	return c.ListenAddr
}
