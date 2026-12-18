package main

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/PRAZPC/relay/internal/protocol"
	"github.com/PRAZPC/relay/pkg/relayclient"
)

func TestRunCommandPreservesKeysAndValues(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	received := make(chan []string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		frame, err := protocol.NewParser(conn).ParseNext()
		if err != nil {
			return
		}
		args, err := protocol.CommandArgs(frame)
		if err != nil {
			return
		}
		received <- args
		enc := protocol.NewEncoder(conn)
		_ = enc.WriteSimpleString("OK")
		_ = enc.Flush()
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	client, err := relayclient.Dial(ctx, listener.Addr().String(), relayclient.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if reply, err := runCommand(client, []string{"set", "MyKey", "Mixed Case"}); err != nil || string(reply.Value) != "OK" {
		t.Fatalf("SET = %+v, %v", reply, err)
	}
	args := <-received
	if len(args) != 3 || args[0] != "SET" || args[1] != "MyKey" || args[2] != "Mixed Case" {
		t.Fatalf("server received %q", args)
	}
}
