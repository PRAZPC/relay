// Package server implements the TCP server and connection lifecycle for Relay.
package server

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	relayconfig "github.com/PRAZPC/relay/internal/config"
	"github.com/PRAZPC/relay/internal/engine"
	"github.com/PRAZPC/relay/internal/eviction"
	"github.com/PRAZPC/relay/internal/protocol"
	"github.com/PRAZPC/relay/internal/pubsub"
	"github.com/PRAZPC/relay/internal/transaction"
)

const (
	readTimeout  = 60 * time.Second
	writeTimeout = 15 * time.Second
)

// Server represents a Relay node that handles TCP connections and commands.
type Server struct {
	cfg *relayconfig.Config

	mu            sync.Mutex
	listener      net.Listener
	clients       map[net.Conn]struct{}
	stopped       chan struct{}
	stopOnce      sync.Once
	clientsWG     sync.WaitGroup
	replica       atomic.Pointer[engine.Engine]
	promoted      atomic.Pointer[engine.Engine]
	replicaStatus atomic.Pointer[replicationStatus]
	snapshotBusy  atomic.Bool
	hub           *pubsub.Hub
}

// New creates a new Relay server with the given configuration.
func New(cfg *relayconfig.Config) *Server {
	return &Server{
		cfg:     cfg,
		clients: make(map[net.Conn]struct{}),
		stopped: make(chan struct{}),
		hub:     pubsub.New(),
	}
}

