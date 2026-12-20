package config

import (
	"fmt"
	"math"
	"net"
	"path/filepath"
	"slices"
	"strings"
	"time"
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
	return nil
}

func (c *Config) AdvertisedAddress() string {
	if c.ClusterAddress != "" {
		return c.ClusterAddress
	}
	return c.ListenAddr
}
