// Package server implements the TCP server and connection lifecycle for Relay.
package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"time"

	relayconfig "github.com/relayproj/relay/internal/config"
	"github.com/relayproj/relay/internal/engine"
	"github.com/relayproj/relay/internal/eviction"
	"github.com/relayproj/relay/internal/protocol"
)

const (
	readTimeout  = 60 * time.Second
	writeTimeout = 15 * time.Second
)

// Server represents a Relay node that handles TCP connections and commands.
type Server struct {
	cfg *relayconfig.Config

	mu        sync.Mutex
	listener  net.Listener
	clients   map[net.Conn]struct{}
	stopped   chan struct{}
	stopOnce  sync.Once
	clientsWG sync.WaitGroup
}

// New creates a new Relay server with the given configuration.
func New(cfg *relayconfig.Config) *Server {
	return &Server{
		cfg:     cfg,
		clients: make(map[net.Conn]struct{}),
		stopped: make(chan struct{}),
	}
}

// Run starts the server and begins accepting connections until canceled or stopped.
func (s *Server) Run(ctx context.Context) (runErr error) {
	listener, err := net.Listen("tcp", s.cfg.ListenAddr)
	if err != nil {
		return fmt.Errorf("failed to bind to %s: %w", s.cfg.ListenAddr, err)
	}
	defer listener.Close()

	var db *engine.Engine
	if s.cfg.Persistence.AOFEnabled {
		db, err = engine.OpenEngine(filepath.Join(s.cfg.DataDir, "relay.aof"))
		if err != nil {
			return err
		}
	} else {
		db = engine.NewEngine()
	}
	db.ConfigureMemory(s.cfg.MaxMemoryBytes, eviction.EvictionPolicy(s.cfg.EvictionPolicy))
	defer func() { runErr = errors.Join(runErr, db.Close()) }()
	maintenanceCtx, stopMaintenance := context.WithCancel(ctx)
	expiryDone := make(chan struct{})
	go func() {
		defer close(expiryDone)
		db.RunExpiration(maintenanceCtx)
	}()
	compactionDone := make(chan struct{})
	go func() {
		defer close(compactionDone)
		db.RunCompaction(maintenanceCtx, time.Duration(s.cfg.Persistence.SnapshotIntervalSeconds)*time.Second,
			s.cfg.Persistence.AOFRewriteThresholdBytes)
	}()
	defer func() {
		stopMaintenance()
		<-expiryDone
		<-compactionDone
	}()

	s.mu.Lock()
	s.listener = listener
	select {
	case <-s.stopped:
		s.mu.Unlock()
		_ = listener.Close()
		return nil
	default:
	}
	s.mu.Unlock()

	stopOnCancel := context.AfterFunc(ctx, s.Stop)
	defer stopOnCancel()

	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				s.closeClientsAndWait()
				return nil
			case <-s.stopped:
				s.closeClientsAndWait()
				return nil
			default:
				s.closeClientsAndWait()
				return fmt.Errorf("accept error: %w", err)
			}
		}

		s.mu.Lock()
		select {
		case <-s.stopped:
			s.mu.Unlock()
			_ = conn.Close()
			continue
		default:
		}
		s.clients[conn] = struct{}{}
		s.clientsWG.Add(1)
		s.mu.Unlock()
		go s.handleConnection(conn, db)
	}
}

// Addr returns the actual listener address after Run has started.
func (s *Server) Addr() net.Addr {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listener == nil {
		return nil
	}
	return s.listener.Addr()
}

func (s *Server) handleConnection(conn net.Conn, db *engine.Engine) {
	defer s.clientsWG.Done()
	defer func() {
		s.mu.Lock()
		delete(s.clients, conn)
		s.mu.Unlock()
		_ = conn.Close()
	}()

	parser := protocol.NewParser(conn)
	encoder := protocol.NewEncoder(conn)
	for {
		if err := conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
			return
		}
		request, err := parser.ParseNext()
		if err != nil {
			if !errors.Is(err, io.EOF) {
				_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
				_ = encoder.WriteError("ERR protocol error: " + err.Error())
				_ = encoder.Flush()
			}
			return
		}

		response := executeRequest(db, request)
		if err := conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
			return
		}
		if err := writeFrame(encoder, response); err != nil {
			return
		}
		if err := encoder.Flush(); err != nil {
			return
		}
		if isQuit(request) {
			return
		}
	}
}

func executeRequest(db *engine.Engine, request protocol.Frame) protocol.Frame {
	args, err := protocol.CommandArgs(request)
	if err != nil {
		return errorFrame("ERR " + err.Error())
	}

	command := strings.ToUpper(args[0])
	if command == "QUIT" {
		if len(args) != 1 {
			return errorFrame("ERR wrong number of arguments for 'QUIT' command")
		}
		return protocol.Frame{Type: '+', Value: []byte("OK")}
	}
	response, err := db.Execute(command, args[1:])
	if err != nil {
		return errorFrame("ERR " + err.Error())
	}
	return response
}

func writeFrame(encoder *protocol.Encoder, frame protocol.Frame) error {
	switch frame.Type {
	case '+':
		return encoder.WriteSimpleString(string(frame.Value))
	case '-':
		return encoder.WriteError(string(frame.Value))
	case ':':
		var value int64
		if _, err := fmt.Sscan(string(frame.Value), &value); err != nil {
			return err
		}
		return encoder.WriteInteger(value)
	case '$':
		return encoder.WriteBulkString(frame.Value)
	case '*':
		return encoder.WriteArray(frame.Array)
	default:
		return fmt.Errorf("unsupported response frame type %q", frame.Type)
	}
}

func errorFrame(message string) protocol.Frame {
	return protocol.Frame{Type: '-', Value: []byte(message)}
}

func isQuit(request protocol.Frame) bool {
	return request.Type == '*' && len(request.Array) > 0 &&
		request.Array[0].Type == '$' && strings.EqualFold(string(request.Array[0].Value), "QUIT")
}

// Stop gracefully closes the listener and active connections.
func (s *Server) Stop() {
	s.stopOnce.Do(func() {
		close(s.stopped)
		s.mu.Lock()
		if s.listener != nil {
			_ = s.listener.Close()
		}
		for conn := range s.clients {
			_ = conn.Close()
		}
		s.mu.Unlock()
	})
}

func (s *Server) closeClientsAndWait() {
	s.mu.Lock()
	for conn := range s.clients {
		_ = conn.Close()
	}
	s.mu.Unlock()
	s.clientsWG.Wait()
}

// IsStopped reports whether Stop has been called.
func (s *Server) IsStopped() bool {
	select {
	case <-s.stopped:
		return true
	default:
		return false
	}
}
