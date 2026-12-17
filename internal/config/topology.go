package config

import (
	"fmt"
	"net"
	"slices"
	"strings"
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
