package server

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/PRAZPC/relay/internal/engine"
	"github.com/PRAZPC/relay/internal/protocol"
)

func TestReplicaCursorAdvancesOnlyAfterCompleteRecord(t *testing.T) {
	replica := engine.NewEngine()
	cursor := engine.ReplicationCursor{Generation: "test", Offset: 10}

	makeRecord := func(key, value string) []byte {
		t.Helper()
		var record bytes.Buffer
		encoder := protocol.NewEncoder(&record)
		if err := encoder.WriteArray(bulkFrames([]string{"SET", key, value})); err != nil {
			t.Fatal(err)
		}
		if err := encoder.Flush(); err != nil {
			t.Fatal(err)
		}
		return record.Bytes()
	}

	first := makeRecord("first", "written")
	large := string(bytes.Repeat([]byte{0xff}, syncChunkBytes+1))
	second := makeRecord("second", large)
	var stream bytes.Buffer
	encoder := protocol.NewEncoder(&stream)
	appendHeader := func(next int64, length int) {
		t.Helper()
		if err := encoder.WriteSimpleString(fmt.Sprintf("NEXT %d %d", next, length)); err != nil {
			t.Fatal(err)
		}
	}
	appendHeader(50, len(first))
	if err := sendBulks(encoder, first); err != nil {
		t.Fatal(err)
	}
	appendHeader(100, len(second))
	if err := sendBulks(encoder, second[:syncChunkBytes]); err != nil {
		t.Fatal(err)
	}
	if err := receiveTail(protocol.NewParser(&stream), replica, &cursor, 100); err == nil {
		t.Fatal("interrupted stream reported success")
	}
	if cursor.Offset != 50 {
		t.Fatalf("cursor advanced to %d before the final chunk", cursor.Offset)
	}
	if reply, err := replica.Execute("EXISTS", []string{"first", "second"}); err != nil || string(reply.Value) != "1" {
		t.Fatalf("unexpected state after interruption: %+v, %v", reply, err)
	}

	stream.Reset()
	encoder = protocol.NewEncoder(&stream)
	appendHeader(100, len(second))
	if err := sendBulks(encoder, second); err != nil {
		t.Fatal(err)
	}
	if err := encoder.WriteSimpleString("END"); err != nil {
		t.Fatal(err)
	}
	if err := encoder.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := receiveTail(protocol.NewParser(&stream), replica, &cursor, 100); err != nil {
		t.Fatal(err)
	}
	reply, err := replica.Execute("GET", []string{"second"})
	if err != nil || cursor.Offset != 100 || string(reply.Value) != large {
		t.Fatalf("resume failed: cursor=%d value size=%d error=%v", cursor.Offset, len(reply.Value), err)
	}
}
