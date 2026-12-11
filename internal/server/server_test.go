package server

import (
	"context"
	"io"
	"net"
	"testing"
	"time"

	"github.com/relayproj/relay/internal/config"
	"github.com/relayproj/relay/internal/protocol"
)

func TestServerExecutesAndPipelinesCommands(t *testing.T) {
	srv, cancel, done := startTestServer(t)
	defer func() {
		srv.Stop()
		cancel()
		if err := <-done; err != nil {
			t.Errorf("server Run() error = %v", err)
		}
	}()

	conn, err := net.DialTimeout("tcp", srv.Addr().String(), time.Second)
	if err != nil {
		t.Fatalf("dial server: %v", err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	enc := protocol.NewEncoder(conn)
	parser := protocol.NewParser(conn)

	requests := [][]string{
		{"PING"},
		{"SET", "MixedKey", "Mixed Case Value"},
		{"GET", "MixedKey"},
		{"SET", "binary", "\x00a\r\nb"},
		{"GET", "binary"},
		{"EXISTS", "MixedKey", "missing"},
		{"DEL", "MixedKey"},
		{"GET", "MixedKey"},
	}
	for _, request := range requests {
		if err := enc.WriteArray(bulkFrames(request)); err != nil {
			t.Fatalf("write request %v: %v", request, err)
		}
	}
	if err := enc.Flush(); err != nil {
		t.Fatalf("flush requests: %v", err)
	}

	want := []struct {
		typ   byte
		value string
	}{
		{'+', "PONG"},
		{'+', "OK"},
		{'$', "Mixed Case Value"},
		{'+', "OK"},
		{'$', "\x00a\r\nb"},
		{':', "1"},
		{':', "1"},
		{'$', ""},
	}
	for i, expected := range want {
		response, err := parser.ParseNext()
		if err != nil {
			t.Fatalf("read response %d: %v", i, err)
		}
		if response.Type != expected.typ || string(response.Value) != expected.value {
			t.Errorf("response %d = (%q, %q), want (%q, %q)", i, response.Type, response.Value, expected.typ, expected.value)
		}
	}
}

func TestServerReturnsCommandErrorsAndClosesOnQuit(t *testing.T) {
	srv, cancel, done := startTestServer(t)
	defer func() {
		srv.Stop()
		cancel()
		if err := <-done; err != nil {
			t.Errorf("server Run() error = %v", err)
		}
	}()

	conn, err := net.DialTimeout("tcp", srv.Addr().String(), time.Second)
	if err != nil {
		t.Fatalf("dial server: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	enc := protocol.NewEncoder(conn)
	parser := protocol.NewParser(conn)
	for _, request := range [][]string{{"SET", "only-key"}, {"MISSING"}, {"QUIT"}} {
		if err := enc.WriteArray(bulkFrames(request)); err != nil {
			t.Fatal(err)
		}
	}
	if err := enc.Flush(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		response, err := parser.ParseNext()
		if err != nil {
			t.Fatalf("read response %d: %v", i, err)
		}
		if response.Type != '-' {
			t.Errorf("response %d type = %q, want error", i, response.Type)
		}
	}
	quitResponse, err := parser.ParseNext()
	if err != nil || quitResponse.Type != '+' || string(quitResponse.Value) != "OK" {
		t.Fatalf("QUIT response = (%q, %q), error %v; want (+, OK)", quitResponse.Type, quitResponse.Value, err)
	}
	response, err := parser.ParseNext()
	if err != io.EOF {
		t.Errorf("read after QUIT error = %v (response %q), want EOF", err, response.Value)
	}
}

func TestServerStopUnblocksIdleClients(t *testing.T) {
	srv, cancel, done := startTestServer(t)
	conn, err := net.DialTimeout("tcp", srv.Addr().String(), time.Second)
	if err != nil {
		t.Fatalf("dial server: %v", err)
	}
	defer conn.Close()

	srv.Stop()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("server Run() error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not stop promptly")
	}
}

func startTestServer(t *testing.T) (*Server, context.CancelFunc, <-chan error) {
	t.Helper()
	return startConfiguredTestServer(t, &config.Config{ListenAddr: "127.0.0.1:0"})
}

func startConfiguredTestServer(t *testing.T, cfg *config.Config) (*Server, context.CancelFunc, <-chan error) {
	t.Helper()
	srv := New(cfg)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Run(ctx) }()
	deadline := time.Now().Add(2 * time.Second)
	for srv.Addr() == nil && time.Now().Before(deadline) {
		select {
		case err := <-done:
			cancel()
			t.Fatalf("server exited during startup: %v", err)
		case <-time.After(time.Millisecond):
		}
	}
	if srv.Addr() == nil {
		cancel()
		t.Fatal("server did not start listening")
	}
	return srv, cancel, done
}

func bulkFrames(values []string) []protocol.Frame {
	frames := make([]protocol.Frame, len(values))
	for i, value := range values {
		frames[i] = protocol.Frame{Type: '$', Value: []byte(value)}
	}
	return frames
}
