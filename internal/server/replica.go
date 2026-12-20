package server

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/PRAZPC/relay/internal/engine"
	"github.com/PRAZPC/relay/internal/protocol"
	"github.com/PRAZPC/relay/pkg/relayclient"
)

func (s *Server) runReplica(ctx context.Context, tlsConfig *tls.Config) *engine.Engine {
	interval := time.Duration(s.cfg.Replication.HeartbeatMs) * time.Millisecond
	if interval <= 0 {
		interval = time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	var cursor engine.ReplicationCursor
	var unreachableSince time.Time
	failoverAfter := time.Duration(s.cfg.Replication.FailoverAfterMs) * time.Millisecond
	for ctx.Err() == nil {
		head := int64(-1)
		err := s.refreshReplica(ctx, tlsConfig, &cursor, &head)
		now := time.Now()
		s.recordReplicaPoll(cursor, head, err, now)
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			slog.Warn("Relay replica sync failed", "error", err)
		}
		if failoverAfter == 0 || !errors.Is(err, errPrimaryUnreachable) || s.replica.Load() == nil {
			unreachableSince = time.Time{}
		} else if unreachableSince.IsZero() {
			unreachableSince = now
		} else if now.Sub(unreachableSince) >= failoverAfter {
			if err := s.fencePrimary(ctx); err == nil {
				slog.Info("Relay automatic failover fenced primary", "primary", s.cfg.Replication.PrimaryAddr)
				return s.promoteReplica(ctx, ticker.C)
			} else if ctx.Err() == nil {
				slog.Warn("Relay automatic failover could not fence primary", "error", err)
				unreachableSince = time.Now()
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
	return nil
}

func (s *Server) refreshReplica(parent context.Context, tlsConfig *tls.Config, cursor *engine.ReplicationCursor, head *int64) error {
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	address := s.cfg.Replication.PrimaryAddr
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	var dialer net.Dialer
	transport, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		var dnsErr *net.DNSError
		if parent.Err() == nil && !errors.As(err, &dnsErr) {
			return fmt.Errorf("%w: %w", errPrimaryUnreachable, err)
		}
		return err
	}
	defer transport.Close()
	stop := context.AfterFunc(ctx, func() { _ = transport.Close() })
	defer stop()
	if tlsConfig.ServerName == "" {
		tlsConfig = tlsConfig.Clone()
		tlsConfig.ServerName = host
	}
	conn := tls.Client(transport, tlsConfig)
	if err := conn.HandshakeContext(ctx); err != nil {
		return err
	}
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	writer, reader := protocol.NewEncoder(conn), protocol.NewParser(conn)
	reply, err := replicationCommand(writer, reader, "AUTH", s.cfg.Password)
	if err != nil {
		return err
	}
	if reply.Type != '+' || string(reply.Value) != "OK" {
		return errors.New("primary rejected replica authentication")
	}
	generation := cursor.Generation
	if generation == "" {
		generation = "-"
	}
	offset := strconv.FormatInt(cursor.Offset, 10)
	withStatus := true
	reply, err = replicationCommand(writer, reader, "REPLSYNCINFO", generation, offset)
	if err != nil {
		return err
	}
	if reply.Type == '-' && string(reply.Value) == "ERR unknown command 'REPLSYNCINFO'" {
		withStatus = false
		reply, err = replicationCommand(writer, reader, "REPLSYNC", generation, offset)
		if err != nil {
			return err
		}
	}
	fields := strings.Fields(string(reply.Value))
	if reply.Type != '+' || len(fields) != 3 {
		// Older primaries only accept the argument-free checkpoint request.
		if reply.Type == '-' && string(reply.Value) == "ERR REPLSYNC requires a primary and no arguments" {
			reply, err := replicationCommand(writer, reader, "REPLSYNC")
			if err != nil {
				return err
			}
			if reply.Type == '+' && string(reply.Value) == "RELAY-SNAPSHOT" {
				return s.receiveCheckpoint(reader, engine.ReplicationCursor{}, cursor)
			}
		}
		return errors.New("invalid primary sync reply")
	}
	position, err := parseReplicationCursor(fields[1], fields[2])
	if err != nil {
		return err
	}
	if withStatus {
		report, err := reader.ParseNext()
		if err != nil {
			return err
		}
		reported, err := strconv.ParseInt(string(report.Value), 10, 64)
		if err != nil || report.Type != ':' || (position.Generation == "" && reported != -1) ||
			(position.Generation != "" && (reported < position.Offset || (fields[0] == "FULL" && reported != position.Offset))) {
			return errors.New("invalid primary AOF head")
		}
		*head = reported
	}
	switch fields[0] {
	case "FULL":
		return s.receiveCheckpoint(reader, position, cursor)
	case "DELTA":
		replica := s.replica.Load()
		if position != *cursor || replica == nil {
			*cursor = engine.ReplicationCursor{}
			return errors.New("primary returned an unexpected incremental cursor")
		}
		return receiveTail(reader, replica, cursor, *head)
	default:
		return errors.New("unknown primary sync mode")
	}
}

func replicationCommand(writer *protocol.Encoder, reader *protocol.Parser, command ...string) (protocol.Frame, error) {
	args := make([]protocol.Frame, len(command))
	for i, arg := range command {
		args[i] = protocol.Frame{Type: '$', Value: []byte(arg)}
	}
	if err := writer.WriteArray(args); err != nil {
		return protocol.Frame{}, err
	}
	if err := writer.Flush(); err != nil {
		return protocol.Frame{}, err
	}
	return reader.ParseNext()
}

func parseReplicationCursor(generation, rawOffset string) (engine.ReplicationCursor, error) {
	offset, err := strconv.ParseInt(rawOffset, 10, 64)
	if err != nil || offset < 0 || (generation != "-" && len(generation) != 32) ||
		(generation == "-" && offset != 0) {
		return engine.ReplicationCursor{}, errors.New("invalid replication cursor")
	}
	if generation == "-" {
		generation = ""
	}
	return engine.ReplicationCursor{Generation: generation, Offset: offset}, nil
}

func (s *Server) receiveCheckpoint(reader *protocol.Parser, position engine.ReplicationCursor, cursor *engine.ReplicationCursor) error {
	replica, err := engine.ImportCheckpoint(func() ([]byte, error) {
		reply, err := reader.ParseNext()
		if err == io.EOF {
			return nil, io.ErrUnexpectedEOF
		}
		if err != nil {
			return nil, err
		}
		if reply.Type == '+' && string(reply.Value) == "END" {
			return nil, io.EOF
		}
		if reply.Type != '$' || reply.Value == nil {
			return nil, errors.New("invalid primary checkpoint frame")
		}
		return reply.Value, nil
	})
	if err != nil {
		return err
	}
	s.replica.Store(replica)
	*cursor = position
	return nil
}

// One snapshot record can include a 1 MiB chunk plus its one-byte tag.
const syncChunkBytes = 1024*1024 + 1

func receiveTail(reader *protocol.Parser, replica *engine.Engine, cursor *engine.ReplicationCursor, head int64) error {
	for {
		header, err := reader.ParseNext()
		if err != nil {
			return err
		}
		if header.Type == '+' && string(header.Value) == "END" {
			return nil
		}
		fields := strings.Fields(string(header.Value))
		if header.Type != '+' || len(fields) != 3 || fields[0] != "NEXT" {
			return errors.New("invalid replication record")
		}
		next, offsetErr := strconv.ParseInt(fields[1], 10, 64)
		length, lengthErr := strconv.Atoi(fields[2])
		if offsetErr != nil || next <= cursor.Offset || (head >= 0 && next > head) || lengthErr != nil || length < 1 ||
			length > 4*protocol.MaxFrameBytes {
			return errors.New("invalid replication position or record size")
		}
		payload := make([]byte, 0, length)
		for len(payload) < length {
			chunk, err := reader.ParseNext()
			if err != nil {
				return err
			}
			if chunk.Type != '$' || len(chunk.Value) == 0 ||
				len(chunk.Value) > min(syncChunkBytes, length-len(payload)) {
				return errors.New("invalid replication record chunk")
			}
			payload = append(payload, chunk.Value...)
		}
		if err := replica.ApplyReplicatedMutation(payload); err != nil {
			*cursor = engine.ReplicationCursor{}
			return err
		}
		cursor.Offset = next
	}
}

func (s *Server) serveCheckpoint(conn net.Conn, enc *protocol.Encoder, db *engine.Engine, args []string) error {
	if err := conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	if len(args) == 1 {
		if err := enc.WriteSimpleString("RELAY-SNAPSHOT"); err != nil {
			return err
		}
		if err := db.ExportCheckpoint(func(payload []byte) error {
			return sendBulks(enc, payload)
		}); err != nil {
			return err
		}
	} else {
		cursor, err := parseReplicationCursor(args[1], args[2])
		if err != nil {
			if err := enc.WriteError("ERR invalid replication cursor"); err != nil {
				return err
			}
			return enc.Flush()
		}
		err = db.ExportReplication(cursor, func(full bool, position, head engine.ReplicationCursor) error {
			mode := "DELTA"
			if full {
				mode = "FULL"
			}
			generation := position.Generation
			if generation == "" {
				generation = "-"
			}
			if err := enc.WriteSimpleString(fmt.Sprintf("%s %s %d", mode, generation, position.Offset)); err != nil {
				return err
			}
			if args[0] == "REPLSYNCINFO" {
				offset := int64(-1)
				if head.Generation != "" {
					offset = head.Offset
				}
				return enc.WriteInteger(offset)
			}
			return nil
		}, func(payload []byte, offset int64) error {
			if offset > 0 {
				if err := enc.WriteSimpleString(fmt.Sprintf("NEXT %d %d", offset, len(payload))); err != nil {
					return err
				}
			}
			return sendBulks(enc, payload)
		})
		if err != nil {
			return err
		}
	}
	if err := enc.WriteSimpleString("END"); err != nil {
		return err
	}
	return enc.Flush()
}

func sendBulks(enc *protocol.Encoder, payload []byte) error {
	for len(payload) > 0 {
		size := min(syncChunkBytes, len(payload))
		if err := enc.WriteBulkString(payload[:size]); err != nil {
			return err
		}
		payload = payload[size:]
	}
	return enc.Flush()
}

func (s *Server) replicaTLS() (*tls.Config, error) {
	if s.cfg.Role != "replica" {
		return nil, nil
	}
	return relayclient.TLSWithCA(s.cfg.Replication.PrimaryCAFile)
}

func replicaRead(command string) bool {
	switch command {
	case "PING", "GET", "EXISTS", "TYPE", "TTL", "PTTL", "MGET", "STRLEN",
		"LRANGE", "LLEN", "SISMEMBER", "SMEMBERS", "SCARD", "HGET", "HMGET",
		"HGETALL", "HEXISTS", "HLEN", "ZSCORE", "ZRANK", "ZRANGE", "ZCARD",
		"VGET", "VSEARCH", "QUIT":
		return true
	default:
		return false
	}
}
