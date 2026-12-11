package server

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/relayproj/relay/internal/config"
	"github.com/relayproj/relay/internal/protocol"
)

func TestServerRejectsCorruptAOFBeforeBecomingReady(t *testing.T) {
	dataDir := t.TempDir()
	path := filepath.Join(dataDir, "relay.aof")
	if err := os.WriteFile(path, make([]byte, 64), 0600); err != nil {
		t.Fatal(err)
	}
	srv := New(&config.Config{
		ListenAddr:  "127.0.0.1:0",
		DataDir:     dataDir,
		Persistence: config.PersistenceConfig{AOFEnabled: true, AOFSync: "always"},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := srv.Run(ctx)
	if err == nil || !strings.Contains(err.Error(), "invalid record magic or version") || srv.Addr() != nil {
		t.Fatalf("startup returned %v with address %v", err, srv.Addr())
	}
}

func TestServerRecoversAcknowledgedWritesAfterProcessKill(t *testing.T) {
	dataDir := t.TempDir()
	address, kill := startPersistentProcess(t, dataDir)
	command := connectForCommand(t, address)
	for _, request := range [][]string{
		{"SET", "removed", "old"},
		{"SET", "binary\x00key", "value\xff\r\n"},
		{"SET", "empty", ""},
	} {
		if got := command(request...); got.Type != '+' || string(got.Value) != "OK" {
			t.Fatalf("SET reply = %+v", got)
		}
	}
	if got := command("DEL", "removed", "missing"); got.Type != ':' || string(got.Value) != "1" {
		t.Fatalf("DEL reply = %+v", got)
	}
	kill()

	address, _ = startPersistentProcess(t, dataDir)
	command = connectForCommand(t, address)
	if got := command("GET", "removed"); got.Type != '$' || got.Value != nil {
		t.Fatalf("deleted key reappeared: %+v", got)
	}
	if got := command("GET", "binary\x00key"); got.Type != '$' || string(got.Value) != "value\xff\r\n" {
		t.Fatalf("binary key/value did not survive: %+v", got)
	}
	if got := command("GET", "empty"); got.Type != '$' || got.Value == nil || len(got.Value) != 0 {
		t.Fatalf("empty value was not recovered: %+v", got)
	}
	if got := command("SET", "new", "after restart"); got.Type != '+' {
		t.Fatalf("SET after restart = %+v", got)
	}
}

func TestPersistentServerProcess(t *testing.T) {
	dataDir := os.Getenv("RELAY_TEST_AOF_DIR")
	if dataDir == "" {
		return
	}
	srv, _, done := startConfiguredTestServer(t, &config.Config{
		ListenAddr: "127.0.0.1:0",
		DataDir:    dataDir,
		Persistence: config.PersistenceConfig{
			AOFEnabled: true,
			AOFSync:    "always",
		},
	})
	fmt.Println(srv.Addr())
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func startPersistentProcess(t *testing.T, dataDir string) (string, func()) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestPersistentServerProcess$")
	cmd.Env = append(os.Environ(), "RELAY_TEST_AOF_DIR="+dataDir)
	cmd.Stderr = os.Stderr
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var stopOnce sync.Once
	kill := func() {
		stopOnce.Do(func() {
			if err := cmd.Process.Kill(); err != nil {
				t.Errorf("kill test server: %v", err)
			}
			_ = cmd.Wait()
		})
	}
	t.Cleanup(kill)
	ready := make(chan string, 1)
	go func() {
		scanner := bufio.NewScanner(output)
		scanner.Scan()
		ready <- scanner.Text()
	}()
	select {
	case address := <-ready:
		if _, _, err := net.SplitHostPort(address); err != nil {
			t.Fatalf("test server did not announce a valid address: %q", address)
		}
		return address, kill
	case <-time.After(20 * time.Second):
		t.Fatal("test server did not start")
		return "", nil
	}
}

func connectForCommand(t *testing.T, address string) func(...string) protocol.Frame {
	t.Helper()
	conn, err := net.DialTimeout("tcp", address, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	encoder := protocol.NewEncoder(conn)
	parser := protocol.NewParser(conn)
	return func(args ...string) protocol.Frame {
		t.Helper()
		if err := conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
			t.Fatal(err)
		}
		if err := encoder.WriteArray(bulkFrames(args)); err != nil {
			t.Fatal(err)
		}
		if err := encoder.Flush(); err != nil {
			t.Fatal(err)
		}
		frame, err := parser.ParseNext()
		if err != nil {
			t.Fatal(err)
		}
		return frame
	}
}
