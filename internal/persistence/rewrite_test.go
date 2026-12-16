package persistence

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestIncompleteRewriteKeepsOriginalLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "relay.aof")
	var recovered []string
	apply := func(data []byte) error {
		recovered = append(recovered, string(data))
		return nil
	}
	log, err := OpenAOF(path, 1024, apply)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := log.Append([]byte("first")); err != nil {
		t.Fatal(err)
	}
	injected := errors.New("snapshot interrupted")
	err = log.Rewrite(func(write func([]byte) error) error {
		if err := write([]byte("discarded")); err != nil {
			return err
		}
		return injected
	})
	if !errors.Is(err, injected) {
		t.Fatalf("rewrite error = %v", err)
	}
	if _, err := log.Append([]byte("second")); err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	log, err = OpenAOF(path, 1024, apply)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	if len(recovered) != 2 || recovered[0] != "first" || recovered[1] != "second" {
		t.Fatalf("recovered %q", recovered)
	}
}
