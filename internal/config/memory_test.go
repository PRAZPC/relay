package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMemoryBudget(t *testing.T) {
	path := filepath.Join(t.TempDir(), "relay.json")
	if err := os.WriteFile(path, []byte(`{"max_memory_bytes": 100}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RELAY_CONFIG", path)
	t.Setenv("RELAY_EVICTION_POLICY", "noeviction")
	t.Setenv("RELAY_MAX_MEMORY_BYTES", "")
	cfg, err := Load()
	if err != nil || cfg.MaxMemoryBytes != 100 {
		t.Fatalf("load JSON budget: %+v, %v", cfg, err)
	}
	t.Setenv("RELAY_MAX_MEMORY_BYTES", "66")
	cfg, err = Load()
	if err != nil || cfg.MaxMemoryBytes != 66 {
		t.Fatalf("load environment budget: %+v, %v", cfg, err)
	}
	t.Setenv("RELAY_MAX_MEMORY_BYTES", "invalid")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "RELAY_MAX_MEMORY_BYTES") {
		t.Fatalf("invalid budget error = %v", err)
	}
	t.Setenv("RELAY_MAX_MEMORY_BYTES", "0")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "must be positive") {
		t.Fatalf("zero budget error = %v", err)
	}
	t.Setenv("RELAY_MAX_MEMORY_BYTES", "66")
	t.Setenv("RELAY_EVICTION_POLICY", "allkeys-lru")
	if _, err := Load(); err != nil {
		t.Fatalf("load allkeys-lru policy: %v", err)
	}
	t.Setenv("RELAY_EVICTION_POLICY", "unknown")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "unsupported eviction_policy") {
		t.Fatalf("unsupported eviction policy error = %v", err)
	}
}
