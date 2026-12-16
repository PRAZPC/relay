package server

import (
	"testing"

	"github.com/relayproj/relay/internal/config"
)

func TestEvictionPoliciesOverTCP(t *testing.T) {
	for _, tc := range []struct {
		policy       string
		volatileKeys []string
		victim       string
	}{
		{"allkeys-lru", nil, "a"},
		{"allkeys-lfu", nil, "b"},
		{"volatile-lru", []string{"b", "c"}, "b"},
		{"volatile-lfu", []string{"a", "c"}, "a"},
		{"volatile-lru", nil, ""},
	} {
		t.Run(tc.policy+"-victim-"+tc.victim, func(t *testing.T) {
			srv, cancel, done := startConfiguredTestServer(t, &config.Config{
				ListenAddr:     "127.0.0.1:0",
				MaxMemoryBytes: 198,
				EvictionPolicy: tc.policy,
			})
			t.Cleanup(func() {
				cancel()
				if err := <-done; err != nil {
					t.Error(err)
				}
			})
			command := connectForCommand(t, srv.Addr().String())
			keys := []string{"a", "b", "c"}
			for _, key := range keys {
				if reply := command("SET", key, "v"); reply.Type != '+' {
					t.Fatalf("SET %s = %+v", key, reply)
				}
			}
			for _, key := range tc.volatileKeys {
				if reply := command("EXPIRE", key, "600"); string(reply.Value) != "1" {
					t.Fatalf("EXPIRE %s = %+v", key, reply)
				}
			}
			for _, key := range []string{"a", "a", "b", "c", "c", "c"} {
				if reply := command("GET", key); string(reply.Value) != "v" {
					t.Fatalf("GET %s = %+v", key, reply)
				}
			}
			reply := command("SET", "d", "v")
			if tc.victim == "" {
				if reply.Type != '-' || string(reply.Value) != "ERR memory limit exceeded" {
					t.Fatalf("SET without eligible victims = %+v", reply)
				}
			} else if reply.Type != '+' {
				t.Fatalf("SET with an eligible victim = %+v", reply)
			}
			for _, key := range keys {
				reply := command("GET", key)
				if reply.Type != '$' || (reply.Value == nil) != (key == tc.victim) {
					t.Errorf("GET %s = %+v, expected victim %q", key, reply, tc.victim)
				}
			}
		})
	}
}
