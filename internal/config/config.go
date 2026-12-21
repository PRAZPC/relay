// Package config handles configuration loading and validation for Relay.
package config

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/PRAZPC/relay/internal/eviction"
)

// Config holds the main configuration for Relay.
type Config struct {
	NodeID            string            `json:"node_id"`
	Role              string            `json:"role"`
	ListenAddr        string            `json:"listen_addr"`
	AdminAddr         string            `json:"admin_addr"`
	DataDir           string            `json:"data_dir"`
	Shards            int               `json:"shards"`
	MaxMemoryBytes    uint64            `json:"max_memory_bytes"`
	EvictionPolicy    string            `json:"eviction_policy"`
	Protocol          ProtocolConfig    `json:"protocol"`
	Persistence       PersistenceConfig `json:"persistence"`
	Replication       ReplicationConfig `json:"replication"`
	ClusterNodes      []string          `json:"cluster_nodes"`
	ClusterSlotOwners map[uint16]string `json:"cluster_slot_owners"`
	ClusterAddress    string            `json:"cluster_address"`
	Logging           LoggingConfig     `json:"logging"`
	Password          string            `json:"-"`
	TLS               TLSConfig         `json:"tls"`
}

type TLSConfig struct {
	CertFile string `json:"cert_file"`
	KeyFile  string `json:"key_file"`
}

// ProtocolConfig holds protocol-specific settings.
type ProtocolConfig struct {
	MaxFrameBytes        int `json:"max_frame_bytes"`
	MaxBulkBytes         int `json:"max_bulk_bytes"`
	MaxArguments         int `json:"max_arguments"`
	MaxPipelineInflight  int `json:"max_pipeline_inflight"`
	MaxClientOutputBytes int `json:"max_client_output_bytes"`
}

// PersistenceConfig holds persistence-related settings.
type PersistenceConfig struct {
	AOFEnabled               bool   `json:"aof_enabled"`
	AOFSync                  string `json:"aof_fsync"`
	SnapshotIntervalSeconds  int    `json:"snapshot_interval_seconds"`
	AOFRewriteThresholdBytes uint64 `json:"aof_rewrite_threshold_bytes"`
}

// ReplicationConfig holds replication-related settings.
type ReplicationConfig struct {
	PrimaryAddr     string   `json:"primary_addr"`
	PrimaryCAFile   string   `json:"primary_ca_file"`
	BacklogBytes    int      `json:"backlog_bytes"`
	HeartbeatMs     int      `json:"heartbeat_interval_ms"`
	FailoverAfterMs int64    `json:"failover_after_ms"`
	FenceCommand    []string `json:"fence_command"`
}

// LoggingConfig holds logging configuration.
type LoggingConfig struct {
	Level  string `json:"level"`
	Format string `json:"format"`
}

// Default values for configuration.
const (
	DefaultListenAddr = "127.0.0.1:7000"
	DefaultAdminAddr  = "127.0.0.1:7100"
	DefaultMaxMemory  = 536870912 // 512 MB
	DefaultShards     = 1
)

