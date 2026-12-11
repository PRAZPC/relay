package persistence

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestAOFRepairsIncompleteTailAndResumesSequence(t *testing.T) {
	for _, tc := range []struct {
		name string
		size int
	}{
		{"header", headerSize - 1},
		{"payload", headerSize + 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := testLog(t, "first", "unfinished")
			firstSize := int64(headerSize + len("first"))
			if err := os.Truncate(path, firstSize+int64(tc.size)); err != nil {
				t.Fatal(err)
			}
			var replayed []string
			apply := func(data []byte) error {
				replayed = append(replayed, string(data))
				return nil
			}
			aof, err := OpenAOF(path, 1024, apply)
			if err != nil {
				t.Fatal(err)
			}
			sequence, appendErr := aof.Append([]byte("replacement"))
			if err := aof.Close(); err != nil {
				t.Fatal(err)
			}
			if appendErr != nil || sequence != 2 {
				t.Fatalf("append after recovery = (%d, %v), want (2, nil)", sequence, appendErr)
			}
			if !reflect.DeepEqual(replayed, []string{"first"}) {
				t.Fatalf("first replay = %q", replayed)
			}
			replayed = nil
			aof, err = OpenAOF(path, 1024, apply)
			if err != nil {
				t.Fatal(err)
			}
			defer aof.Close()
			if !reflect.DeepEqual(replayed, []string{"first", "replacement"}) {
				t.Fatalf("second replay = %q", replayed)
			}
		})
	}
}

func TestAOFRejectsCompleteCorruptRecords(t *testing.T) {
	for _, offset := range []int{16, headerSize} {
		path := testLog(t, "committed")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		// Alter the length (without updating its checksum) or the payload.
		data[offset] ^= 0x40
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		aof, err := OpenAOF(path, 1024, func([]byte) error {
			t.Fatal("corrupt record was applied")
			return nil
		})
		if err == nil {
			aof.Close()
			t.Fatalf("open accepted corruption at byte %d", offset)
		}
		after, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(after, data) {
			t.Fatalf("recovery modified a corrupt log: %v", err)
		}
	}
}

func TestAOFRejectsConcurrentOpen(t *testing.T) {
	path := testLog(t, "entry")
	apply := func([]byte) error { return nil }
	first, err := OpenAOF(path, 1024, apply)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := OpenAOF(path, 1024, apply)
	if err == nil {
		second.Close()
		t.Fatal("a second writer acquired the same log")
	}
	if _, err := first.Append([]byte("next")); err != nil {
		t.Fatalf("first writer stopped working: %v", err)
	}
}

func testLog(t *testing.T, payloads ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "relay.aof")
	aof, err := OpenAOF(path, 1024, func([]byte) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	defer aof.Close()
	for _, payload := range payloads {
		if _, err := aof.Append([]byte(payload)); err != nil {
			t.Fatal(err)
		}
	}
	return path
}
