package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/relayproj/relay/internal/eviction"
)

func TestEvictionWriteRecoversAtomically(t *testing.T) {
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
			e.ConfigureMemory(198, eviction.POLICY_ALLKEYS_LRU)
			for _, key := range []string{"a", "b", "c"} {
				if _, err := e.Execute("SET", []string{key, "v"}); err != nil {
					t.Fatal(err)
				}
			}
			value := strings.Repeat("v", 40)
			if _, err := e.Execute("SET", []string{"d", value}); err != nil {
				t.Fatal(err)
			}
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
			for _, key := range []string{"a", "b", "c", "d"} {
				reply, err := recovered.Execute("GET", []string{key})
				missing := key == "d" && tc.torn || (key == "a" || key == "b") && !tc.torn
				if err != nil || (reply.Value == nil) != missing {
					t.Errorf("GET %s after replay = %+v, %v, want missing=%v", key, reply, err, missing)
				}
			}
		})
	}
}

func TestFailedEvictionWriteKeepsVictim(t *testing.T) {
	e, err := OpenEngine(filepath.Join(t.TempDir(), "relay.aof"))
	if err != nil {
		t.Fatal(err)
	}
	e.ConfigureMemory(66, eviction.POLICY_ALLKEYS_LRU)
	if _, err := e.Execute("SET", []string{"a", "v"}); err != nil {
		t.Fatal(err)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Execute("SET", []string{"b", "v"}); err != errPersistenceWrite {
		t.Fatalf("SET with a closed AOF = %v", err)
	}
	reply, err := e.Execute("EXISTS", []string{"a"})
	if err != nil || string(reply.Value) != "1" {
		t.Fatalf("failed write removed existing key: %+v, %v", reply, err)
	}
}
