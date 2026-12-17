package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/relayproj/relay/internal/eviction"
)

func TestMSetBatchAndEvictionsRecoverTogether(t *testing.T) {
	for _, tc := range []struct {
		name string
		torn bool
	}{
		{"complete", false},
		{"incomplete", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "relay.aof")
			e, err := OpenEngine(path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = e.Close() })
			e.ConfigureMemory(198, eviction.POLICY_NO_EVICTION)
			for _, key := range []string{"a", "b", "c"} {
				if _, err := e.Execute("SET", []string{key, "v"}); err != nil {
					t.Fatal(err)
				}
			}
			batch := []string{"a", "longer", "d", "v"}
			if _, err := e.Execute("MSET", batch); err != errMemoryLimit {
				t.Fatalf("MSET at budget = %v", err)
			}
			assertStringValues(t, e, map[string]string{"a": "v", "b": "v", "c": "v"}, "d")
			e.ConfigureMemory(198, eviction.POLICY_ALLKEYS_LRU)
			if _, err := e.Execute("MSET", batch); err != nil {
				t.Fatal(err)
			}
			assertStringValues(t, e, map[string]string{"a": "longer", "d": "v"}, "b", "c")
			if err := e.Close(); err != nil {
				t.Fatal(err)
			}
			if tc.torn {
				info, err := os.Stat(path)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.Truncate(path, info.Size()-1); err != nil {
					t.Fatal(err)
				}
			}
			recovered, err := OpenEngine(path)
			if err != nil {
				t.Fatal(err)
			}
			defer recovered.Close()
			if tc.torn {
				assertStringValues(t, recovered, map[string]string{"a": "v", "b": "v", "c": "v"}, "d")
			} else {
				assertStringValues(t, recovered, map[string]string{"a": "longer", "d": "v"}, "b", "c")
			}
		})
	}
}

func assertStringValues(t *testing.T, e *Engine, live map[string]string, missing ...string) {
	t.Helper()
	for key, want := range live {
		reply, err := e.Execute("GET", []string{key})
		if err != nil || reply.Value == nil || string(reply.Value) != want {
			t.Errorf("GET %q = %q, %v, want %q", key, reply.Value, err, want)
		}
	}
	for _, key := range missing {
		reply, err := e.Execute("GET", []string{key})
		if err != nil || reply.Value != nil {
			t.Errorf("GET %q = %q, %v, want null", key, reply.Value, err)
		}
	}
}