// Load reads configuration from file and environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		NodeID:         "relay-1",
		Role:           "standalone",
		Shards:         DefaultShards,
		MaxMemoryBytes: DefaultMaxMemory,
		EvictionPolicy: "noeviction",
		Protocol: ProtocolConfig{
			MaxFrameBytes:        16 * 1024 * 1024, // 16 MiB
			MaxBulkBytes:         8 * 1024 * 1024,  // 8 MiB
			MaxArguments:         1024,
			MaxPipelineInflight:  256,
			MaxClientOutputBytes: 8 * 1024 * 1024, // 8 MiB
		},
		Persistence: PersistenceConfig{
			AOFEnabled:               true,
			AOFSync:                  "always",
			SnapshotIntervalSeconds:  300,
			AOFRewriteThresholdBytes: 64 * 1024 * 1024, // 64 MiB
		},
		Replication: ReplicationConfig{
			BacklogBytes: 64 * 1024 * 1024, // 64 MiB
			HeartbeatMs:  1000,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
		},
	}

	// Look for config file in order: RELAY_CONFIG, ./config/relay.json, ./relay.json
	configPath := ""
	if envPath := os.Getenv("RELAY_CONFIG"); envPath != "" {
		configPath = envPath
	} else {
		// Check for config/relay.json
		if _, err := os.Stat("configs/relay.json"); err == nil {
			configPath = "configs/relay.json"
		} else if _, err := os.Stat("relay.json"); err == nil {
			configPath = "relay.json"
		}
	}

	if configPath != "" {
		data, err := os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("reading config file: %w", err)
		}
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parsing config file: %w", err)
		}
	}

	// Override with environment variables
	if nodeID := os.Getenv("RELAY_NODE_ID"); nodeID != "" {
		cfg.NodeID = nodeID
	}
	if listenAddr := os.Getenv("RELAY_LISTEN_ADDR"); listenAddr != "" {
		cfg.ListenAddr = listenAddr
	}
	if adminAddr := os.Getenv("RELAY_ADMIN_ADDR"); adminAddr != "" {
		cfg.AdminAddr = adminAddr
	}
	if dataDir := os.Getenv("RELAY_DATA_DIR"); dataDir != "" {
		cfg.DataDir = dataDir
	}
	if maxMem := os.Getenv("RELAY_MAX_MEMORY_BYTES"); maxMem != "" {
		value, err := strconv.ParseUint(maxMem, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid RELAY_MAX_MEMORY_BYTES: %w", err)
		}
		cfg.MaxMemoryBytes = value
	}
	if role := os.Getenv("RELAY_ROLE"); role != "" {
		cfg.Role = role
	}
	if primary := os.Getenv("RELAY_PRIMARY_ADDR"); primary != "" {
		cfg.Replication.PrimaryAddr = primary
	}
	if eviction := os.Getenv("RELAY_EVICTION_POLICY"); eviction != "" {
		cfg.EvictionPolicy = eviction
	}
	if logLevel := os.Getenv("RELAY_LOG_LEVEL"); logLevel != "" {
		cfg.Logging.Level = logLevel
	}
	cfg.Password = os.Getenv("RELAY_PASSWORD")
	if cert := os.Getenv("RELAY_TLS_CERT_FILE"); cert != "" {
		cfg.TLS.CertFile = cert
	}
	if key := os.Getenv("RELAY_TLS_KEY_FILE"); key != "" {
		cfg.TLS.KeyFile = key
	}
	if enabled := os.Getenv("RELAY_AOF_ENABLED"); enabled != "" {
		value, err := strconv.ParseBool(enabled)
		if err != nil {
			return nil, fmt.Errorf("invalid RELAY_AOF_ENABLED: %w", err)
		}
		cfg.Persistence.AOFEnabled = value
	}
	if policy := os.Getenv("RELAY_AOF_FSYNC"); policy != "" {
		cfg.Persistence.AOFSync = policy
	}

	// Set defaults for unset values
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = DefaultListenAddr
	}
	if cfg.AdminAddr == "" {
		cfg.AdminAddr = DefaultAdminAddr
	}
	if cfg.DataDir == "" {
		cfg.DataDir = filepath.Join(".", "data", cfg.NodeID)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate checks that the configuration is sane.
func (c *Config) Validate() error {
	if (c.TLS.CertFile == "") != (c.TLS.KeyFile == "") {
		return fmt.Errorf("TLS requires both a certificate file and a key file")
	}
	if c.NodeID == "" {
		return fmt.Errorf("node_id is required")
	}
	if c.ListenAddr == "" {
		return fmt.Errorf("listen_addr is required")
	}
	if c.AdminAddr == "" {
		return fmt.Errorf("admin_addr is required")
	}
	if c.MaxMemoryBytes == 0 {
		return fmt.Errorf("max_memory_bytes must be positive")
	}
	if c.Protocol.MaxFrameBytes <= 0 {
		return fmt.Errorf("protocol.max_frame_bytes must be positive")
	}
	if c.Protocol.MaxArguments <= 0 {
		return fmt.Errorf("protocol.max_arguments must be positive")
	}
	if c.Persistence.AOFEnabled && c.Persistence.AOFSync != "always" && c.Persistence.AOFSync != "everysec" {
		return fmt.Errorf("invalid persistence.aof_fsync %q: use always", c.Persistence.AOFSync)
	}
	interval := int64(c.Persistence.SnapshotIntervalSeconds)
	if interval < 0 || interval > math.MaxInt64/int64(time.Second) {
		return fmt.Errorf("persistence.snapshot_interval_seconds is out of range")
	}

	validRoles := map[string]bool{
		"standalone": true,
		"primary":    true,
		"replica":    true,
	}
	if !validRoles[c.Role] {
		return fmt.Errorf("invalid role %q, must be one of: standalone, primary, replica", c.Role)
	}
	if err := c.ValidateTopology(); err != nil {
		return err
	}

	if !eviction.EvictionPolicy(c.EvictionPolicy).Valid() {
		return fmt.Errorf("unsupported eviction_policy %q", c.EvictionPolicy)
	}

	return nil
}
