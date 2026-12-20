package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/PRAZPC/relay/internal/engine"
	"github.com/PRAZPC/relay/internal/eviction"
)

var errPrimaryUnreachable = errors.New("primary TCP connection failed")

const promotedAOFName = "relay-promoted.aof"

func (s *Server) recoverPromotionPath() (string, error) {
	if s.cfg.DataDir == "" {
		return "", nil
	}
	path := filepath.Join(s.cfg.DataDir, promotedAOFName)
	if _, err := os.Lstat(path); err == nil {
		if !s.cfg.Persistence.AOFEnabled || (s.cfg.Role != "replica" && s.cfg.Role != "primary") {
			return "", fmt.Errorf("%s requires the replica or primary role with AOF enabled", path)
		}
		return path, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if s.cfg.Replication.FailoverAfterMs > 0 {
		manualPath := filepath.Join(s.cfg.DataDir, "relay.aof")
		if _, err := os.Lstat(manualPath); err == nil {
			return "", fmt.Errorf("automatic failover cannot start with an existing %s", manualPath)
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	return "", nil
}

func (s *Server) fencePrimary(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	command := s.cfg.Replication.FenceCommand
	args := append(append([]string(nil), command[1:]...), s.cfg.Replication.PrimaryAddr)
	cmd := exec.CommandContext(ctx, command[0], args...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("fencing command failed: %w", err)
	}
	return ctx.Err()
}

func (s *Server) promoteReplica(ctx context.Context, ticks <-chan time.Time) *engine.Engine {
	path := filepath.Join(s.cfg.DataDir, promotedAOFName)
	checkpointSaved := false
	for ctx.Err() == nil {
		var err error
		if !checkpointSaved {
			err = s.replica.Load().SavePromotionCheckpoint(path)
			checkpointSaved = err == nil
		}
		if checkpointSaved && ctx.Err() == nil {
			var db *engine.Engine
			db, err = engine.OpenEngine(path)
			if err == nil {
				db.ConfigureMemory(s.cfg.MaxMemoryBytes, eviction.EvictionPolicy(s.cfg.EvictionPolicy))
				s.promoted.Store(db)
				s.replica.Store(nil)
				slog.Info("Relay replica promoted to primary", "aof", path)
				return db
			}
		}
		if err != nil {
			slog.Error("Relay automatic promotion failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticks:
		}
	}
	return nil
}
