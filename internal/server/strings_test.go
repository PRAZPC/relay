package server

import (
	"strconv"
	"testing"
)

func TestExpandedStringCommandsOverTCP(t *testing.T) {
	srv, cancel, done := startTestServer(t)
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	command := connectForCommand(t, srv.Addr().String())
	for _, tc := range []struct {
		args []string
		kind byte
		want string
	}{
		{[]string{"INCR", "counter"}, ':', "1"},
		{[]string{"DECR", "counter"}, ':', "0"},
		{[]string{"DECR", "new-counter"}, ':', "-1"},
		{[]string{"APPEND", "binary", "\x00\xff"}, ':', "2"},
		{[]string{"APPEND", "binary", "\x01"}, ':', "3"},
		{[]string{"STRLEN", "binary"}, ':', "3"},
		{[]string{"GET", "binary"}, '$', "\x00\xff\x01"},
		{[]string{"STRLEN", "missing"}, ':', "0"},
		{[]string{"SET", "limit", "9223372036854775807"}, '+', "OK"},
		{[]string{"INCR", "limit"}, '-', "ERR value is not an integer or out of range"},
		{[]string{"GET", "limit"}, '$', "9223372036854775807"},
		{[]string{"SET", "floor", "-9223372036854775808"}, '+', "OK"},
		{[]string{"DECR", "floor"}, '-', "ERR value is not an integer or out of range"},
		{[]string{"INCR", "binary"}, '-', "ERR value is not an integer or out of range"},
		{[]string{"MSET", "first", "old", "empty", "", "first", "new"}, '+', "OK"},
		{[]string{"MSET", "first", "bad", "unpaired"}, '-', "ERR wrong number of arguments for 'MSET' command"},
		{[]string{"LPUSH", "list", "v"}, ':', "1"},
		{[]string{"APPEND", "list", "v"}, '-', "ERR wrong type"},
		{[]string{"SET", "ttl", "8", "NX", "EX", "600"}, '+', "OK"},
		{[]string{"SET", "ttl", "9", "NX"}, '$', ""},
		{[]string{"SET", "missing", "9", "XX", "PX", "600000"}, '$', ""},
		{[]string{"INCR", "ttl"}, ':', "9"},
		{[]string{"SET", "ttl", "wrong", "PX", "0"}, '-', "ERR SET expiration must be positive"},
	} {
		reply := command(tc.args...)
		if reply.Type != tc.kind || string(reply.Value) != tc.want || (tc.kind == '$' && tc.want == "" && reply.Value != nil) {
			t.Fatalf("%v = (%q, %q), want (%q, %q)", tc.args, reply.Type, reply.Value, tc.kind, tc.want)
		}
	}
	reply := command("MGET", "first", "missing", "empty", "first", "list")
	if reply.Type != '*' || len(reply.Array) != 5 || string(reply.Array[0].Value) != "new" ||
		reply.Array[1].Value != nil || reply.Array[2].Value == nil || len(reply.Array[2].Value) != 0 ||
		string(reply.Array[3].Value) != "new" || reply.Array[4].Value != nil {
		t.Fatalf("MGET = %+v", reply)
	}
	if ttl, err := strconv.Atoi(string(command("TTL", "ttl").Value)); err != nil || ttl < 1 || ttl > 600 {
		t.Fatalf("TTL after INCR = %d, %v", ttl, err)
	}
	if reply := command("MSET", "ttl", "persistent"); reply.Type != '+' {
		t.Fatalf("MSET = %+v", reply)
	}
	if reply := command("TTL", "ttl"); string(reply.Value) != "-1" {
		t.Fatalf("TTL after MSET = %+v", reply)
	}
}

func TestStringWritesRecoverAfterCompactionAndProcessKill(t *testing.T) {
	dir := t.TempDir()
	addr, kill := startPersistentProcess(t, dir)
	command := connectForCommand(t, addr)
	if reply := command("SET", "counter", "10", "PX", "600000"); reply.Type != '+' {
		t.Fatalf("SET = %+v", reply)
	}
	if reply := command("COMPACT"); reply.Type != '+' {
		t.Fatalf("COMPACT = %+v", reply)
	}
	if reply := command("DECR", "counter"); string(reply.Value) != "9" {
		t.Fatalf("DECR = %+v", reply)
	}
	if reply := command("MSET", "binary", "\x00", "second", ""); reply.Type != '+' {
		t.Fatalf("MSET = %+v", reply)
	}
	if reply := command("APPEND", "binary", "\xff"); string(reply.Value) != "2" {
		t.Fatalf("APPEND = %+v", reply)
	}
	kill()
	addr, _ = startPersistentProcess(t, dir)
	command = connectForCommand(t, addr)
	reply := command("MGET", "binary", "second", "counter")
	if len(reply.Array) != 3 || string(reply.Array[0].Value) != "\x00\xff" ||
		reply.Array[1].Value == nil || string(reply.Array[2].Value) != "9" {
		t.Fatalf("MGET after restart = %+v", reply)
	}
	if ttl, err := strconv.Atoi(string(command("PTTL", "counter").Value)); err != nil || ttl < 1 || ttl > 600000 {
		t.Fatalf("PTTL after restart = %d, %v", ttl, err)
	}
}
