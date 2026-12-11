package engine

import (
	"path/filepath"
	"strconv"
	"sync"
	"testing"
)

func TestEngineKeepsMemoryStateWhenLogWriteFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "relay.aof")
	e, err := OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Execute("SET", []string{"key", "committed"}); err != nil {
		t.Fatal(err)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Execute("SET", []string{"key", "rejected"}); err == nil {
		t.Fatal("SET acknowledged after log closed")
	}
	if _, err := e.Execute("DEL", []string{"key"}); err == nil {
		t.Fatal("DEL acknowledged after log closed")
	}
	frame, err := e.Execute("GET", []string{"key"})
	if err != nil || string(frame.Value) != "committed" {
		t.Fatalf("GET after rejected writes = (%q, %v)", frame.Value, err)
	}
}

func TestEngineReplaysConcurrentWritesInMemoryOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "relay.aof")
	e, err := OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	var writers sync.WaitGroup
	for i := 0; i < 12; i++ {
		writers.Add(1)
		go func(value string) {
			defer writers.Done()
			if _, err := e.Execute("SET", []string{"key", value}); err != nil {
				t.Errorf("SET: %v", err)
			}
		}(strconv.Itoa(i))
	}
	writers.Wait()
	before, err := e.Execute("GET", []string{"key"})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	recovered, err := OpenEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	defer recovered.Close()
	after, err := recovered.Execute("GET", []string{"key"})
	if err != nil || string(after.Value) != string(before.Value) {
		t.Fatalf("GET after replay = (%q, %v), want %q", after.Value, err, before.Value)
	}
}
