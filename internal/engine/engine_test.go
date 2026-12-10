package engine

import "testing"

func TestExecuteBasicCommands(t *testing.T) {
	e := NewEngine()
	tests := []struct {
		name string
		cmd  string
		args []string
		kind byte
		want string
	}{
		{name: "ping", cmd: "ping", kind: '+', want: "PONG"},
		{name: "ping echo", cmd: "PING", args: []string{"relay"}, kind: '$', want: "relay"},
		{name: "set", cmd: "SET", args: []string{"Key", "MiXeD Value"}, kind: '+', want: "OK"},
		{name: "get", cmd: "GET", args: []string{"Key"}, kind: '$', want: "MiXeD Value"},
		{name: "exists", cmd: "EXISTS", args: []string{"Key"}, kind: ':', want: "1"},
		{name: "del", cmd: "DEL", args: []string{"Key", "missing"}, kind: ':', want: "1"},
		{name: "missing get", cmd: "GET", args: []string{"Key"}, kind: '$', want: ""},
		{name: "missing exists", cmd: "EXISTS", args: []string{"Key"}, kind: ':', want: "0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := e.Execute(tt.cmd, tt.args)
			if err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if got.Type != tt.kind || string(got.Value) != tt.want {
				t.Fatalf("Execute() = (%q, %q), want (%q, %q)", got.Type, got.Value, tt.kind, tt.want)
			}
		})
	}
}

func TestExecuteRejectsUnknownCommandAndWrongArity(t *testing.T) {
	e := NewEngine()
	for _, tc := range []struct {
		cmd  string
		args []string
	}{
		{cmd: "NOPE"},
		{cmd: "GET"},
		{cmd: "SET", args: []string{"key"}},
		{cmd: "PING", args: []string{"a", "b"}},
		{cmd: "DEL"},
		{cmd: "EXISTS"},
	} {
		if _, err := e.Execute(tc.cmd, tc.args); err == nil {
			t.Errorf("Execute(%q, %v) expected an error", tc.cmd, tc.args)
		}
	}
}
