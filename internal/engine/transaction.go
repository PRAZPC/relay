package engine

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/PRAZPC/relay/internal/protocol"
	"github.com/PRAZPC/relay/internal/storage"
	"github.com/PRAZPC/relay/internal/transaction"
)

const transactionRecordTag byte = 7

type transactionRecord struct{ payload []byte }

func (r *transactionRecord) append(payload []byte) error {
	if len(payload) > maxAOFRecordBytes-4-len(r.payload) {
		return errors.New("transaction exceeds the AOF record limit")
	}
	r.payload = binary.BigEndian.AppendUint32(r.payload, uint32(len(payload)))
	r.payload = append(r.payload, payload...)
	return nil
}

// WatchKeys registers watches at one point in the command stream.
func (e *Engine) WatchKeys(keys []string) []*storage.Watch {
	e.mu.RLock()
	defer e.mu.RUnlock()
	watches := make([]*storage.Watch, 0, len(keys))
	for _, key := range keys {
		watches = append(watches, e.db.Watch(key))
	}
	return watches
}

// ValidateQueuedCommand accepts data commands and checks their argument count.
func ValidateQueuedCommand(command string, count int) error {
	var valid bool
	switch command {
	case "PING":
		valid = count <= 1
	case "SET":
		valid = count >= 2 && count <= 5
	case "DEL", "EXISTS", "MGET":
		valid = count >= 1
	case "GET", "TYPE", "TTL", "PTTL", "PERSIST", "STRLEN", "INCR", "DECR":
		valid = count == 1
	case "EXPIRE", "PEXPIRE", "APPEND":
		valid = count == 2
	case "MSET":
		valid = count >= 2 && count%2 == 0
	default:
		spec, ok := collectionCommands[command]
		if !ok {
			return errors.New("command unavailable in a transaction")
		}
		valid = spec.accepts(count)
	}
	if !valid {
		return wrongArity(command)
	}
	return nil
}

// ExecuteBatch isolates the queued commands, and commits their mutation records
// in one synced AOF record before making any of the new data visible.
func (e *Engine) ExecuteBatch(commands []transaction.Command, watches map[string]*storage.Watch) (protocol.Frame, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	now := time.Now()
	for _, watch := range watches {
		if watch.Changed(now) {
			return protocol.Frame{Type: '*'}, nil
		}
	}
	if len(commands) > transaction.MaxCommands {
		return protocol.Frame{}, errors.New("too many queued commands")
	}
	staged := &Engine{db: e.db, strings: e.strings, maxMemoryBytes: e.maxMemoryBytes, evictionPolicy: e.evictionPolicy}
	if e.aof != nil {
		staged.batch = &transactionRecord{payload: []byte{transactionRecordTag}}
	}
	e.db.BeginBatch()
	commit := false
	defer func() { e.db.FinishBatch(commit) }()
	replies := make([]protocol.Frame, 0, len(commands))
	remaining := protocol.MaxFrameBytes - arrayHeaderSize(len(commands))
	for i, cmd := range commands {
		if err := ValidateQueuedCommand(cmd.Name, len(cmd.Args)); err != nil {
			return protocol.Frame{}, err
		}
		reply, err := staged.Execute(cmd.Name, cmd.Args)
		if err != nil {
			return protocol.Frame{}, fmt.Errorf("command %d failed: %w", i+1, err)
		}
		remaining -= replySize(reply)
		if remaining < 0 {
			return protocol.Frame{}, errors.New("transaction reply exceeds the frame limit")
		}
		replies = append(replies, reply)
	}
	if staged.batch != nil && len(staged.batch.payload) > 1 {
		if err := e.appendMutation(staged.batch.payload); err != nil {
			return protocol.Frame{}, err
		}
	}
	commit = true
	return protocol.Frame{Type: '*', Array: replies}, nil
}

func (e *Engine) replayTransaction(payload []byte) error {
	if len(payload) == 0 {
		return errors.New("empty transaction record")
	}
	e.db.BeginBatch()
	commit := false
	defer func() { e.db.FinishBatch(commit) }()
	for count := 0; len(payload) > 0; count++ {
		if len(payload) < 4 || count >= transaction.MaxCommands {
			return errors.New("invalid transaction record")
		}
		size := binary.BigEndian.Uint32(payload[:4])
		payload = payload[4:]
		if size == 0 || size > uint32(len(payload)) {
			return errors.New("invalid transaction mutation length")
		}
		if err := e.replaySingleMutation(payload[:size]); err != nil {
			return err
		}
		payload = payload[size:]
	}
	commit = true
	return nil
}

func arrayHeaderSize(count int) int { return len(strconv.Itoa(count)) + 3 }

func replySize(frame protocol.Frame) int {
	switch frame.Type {
	case '*':
		if frame.Array == nil {
			return 5
		}
		size := arrayHeaderSize(len(frame.Array))
		for _, item := range frame.Array {
			size += replySize(item)
		}
		return size
	case '$':
		if frame.Value == nil {
			return 5
		}
		return len(frame.Value) + len(strconv.Itoa(len(frame.Value))) + 5
	default:
		return len(frame.Value) + 3
	}
}
