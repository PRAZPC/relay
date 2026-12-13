package server

import (
	"strconv"
	"testing"
	"time"
)

func TestExpirationCommandsOverTCP(t *testing.T) {
	srv, cancel, done := startTestServer(t)
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	command := connectForCommand(t, srv.Addr().String())
	for _, tc := range []struct {
		request []string
		kind    byte
		value   string
	}{
		{[]string{"TTL", "key"}, ':', "-2"},
		{[]string{"EXPIRE", "key", "1"}, ':', "0"},
		{[]string{"SET", "key", "value"}, '+', "OK"},
		{[]string{"TTL", "key"}, ':', "-1"},
		{[]string{"PERSIST", "key"}, ':', "0"},
		{[]string{"EXPIRE", "key", "3600"}, ':', "1"},
		{[]string{"PERSIST", "key"}, ':', "1"},
		{[]string{"PTTL", "key"}, ':', "-1"},
		{[]string{"PEXPIRE", "key", "3600000"}, ':', "1"},
		{[]string{"SET", "key", "replacement"}, '+', "OK"},
		{[]string{"TTL", "key"}, ':', "-1"},
		{[]string{"PEXPIRE", "key", "bad"}, '-', ""},
		{[]string{"EXPIRE", "key", "9223372036854775807"}, '-', ""},
		{[]string{"PTTL"}, '-', ""},
		{[]string{"TTL", "key"}, ':', "-1"},
		{[]string{"PEXPIRE", "key", "0"}, ':', "1"},
		{[]string{"EXISTS", "key"}, ':', "0"},
	} {
		frame := command(tc.request...)
		if frame.Type != tc.kind || tc.kind != '-' && string(frame.Value) != tc.value {
			t.Errorf("%v returned (%q, %q), want (%q, %q)", tc.request, frame.Type, frame.Value, tc.kind, tc.value)
		}
	}
}

func TestExpirationKeepsItsDeadlineAcrossProcessRestart(t *testing.T) {
	dataDir := t.TempDir()
	address, kill := startPersistentProcess(t, dataDir)
	command := connectForCommand(t, address)
	for _, key := range []string{"live", "short"} {
		if reply := command("SET", key, "value"); reply.Type != '+' {
			t.Fatalf("SET %s = %+v", key, reply)
		}
	}
	if reply := command("EXPIRE", "live", "600"); string(reply.Value) != "1" {
		t.Fatalf("EXPIRE reply = %+v", reply)
	}
	if reply := command("PEXPIRE", "short", "100"); string(reply.Value) != "1" {
		t.Fatalf("PEXPIRE reply = %+v", reply)
	}
	before, err := strconv.ParseInt(string(command("PTTL", "live").Value), 10, 64)
	if err != nil || before <= 0 {
		t.Fatalf("PTTL before restart = %d, %v", before, err)
	}
	kill()
	time.Sleep(150 * time.Millisecond)

	address, _ = startPersistentProcess(t, dataDir)
	command = connectForCommand(t, address)
	after, err := strconv.ParseInt(string(command("PTTL", "live").Value), 10, 64)
	if err != nil || after <= 0 || after >= before {
		t.Fatalf("PTTL after restart = %d, %v, want positive and below %d", after, err, before)
	}
	if reply := command("PTTL", "short"); string(reply.Value) != "-2" {
		t.Fatalf("short key survived its deadline: %+v", reply)
	}
}
