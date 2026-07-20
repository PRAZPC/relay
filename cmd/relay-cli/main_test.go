package main

import (
	"testing"
)

func TestBuildCommand(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		want  int
	}{
		{
			name: "simple ping",
			args: []string{"ping"},
			want: 1,
		},
		{
			name: "set command",
			args: []string{"set", "mykey", "myvalue"},
			want: 3,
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
		})
	}
}