// Run starts the server and begins accepting connections until canceled or stopped.
func (s *Server) Run(ctx context.Context) (runErr error) {
	if err := s.cfg.ValidateTopology(); err != nil {
		return err
	}
	tlsConfig, err := s.tlsConfig()
	if err != nil {
		return err
	}
	promotedPath, err := s.recoverPromotionPath()
	if err != nil {
		return err
	}
	var replicaTLS *tls.Config
	if promotedPath == "" {
		replicaTLS, err = s.replicaTLS()
		if err != nil {
			return err
		}
	}
	listener, err := net.Listen("tcp", s.cfg.ListenAddr)
	if err != nil {
		return fmt.Errorf("failed to bind to %s: %w", s.cfg.ListenAddr, err)
	}
	if tlsConfig != nil {
		listener = tls.NewListener(listener, tlsConfig)
	}
	defer listener.Close()

	var db *engine.Engine
	if s.cfg.Persistence.AOFEnabled && replicaTLS == nil {
		path := promotedPath
		if path == "" {
			path = filepath.Join(s.cfg.DataDir, "relay.aof")
		}
		db, err = engine.OpenEngine(path)
		if err != nil {
			return err
		}
	} else {
		db = engine.NewEngine()
	}
	db.ConfigureMemory(s.cfg.MaxMemoryBytes, eviction.EvictionPolicy(s.cfg.EvictionPolicy))
	if promotedPath != "" {
		s.promoted.Store(db)
	}
	defer func() {
		if promoted := s.promoted.Load(); promoted != nil && promoted != db {
			runErr = errors.Join(runErr, promoted.Close())
		}
		runErr = errors.Join(runErr, db.Close())
	}()
	maintenanceCtx, stopMaintenance := context.WithCancel(ctx)
	maintenanceDone := make(chan struct{})
	go func() {
		defer close(maintenanceDone)
		active := db
		if replicaTLS != nil {
			active = s.runReplica(maintenanceCtx, replicaTLS)
			if active == nil {
				return
			}
		}
		expiryDone := make(chan struct{})
		go func() {
			defer close(expiryDone)
			active.RunExpiration(maintenanceCtx)
		}()
		active.RunCompaction(maintenanceCtx, time.Duration(s.cfg.Persistence.SnapshotIntervalSeconds)*time.Second,
			s.cfg.Persistence.AOFRewriteThresholdBytes)
		<-expiryDone
	}()
	defer func() {
		stopMaintenance()
		<-maintenanceDone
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
	var tx transaction.ConnectionState
	defer tx.Reset()
	var subscriber *pubsub.Subscriber
	defer func() {
		if subscriber != nil {
			s.hub.Close(subscriber)
		}
	}()
	authenticated := s.cfg.Password == ""
	credential := sha256.Sum256([]byte(s.cfg.Password))
	for {
		subscribed := subscriber != nil && subscriber.Count() > 0
		deadline := time.Time{}
		if !subscribed {
			deadline = time.Now().Add(readTimeout)
		}
		if err := conn.SetReadDeadline(deadline); err != nil {
			return
		}
		request, err := s.readClientRequest(conn, parser, encoder, subscriber, subscribed)
		if err != nil {
			if !errors.Is(err, io.EOF) {
				_ = sendClientFrames(conn, encoder, errorFrame("ERR protocol error: "+err.Error()))
			}
			return
		}

		args, err := protocol.CommandArgs(request)
		var response protocol.Frame
		if err != nil {
			if tx.Active {
				tx.Reject()
			}
			response = errorFrame("ERR " + err.Error())
		} else {
			args[0] = strings.ToUpper(args[0])
			switch {
			case subscribed && !subscriptionCommand(args[0]) && args[0] != "PING" && args[0] != "QUIT":
				response = errorFrame("ERR command unavailable while subscribed")
			case args[0] == "AUTH" && !tx.Active:
				tx.Unwatch()
				response = handleAuth(args, credential, &authenticated, s.cfg.Password != "")
			case !authenticated && args[0] != "QUIT":
				response = errorFrame("NOAUTH authentication required")
			case args[0] == "QUIT" && len(args) == 1:
				response = executeRequest(db, args)
			case tx.Active || transactionCommand(args[0]):
				role, active := s.nodeRole(db)
				if role == "replica" || len(s.cfg.ClusterNodes) != 0 {
					response = errorFrame("ERR transactions unavailable on this node")
					break
				}
				response = executeTransactionCommand(active, &tx, args)
			case subscriptionCommand(args[0]) || args[0] == "PUBLISH":
				role, _ := s.nodeRole(db)
				if role == "replica" || len(s.cfg.ClusterNodes) != 0 {
					response = errorFrame("ERR Pub/Sub unavailable on replicas or static clusters")
					break
				}
				if subscriber == nil && args[0] != "PUBLISH" {
					subscriber = pubsub.NewSubscriber(s.cfg.Protocol.MaxClientOutputBytes)
				}
				if err := sendClientFrames(conn, encoder, s.pubSubCommand(subscriber, args)...); err != nil {
					return
				}
				continue
			case args[0] == "REPLSYNC" || args[0] == "REPLSYNCINFO":
				role, active := s.nodeRole(db)
				switch {
				case role != "primary" || (len(args) != 3 && (len(args) != 1 || args[0] != "REPLSYNC")):
					response = errorFrame("ERR invalid replication request")
				case !s.snapshotBusy.CompareAndSwap(false, true):
					response = errorFrame("BUSY replication checkpoint in progress")
				default:
					_ = s.serveCheckpoint(conn, encoder, active, args)
					s.snapshotBusy.Store(false)
					return
				}
			default:
				response = s.executeNodeRequest(db, args)
			}
		}
		if err := sendClientFrames(conn, encoder, response); err != nil {
			return
		}
		if len(args) == 1 && args[0] == "QUIT" {
			return
		}
	}
}

func (s *Server) nodeRole(db *engine.Engine) (string, *engine.Engine) {
	if promoted := s.promoted.Load(); promoted != nil {
		return "primary", promoted
	}
	return s.cfg.Role, db
}

func (s *Server) executeNodeRequest(db *engine.Engine, args []string) protocol.Frame {
	role, db := s.nodeRole(db)
	if args[0] == "REPLPREPARE" {
		return s.preparePromotion(args)
	}
	if args[0] == "REPLSTATUS" {
		if len(args) != 1 {
			return errorFrame("ERR wrong number of arguments for 'REPLSTATUS' command")
		}
		return s.replicationStatus(role, db)
	}
	if response := s.clusterReply(args); response != nil {
		return *response
	}
	if role == "replica" {
		if !replicaRead(args[0]) {
			return errorFrame("READONLY replica accepts read commands")
		}
		switch args[0] {
		case "PING", "QUIT":
		default:
			db = s.replica.Load()
			if db == nil {
				db = s.promoted.Load()
			}
			if db == nil {
				return errorFrame("LOADING replica is waiting for its first checkpoint")
			}
		}
	}
	return executeRequest(db, args)
}

func executeRequest(db *engine.Engine, args []string) protocol.Frame {
	command := args[0]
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

func (s *Server) tlsConfig() (*tls.Config, error) {
	if s.cfg.TLS.CertFile == "" && s.cfg.TLS.KeyFile == "" {
		return nil, nil
	}
	cert, err := tls.LoadX509KeyPair(s.cfg.TLS.CertFile, s.cfg.TLS.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("load Relay TLS certificate: %w", err)
	}
	return &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}, nil
}

func handleAuth(args []string, credential [sha256.Size]byte, authenticated *bool, required bool) protocol.Frame {
	if len(args) != 2 {
		return errorFrame("ERR wrong number of arguments for 'AUTH' command")
	}
	if !required {
		return errorFrame("ERR authentication is disabled")
	}
	supplied := sha256.Sum256([]byte(args[1]))
	*authenticated = subtle.ConstantTimeCompare(supplied[:], credential[:]) == 1
	if !*authenticated {
		return errorFrame("WRONGPASS invalid password")
	}
	return protocol.Frame{Type: '+', Value: []byte("OK")}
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
