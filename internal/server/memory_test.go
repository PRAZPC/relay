package server

import (
	"testing"

	"github.com/relayproj/relay/internal/config"
)

func TestMemoryBudgetOverTCPAndAfterReplay(t *testing.T) {
	cfg := config.Config{
		ListenAddr:     "127.0.0.1:0",
		DataDir:        t.TempDir(),
		MaxMemoryBytes: 132,
		Persistence:    config.PersistenceConfig{AOFEnabled: true, AOFSync: "always"},
	}
	run := func(cfg config.Config, check func(string)) {
		t.Helper()
		srv, cancel, done := startConfiguredTestServer(t, &cfg)
		defer func() {
			cancel()
			if err := <-done; err != nil {
				t.Error(err)
			}
		}()
		check(srv.Addr().String())
	}

	run(cfg, func(addr string) {
		command := connectForCommand(t, addr)
		for _, key := range []string{"a", "b"} {
			if reply := command("SET", key, "v"); reply.Type != '+' {
				t.Fatalf("SET %s should fit: %+v", key, reply)
			}
		}
		for _, args := range [][]string{{"SET", "a", "vv"}, {"SET", "", ""}} {
			if reply := command(args...); reply.Type != '-' || string(reply.Value) != "ERR memory limit exceeded" {
				t.Fatalf("%v should exceed budget: %+v", args, reply)
			}
		}
		if reply := command("GET", "a"); string(reply.Value) != "v" {
			t.Fatalf("rejected replacement changed a: %+v", reply)
		}
	})
	cfg.MaxMemoryBytes = 66
	run(cfg, func(addr string) {
		command := connectForCommand(t, addr)
		if reply := command("EXISTS", "a", "b"); string(reply.Value) != "2" {
			t.Fatalf("lower budget lost recovered keys: %+v", reply)
		}
		if reply := command("GET", "a"); string(reply.Value) != "v" {
			t.Fatalf("replay applied a rejected replacement: %+v", reply)
		}
		if reply := command("EXISTS", ""); string(reply.Value) != "0" {
			t.Fatalf("replay applied a rejected write: %+v", reply)
		}
		if reply := command("SET", "a", ""); reply.Type != '+' {
			t.Fatalf("shrinking a recovered key should work: %+v", reply)
		}
		if reply := command("SET", "a", "v"); reply.Type != '-' {
			t.Fatalf("growth while still over budget should fail: %+v", reply)
		}
		if reply := command("DEL", "b"); string(reply.Value) != "1" {
			t.Fatalf("DEL should work over budget: %+v", reply)
		}
		if reply := command("SET", "a", "v"); reply.Type != '+' {
			t.Fatalf("DEL did not restore capacity: %+v", reply)
		}
	})
}
