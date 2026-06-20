// Package server implements the TCP server and connection lifecycle for Relay.
package server

import (
	"context"
	"fmt"
	"net"
	"time"

	relayconfig "github.com/relayproj/relay/internal/config"
)

// Server represents a Relay node that handles TCP connections and commands.
type Server struct {
	cfg      *relayconfig.Config
	listener net.Listener
	done     chan struct{}
}

// New creates a new Relay server with the given configuration.
func New(cfg *relayconfig.Config) *Server {
	return &Server{
		cfg:  cfg,
		done: make(chan struct{}),
	}
}

// Run starts the server and begins accepting connections.
func (s *Server) Run(ctx context.Context) error {
	// Create TCP listener
	listener, err := net.Listen("tcp", s.cfg.ListenAddr)
	if err != nil {
		return fmt.Errorf("failed to bind to %s: %w", s.cfg.ListenAddr, err)
	}
	s.listener = listener

	// Accept connections
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			// Set deadline to allow periodic context checking
			s.listener.SetDeadline(time.Now().Add(time.Second))
			conn, err := s.listener.Accept()
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					continue // Deadline timeout, check context
				}
				return fmt.Errorf("accept error: %w", err)
			}
			go s.handleConnection(conn)
		}
	}
}

// handleConnection processes a single client connection.
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	remoteAddr := conn.RemoteAddr().String()
	clientConn := &ClientConnection{
		Conn: conn,
		Addr: remoteAddr,
	}

	// Set read/write deadlines
	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetWriteDeadline(time.Now().Add(15 * time.Second))

	// TODO: Implement full connection lifecycle handling
	// This includes:
	// - Protocol parsing
	// - Command execution
	// - Response writing
	// - Ping/pong keep-alive

	_ = clientConn // Placeholder for now
}

// Stop gracefully shuts down the server.
func (s *Server) Stop() {
	close(s.done)
	if s.listener != nil {
		s.listener.Close()
	}
}

// IsStopped returns true if the server has been stopped.
func (s *Server) IsStopped() bool {
	select {
	case <-s.done:
		return true
	default:
		return false
	}
}

// ClientConnection represents a client connection to the server.
type ClientConnection struct {
	net.Conn
	Addr string
}

// WriteResponse writes a response to the client connection.
func (c *ClientConnection) WriteResponse(data []byte) error {
	_, err := c.Conn.Write(data)
	return err
}