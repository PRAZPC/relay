// Package relayclient provides a context-aware client for Relay.
package relayclient

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/PRAZPC/relay/internal/protocol"
)

// Reply is a Relay reply. A nil Value in a bulk reply represents a missing value.
type Reply = protocol.Frame

// CommandError is an error reply sent by Relay.
type CommandError string

func (e CommandError) Error() string { return string(e) }

// Options configures transport and authentication. TLS uses ordinary
// certificate verification unless explicitly overridden by the caller.
type Options struct {
	TLSConfig *tls.Config
	Password  string
}

type Client struct {
	conn   net.Conn
	gate   chan struct{}
	reader *protocol.Parser
	writer *protocol.Encoder
}

// NewClient opens a plain TCP connection.
func NewClient(addr string) (*Client, error) {
	return Dial(context.Background(), addr, Options{})
}

// Dial establishes a connection and authenticates when a password is supplied.
func Dial(ctx context.Context, addr string, options Options) (*Client, error) {
	var dialer net.Dialer
	var conn net.Conn
	var err error
	if options.TLSConfig != nil {
		tlsDialer := tls.Dialer{NetDialer: &dialer, Config: options.TLSConfig}
		conn, err = tlsDialer.DialContext(ctx, "tcp", addr)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return nil, err
	}
	client := &Client{
		conn: conn, gate: make(chan struct{}, 1),
		reader: protocol.NewParser(conn), writer: protocol.NewEncoder(conn),
	}
	if options.Password != "" {
		if _, err := client.Do(ctx, "AUTH", options.Password); err != nil {
			_ = client.Close()
			return nil, err
		}
	}
	return client, nil
}

func (c *Client) Close() error { return c.conn.Close() }

// Do sends one command. Concurrent callers share the connection in order of
// acquisition. A failed exchange closes it because reply alignment is uncertain.
func (c *Client) Do(ctx context.Context, command string, args ...string) (Reply, error) {
	if command == "" || len(args) >= protocol.MaxArguments {
		return Reply{}, errors.New("invalid Relay command or argument count")
	}
	parts := append([]string{command}, args...)
	total := 3 + len(strconv.Itoa(len(parts)))
	for _, part := range parts {
		if len(part) > protocol.MaxBulkBytes {
			return Reply{}, errors.New("Relay argument exceeds bulk-string limit")
		}
		total += 5 + len(strconv.Itoa(len(part))) + len(part)
		if total > protocol.MaxFrameBytes {
			return Reply{}, errors.New("Relay request exceeds frame limit")
		}
	}
	select {
	case c.gate <- struct{}{}:
		defer func() { <-c.gate }()
	case <-ctx.Done():
		return Reply{}, ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return Reply{}, err
	}
	deadline, _ := ctx.Deadline()
	if err := c.conn.SetDeadline(deadline); err != nil {
		return Reply{}, err
	}
	cancelled := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		_ = c.conn.SetDeadline(time.Now())
		close(cancelled)
	})
	defer func() {
		if !stop() {
			<-cancelled
		}
	}()
	reply, err := c.exchange(parts)
	if err != nil {
		_ = c.Close()
		if ctx.Err() != nil {
			return Reply{}, ctx.Err()
		}
		return Reply{}, err
	}
	if reply.Type == '-' {
		return Reply{}, CommandError(reply.Value)
	}
	return reply, nil
}

func (c *Client) exchange(parts []string) (Reply, error) {
	frames := make([]protocol.Frame, len(parts))
	for i, part := range parts {
		frames[i] = protocol.Frame{Type: '$', Value: []byte(part)}
	}
	if err := c.writer.WriteArray(frames); err != nil {
		return Reply{}, err
	}
	if err := c.writer.Flush(); err != nil {
		return Reply{}, err
	}
	return c.reader.ParseNext()
}

// Ping returns the server's reply to PING.
func (c *Client) Ping(ctx context.Context) (string, error) {
	reply, err := c.Do(ctx, "PING")
	if err == nil && reply.Type != '+' {
		err = fmt.Errorf("unexpected PING reply type %q", reply.Type)
	}
	return string(reply.Value), err
}

// Set stores a binary-safe value.
func (c *Client) Set(ctx context.Context, key string, value []byte) error {
	reply, err := c.Do(ctx, "SET", key, string(value))
	if err == nil && (reply.Type != '+' || string(reply.Value) != "OK") {
		return errors.New("unexpected SET reply")
	}
	return err
}

// Get returns the value and whether the key exists.
func (c *Client) Get(ctx context.Context, key string) ([]byte, bool, error) {
	reply, err := c.Do(ctx, "GET", key)
	if err == nil && reply.Type != '$' {
		err = fmt.Errorf("unexpected GET reply type %q", reply.Type)
	}
	return reply.Value, reply.Value != nil, err
}

// Del deletes keys and returns the number removed.
func (c *Client) Del(ctx context.Context, keys ...string) (int64, error) {
	return c.count(ctx, "DEL", keys)
}

// Exists returns the number of supplied keys that exist.
func (c *Client) Exists(ctx context.Context, keys ...string) (int64, error) {
	return c.count(ctx, "EXISTS", keys)
}

func (c *Client) count(ctx context.Context, command string, keys []string) (int64, error) {
	reply, err := c.Do(ctx, command, keys...)
	if err != nil {
		return 0, err
	}
	if reply.Type != ':' {
		return 0, fmt.Errorf("unexpected %s reply type %q", command, reply.Type)
	}
	return strconv.ParseInt(string(reply.Value), 10, 64)
}
