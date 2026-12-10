package main

import (
	"testing"
)

func TestBuildCommand(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		want      int
		wantFirst string
		wantKey   string
		wantValue string
	}{
		{
			name:      "simple ping",
			args:      []string{"ping"},
			want:      1,
			wantFirst: "PING",
		},
		{
			name:      "set command",
			args:      []string{"set", "MyKey", "Mixed Case"},
			want:      3,
			wantFirst: "SET",
			wantKey:   "MyKey",
			wantValue: "Mixed Case",
		},
		{
			name: "empty args",
			args: []string{},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildCommand(tt.args)
			if len(got) != tt.want {
				t.Errorf("buildCommand() returned %d frames, want %d", len(got), tt.want)
			}
			if tt.want > 0 && string(got[0].Value) != tt.wantFirst {
				t.Errorf("command = %q, want %q", got[0].Value, tt.wantFirst)
			}
			if tt.wantKey != "" && string(got[1].Value) != tt.wantKey {
				t.Errorf("key = %q, want %q", got[1].Value, tt.wantKey)
			}
			if tt.wantValue != "" && string(got[2].Value) != tt.wantValue {
				t.Errorf("value = %q, want %q", got[2].Value, tt.wantValue)
			}
		})
	}
}
