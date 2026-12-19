package server

import (
	"strconv"
	"time"

	"github.com/PRAZPC/relay/internal/engine"
	"github.com/PRAZPC/relay/internal/protocol"
)

type replicationStatus struct {
	state       string
	applied     int64
	head        int64
	lag         int64
	lastSuccess int64
}

func (s *Server) recordReplicaPoll(cursor engine.ReplicationCursor, head int64, pollErr error, now time.Time) {
	status := replicationStatus{
		state: "loading", applied: -1, head: -1, lag: -1, lastSuccess: -1,
	}
	if previous := s.replicaStatus.Load(); previous != nil {
		status.lastSuccess = previous.lastSuccess
	}
	if cursor.Generation != "" {
		status.applied = cursor.Offset
	}
	if s.replica.Load() != nil {
		switch {
		case pollErr != nil:
			status.state = "stale"
		case head < 0 || status.applied < 0:
			status.state = "ready"
		default:
			status.head = head
			status.lag = head - status.applied
			status.state = "catching_up"
			if status.lag == 0 {
				status.state = "caught_up"
			}
		}
	}
	if pollErr == nil {
		status.lastSuccess = now.UnixMilli()
	}
	s.replicaStatus.Store(&status)
}

func (s *Server) replicationStatus(db *engine.Engine) protocol.Frame {
	role := s.cfg.Role
	if role == "" {
		role = "standalone"
	}
	status := replicationStatus{
		state: "ready", applied: -1, head: -1, lag: -1, lastSuccess: -1,
	}
	switch role {
	case "replica":
		status.state = "loading"
		if observed := s.replicaStatus.Load(); observed != nil {
			status = *observed
		}
	case "primary":
		position := db.ReplicationPosition()
		if position.Generation != "" {
			status.head = position.Offset
		}
	}
	bulk := func(value string) protocol.Frame {
		return protocol.Frame{Type: '$', Value: []byte(value)}
	}
	number := func(value int64) protocol.Frame {
		return protocol.Frame{Type: ':', Value: []byte(strconv.FormatInt(value, 10))}
	}
	return protocol.Frame{Type: '*', Array: []protocol.Frame{
		bulk("role"), bulk(role),
		bulk("state"), bulk(status.state),
		bulk("applied_offset_bytes"), number(status.applied),
		bulk("primary_offset_bytes"), number(status.head),
		bulk("lag_bytes"), number(status.lag),
		bulk("last_success_unix_ms"), number(status.lastSuccess),
	}}
}
