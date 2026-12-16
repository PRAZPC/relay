package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/relayproj/relay/internal/config"
)

func TestCompactOverTCPAndRecoverAfterProcessKill(t *testing.T) {
	dir := t.TempDir()
	addr, kill := startPersistentProcess(t, dir)
	command := connectForCommand(t, addr)
	if reply := command("RPUSH", "queue", "first"); string(reply.Value) != "1" {
		t.Fatalf("RPUSH before compaction = %+v", reply)
	}
	if reply := command("COMPACT"); reply.Type != '+' || string(reply.Value) != "OK" {
		t.Fatalf("COMPACT = %+v", reply)
	}
	if reply := command("RPUSH", "queue", "second"); string(reply.Value) != "2" {
		t.Fatalf("RPUSH after compaction = %+v", reply)
	}
	kill()

	addr, _ = startPersistentProcess(t, dir)
	command = connectForCommand(t, addr)
	reply := command("LRANGE", "queue", "0", "-1")
	if len(reply.Array) != 2 || string(reply.Array[0].Value) != "first" || string(reply.Array[1].Value) != "second" {
		t.Fatalf("LRANGE after forced restart = %+v", reply)
	}
}

func TestCompactionRunsInBackgroundAtThreshold(t *testing.T) {
	dir := t.TempDir()
	srv, cancel, done := startConfiguredTestServer(t, &config.Config{
		ListenAddr: "127.0.0.1:0",
		DataDir:    dir,
		Persistence: config.PersistenceConfig{
			AOFEnabled: true, AOFRewriteThresholdBytes: 1,
		},
	})
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	command := connectForCommand(t, srv.Addr().String())
	for _, args := range [][]string{{"SET", "throwaway", strings.Repeat("x", 4096)}, {"DEL", "throwaway"}} {
		if reply := command(args...); reply.Type == '-' {
			t.Fatalf("%s = %+v", args[0], reply)
		}
	}
	path := filepath.Join(dir, "relay.aof")
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		info, err := os.Stat(path)
		if err == nil && info.Size() < 1024 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("background compaction did not shrink the log")
}
