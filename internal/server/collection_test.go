package server

import (
	"reflect"
	"strconv"
	"testing"
)

func TestCollectionsOverTCP(t *testing.T) {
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
		{[]string{"LPUSH", "list", "a", "b"}, ':', "2"},
		{[]string{"RPUSH", "list", "c"}, ':', "3"},
		{[]string{"LLEN", "list"}, ':', "3"},
		{[]string{"LPOP", "list"}, '$', "b"},
		{[]string{"TYPE", "list"}, '+', "list"},
		{[]string{"GET", "list"}, '-', "ERR wrong type"},
		{[]string{"SADD", "set", "z", "a", "a"}, ':', "2"},
		{[]string{"SISMEMBER", "set", "a"}, ':', "1"},
		{[]string{"SREM", "set", "z"}, ':', "1"},
		{[]string{"SCARD", "set"}, ':', "1"},
		{[]string{"HSET", "hash", "z", "v", "a", ""}, ':', "2"},
		{[]string{"HEXISTS", "hash", "a"}, ':', "1"},
		{[]string{"HGET", "hash", "z"}, '$', "v"},
		{[]string{"HDEL", "hash", "z"}, ':', "1"},
		{[]string{"HLEN", "hash"}, ':', "1"},
		{[]string{"ZADD", "scores", "2", "b", "2", "a", "3.5", "c"}, ':', "3"},
		{[]string{"ZRANK", "scores", "b"}, ':', "1"},
		{[]string{"ZSCORE", "scores", "c"}, '$', "3.5"},
		{[]string{"ZADD", "scores", "3", "d", "NaN", "e"}, '-', "ERR score must be a finite number"},
		{[]string{"ZREM", "scores", "c"}, ':', "1"},
		{[]string{"ZCARD", "scores"}, ':', "2"},
	} {
		frame := command(tc.args...)
		if frame.Type != tc.kind || string(frame.Value) != tc.want {
			t.Fatalf("%v returned (%q, %q), want (%q, %q)", tc.args, frame.Type, frame.Value, tc.kind, tc.want)
		}
	}
	for _, tc := range []struct {
		args []string
		want []string
	}{
		{[]string{"LRANGE", "list", "0", "-1"}, []string{"a", "c"}},
		{[]string{"RPOP", "list", "2"}, []string{"c", "a"}},
		{[]string{"LRANGE", "list", "0", "-1"}, []string{}},
		{[]string{"SMEMBERS", "set"}, []string{"a"}},
		{[]string{"HGETALL", "hash"}, []string{"a", ""}},
		{[]string{"ZRANGE", "scores", "0", "-1", "withscores"}, []string{"a", "2", "b", "2"}},
	} {
		frame := command(tc.args...)
		got := make([]string, 0, len(frame.Array))
		for _, element := range frame.Array {
			if element.Type != '$' || element.Value == nil {
				t.Fatalf("%v returned an unexpected element: %+v", tc.args, element)
			}
			got = append(got, string(element.Value))
		}
		if frame.Type != '*' || frame.Array == nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%v returned %v, want %v", tc.args, got, tc.want)
		}
	}
	fields := command("HMGET", "hash", "a", "missing", "a").Array
	if len(fields) != 3 || fields[0].Value == nil || fields[1].Value != nil || fields[2].Value == nil {
		t.Fatalf("HMGET should distinguish missing fields from empty values: %+v", fields)
	}
}

func TestCollectionWriteKeepsTTLThroughRestart(t *testing.T) {
	dataDir := t.TempDir()
	address, kill := startPersistentProcess(t, dataDir)
	command := connectForCommand(t, address)
	for _, args := range [][]string{{"HSET", "hash", "a", "binary\x00\xff"}, {"EXPIRE", "hash", "600"}, {"HSET", "hash", "b", "value"}} {
		if frame := command(args...); frame.Type != ':' || string(frame.Value) != "1" {
			t.Fatalf("%v returned %+v", args, frame)
		}
	}
	kill()
	address, _ = startPersistentProcess(t, dataDir)
	command = connectForCommand(t, address)
	if frame := command("HGET", "hash", "a"); string(frame.Value) != "binary\x00\xff" {
		t.Fatalf("binary field did not recover: %+v", frame)
	}
	if frame := command("HGET", "hash", "b"); string(frame.Value) != "value" {
		t.Fatalf("second field did not recover: %+v", frame)
	}
	frame := command("TTL", "hash")
	seconds, err := strconv.Atoi(string(frame.Value))
	if err != nil || seconds < 1 || seconds >= 600 {
		t.Fatalf("deadline did not recover: %+v", frame)
	}
}
