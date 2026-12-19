package server

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/PRAZPC/relay/internal/protocol"
)

func (s *Server) preparePromotion(args []string) protocol.Frame {
	if len(args) != 2 || !strings.EqualFold(args[1], "FENCED") {
		return errorFrame("ERR use REPLPREPARE FENCED")
	}
	if s.cfg.Role != "replica" || s.promoted.Load() != nil || !s.cfg.Persistence.AOFEnabled || s.cfg.DataDir == "" {
		return errorFrame("ERR promotion requires a replica with AOF and a data directory")
	}
	if s.cfg.Replication.FailoverAfterMs > 0 {
		return errorFrame("ERR manual promotion is disabled while automatic failover is configured")
	}
	replica := s.replica.Load()
	if replica == nil {
		return errorFrame("LOADING replica is waiting for its first checkpoint")
	}
	if err := replica.SavePromotionCheckpoint(filepath.Join(s.cfg.DataDir, "relay.aof")); err != nil {
		if errors.Is(err, os.ErrExist) {
			return errorFrame("ERR promotion AOF already exists")
		}
		slog.Error("prepare replica promotion", "error", err)
		return errorFrame("ERR could not prepare promotion checkpoint")
	}
	return protocol.Frame{Type: '+', Value: []byte("OK")}
}
