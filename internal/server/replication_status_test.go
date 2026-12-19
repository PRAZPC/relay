package server

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/PRAZPC/relay/internal/config"
	"github.com/PRAZPC/relay/internal/engine"
	"github.com/PRAZPC/relay/internal/protocol"
	"github.com/PRAZPC/relay/pkg/relayclient"
)

func TestReplicaPollReportsLagAndStaleState(t *testing.T) {
	s := New(&config.Config{Role: "replica"})
	cursor := engine.ReplicationCursor{Generation: "current", Offset: 100}
	now := time.UnixMilli(1000)
	networkErr := errors.New("primary unreachable")

	s.recordReplicaPoll(engine.ReplicationCursor{}, -1, networkErr, now)
	if got := s.replicaStatus.Load(); got.state != "loading" || got.lastSuccess != -1 {
		t.Fatalf("status before first checkpoint = %+v", got)
	}
	s.replica.Store(engine.NewEngine())
	s.recordReplicaPoll(cursor, 160, nil, now)
	if got := s.replicaStatus.Load(); got.state != "catching_up" || got.lag != 60 ||
		got.applied != 100 || got.head != 160 || got.lastSuccess != 1000 {
		t.Fatalf("status while catching up = %+v", got)
	}
	cursor.Offset = 130
	s.recordReplicaPoll(cursor, 160, networkErr, now.Add(time.Second))
	if got := s.replicaStatus.Load(); got.state != "stale" || got.applied != 130 ||
		got.head != -1 || got.lag != -1 || got.lastSuccess != 1000 {
		t.Fatalf("status after interrupted poll = %+v", got)
	}
	s.recordReplicaPoll(engine.ReplicationCursor{}, -1, nil, now.Add(2*time.Second))
	if got := s.replicaStatus.Load(); got.state != "ready" || got.lag != -1 || got.lastSuccess != 3000 {
		t.Fatalf("status after a checkpoint without offsets = %+v", got)
	}
}

func TestReplicaFallsBackToPrimaryWithoutStatusSupport(t *testing.T) {
	files := testTLSFiles(t)
	cert, err := tls.LoadX509KeyPair(files.CertFile, files.KeyFile)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	done := make(chan error, 1)
	go func() {
		done <- func() error {
			conn, err := listener.Accept()
			if err != nil {
				return err
			}
			defer conn.Close()
			_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
			reader, writer := protocol.NewParser(conn), protocol.NewEncoder(conn)
			for _, step := range []struct {
				command string
				arity   int
				reply   string
			}{
				{"AUTH", 2, "OK"},
				{"REPLSYNCINFO", 3, "ERR unknown command 'REPLSYNCINFO'"},
				{"REPLSYNC", 3, "FULL - 0"},
			} {
				frame, err := reader.ParseNext()
				if err != nil {
					return err
				}
				args, err := protocol.CommandArgs(frame)
				if err != nil || len(args) != step.arity || args[0] != step.command {
					return fmt.Errorf("unexpected legacy primary request for %s: %v", step.command, err)
				}
				if step.command == "REPLSYNCINFO" {
					err = writer.WriteError(step.reply)
				} else {
					err = writer.WriteSimpleString(step.reply)
				}
				if err != nil {
					return err
				}
				if err := writer.Flush(); err != nil {
					return err
				}
			}
			if err := engine.NewEngine().ExportCheckpoint(func(data []byte) error {
				return writer.WriteBulkString(data)
			}); err != nil {
				return err
			}
			if err := writer.WriteSimpleString("END"); err != nil {
				return err
			}
			return writer.Flush()
		}()
	}()

	s := New(&config.Config{
		Role: "replica", Password: "test",
		Replication: config.ReplicationConfig{PrimaryAddr: listener.Addr().String()},
	})
	clientTLS, err := relayclient.TLSWithCA(files.CertFile)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var cursor engine.ReplicationCursor
	head := int64(-1)
	if err := s.refreshReplica(ctx, clientTLS, &cursor, &head); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if s.replica.Load() == nil || head != -1 {
		t.Fatalf("legacy sync reported head %d or missed checkpoint", head)
	}
}
