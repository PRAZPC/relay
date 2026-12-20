package server

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/PRAZPC/relay/internal/config"
	"github.com/PRAZPC/relay/internal/protocol"
	"github.com/PRAZPC/relay/pkg/relayclient"
)

func TestPubSubOverTCP(t *testing.T) {
	const password = "test-pubsub"
	srv, stop, done := startConfiguredTestServer(t, &config.Config{ListenAddr: "127.0.0.1:0", Password: password})
	t.Cleanup(func() {
		stop()
		if err := <-done; err != nil {
			t.Errorf("server error: %v", err)
		}
	})
	newSubscriber := func() (net.Conn, func(...string), func() protocol.Frame) {
		t.Helper()
		conn, err := net.DialTimeout("tcp", srv.Addr().String(), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		encoder, parser := protocol.NewEncoder(conn), protocol.NewParser(conn)
		return conn, func(args ...string) {
				t.Helper()
				if err := encoder.WriteArray(bulkFrames(args)); err != nil {
					t.Fatal(err)
				}
				if err := encoder.Flush(); err != nil {
					t.Fatal(err)
				}
			}, func() protocol.Frame {
				t.Helper()
				frame, err := parser.ParseNext()
				if err != nil {
					t.Fatal(err)
				}
				return frame
			}
	}
	check := func(frame protocol.Frame, types string, values ...string) {
		t.Helper()
		if frame.Type != '*' || len(frame.Array) != len(values) {
			t.Fatalf("received %+v, want %q", frame, values)
		}
		for i, field := range frame.Array {
			if field.Type != types[i] || string(field.Value) != values[i] {
				t.Fatalf("array field %d = %q %q, want %q %q", i, field.Type, field.Value, types[i], values[i])
			}
		}
	}
	conn, send, read := newSubscriber()
	send("SUBSCRIBE", "alerts")
	if frame := read(); frame.Type != '-' || !strings.HasPrefix(string(frame.Value), "NOAUTH") {
		t.Fatalf("unauthenticated subscription: %+v", frame)
	}
	send("AUTH", password)
	if frame := read(); frame.Type != '+' || string(frame.Value) != "OK" {
		t.Fatalf("AUTH reply: %+v", frame)
	}
	send("SUBSCRIBE", "alerts", "other", "alerts")
	check(read(), "$$:", "subscribe", "alerts", "1")
	check(read(), "$$:", "subscribe", "other", "2")
	check(read(), "$$:", "subscribe", "alerts", "2")
	send("PSUBSCRIBE", "alert*")
	check(read(), "$$:", "psubscribe", "alert*", "3")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	publisher, err := relayclient.Dial(ctx, srv.Addr().String(), relayclient.Options{Password: password})
	if err != nil {
		t.Fatal(err)
	}
	defer publisher.Close()
	publish := func(channel, value, count string) {
		t.Helper()
		if reply, err := publisher.Do(ctx, "PUBLISH", channel, value); err != nil || reply.Type != ':' || string(reply.Value) != count {
			t.Fatalf("publish %q: reply %+v, error %v, want %s deliveries", channel, reply, err, count)
		}
	}
	payload := "\x00binary\r\npayload"
	publish("alerts", payload, "2")
	check(read(), "$$$", "message", "alerts", payload)
	check(read(), "$$$$", "pmessage", "alert*", "alerts", payload)
	send("GET", "key")
	if frame := read(); frame.Type != '-' {
		t.Fatalf("subscribed client accepted GET: %+v", frame)
	}
	send("PING")
	if frame := read(); frame.Type != '+' || string(frame.Value) != "PONG" {
		t.Fatalf("subscribed PING reply: %+v", frame)
	}
	send("UNSUBSCRIBE")
	check(read(), "$$:", "unsubscribe", "alerts", "2")
	check(read(), "$$:", "unsubscribe", "other", "1")
	publish("alerts", "pattern-only", "1")
	check(read(), "$$$$", "pmessage", "alert*", "alerts", "pattern-only")
	send("PUNSUBSCRIBE")
	check(read(), "$$:", "punsubscribe", "alert*", "0")
	publish("alerts", "ignored", "0")
	send("SET", "key", "after unsubscribe")
	if frame := read(); frame.Type != '+' || string(frame.Value) != "OK" {
		t.Fatalf("ordinary commands did not resume: %+v", frame)
	}
	send("SUBSCRIBE", "alerts")
	check(read(), "$$:", "subscribe", "alerts", "1")
	_ = conn.Close()
	for {
		reply, err := publisher.Do(ctx, "PUBLISH", "alerts", "cleanup check")
		if err != nil {
			t.Fatalf("disconnect cleanup: %v", err)
		}
		if string(reply.Value) == "0" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
}
