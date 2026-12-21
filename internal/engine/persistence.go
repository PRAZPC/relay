package engine

import (
	"bytes"
	"errors"
	"io"
	"strconv"

	"github.com/PRAZPC/relay/internal/persistence"
	"github.com/PRAZPC/relay/internal/protocol"
)

var errPersistenceWrite = errors.New("persistence write failed")

// OpenEngine restores an engine from its append-only log.
func OpenEngine(path string) (*Engine, error) {
	engine := NewEngine()
	var snapshot snapshotReplay
	aof, err := persistence.OpenAOFChecked(path, maxAOFRecordBytes, func(payload []byte) error {
		return snapshot.apply(engine, payload)
	}, func() error {
		if snapshot.active {
			return errors.New("incomplete AOF checkpoint")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	engine.aof = aof
	return engine, nil
}

// Close releases persistent resources after command handling has stopped.
func (e *Engine) Close() error {
	if e.aof == nil {
		return nil
	}
	return e.aof.Close()
}

func (e *Engine) logMutation(command string, args []string) error {
	if !e.recordsMutations() {
		return nil
	}
	frames := make([]protocol.Frame, len(args)+1)
	frames[0] = bulk(command)
	for i, arg := range args {
		frames[i+1] = bulk(arg)
	}

	var payload bytes.Buffer
	encoder := protocol.NewEncoder(&payload)
	if err := encoder.WriteArray(frames); err != nil {
		return err
	}
	if err := encoder.Flush(); err != nil {
		return err
	}
	return e.appendMutation(payload.Bytes())
}

func (e *Engine) recordsMutations() bool { return e.aof != nil || e.batch != nil }

func (e *Engine) appendMutation(payload []byte) error {
	if e.batch != nil {
		return e.batch.append(payload)
	}
	if _, err := e.aof.Append(payload); err != nil {
		return errPersistenceWrite
	}
	return nil
}

func (e *Engine) replayMutation(payload []byte) error {
	if len(payload) > 0 && payload[0] == transactionRecordTag {
		return e.replayTransaction(payload[1:])
	}
	if len(payload) > 0 && payload[0] == migrationRecordTag {
		return e.replayMigratedEntry(payload[1:])
	}
	return e.replaySingleMutation(payload)
}

func (e *Engine) replaySingleMutation(payload []byte) error {
	if len(payload) > 0 && payload[0] == evictionRecordTag {
		return e.replayEvictionWrite(payload[1:])
	}
	if len(payload) > 0 && payload[0] == collectionRecordTag {
		return e.replayCollectionWrite(payload[1:])
	}
	if len(payload) > 0 && payload[0] == stringWriteRecordTag {
		return e.replayStringWrite(payload[1:])
	}
	parser := protocol.NewParser(bytes.NewReader(payload))
	frame, err := parser.ParseNext()
	if err != nil {
		return err
	}
	if _, err := parser.ParseNext(); err != io.EOF {
		return errors.New("unexpected data after mutation frame")
	}
	args, err := protocol.CommandArgs(frame)
	if err != nil {
		return err
	}
	switch args[0] {
	case "SET":
		if len(args) != 3 {
			return wrongArity("SET")
		}
		e.applyEvictionWrite(args[1], args[2], nil)
	case "DEL":
		if len(args) < 2 {
			return wrongArity("DEL")
		}
		e.applyDelete(args[1:])
	case expireAtRecord:
		if len(args) != 3 {
			return wrongArity(args[0])
		}
		at, err := strconv.ParseInt(args[2], 10, 64)
		if err != nil || at <= 0 {
			return errors.New("invalid absolute expiration in AOF")
		}
		if !e.db.SetExpiration(args[1], at) {
			return errors.New("expiration refers to a missing key")
		}
	case "PERSIST":
		if len(args) != 2 {
			return wrongArity(args[0])
		}
		if !e.db.SetExpiration(args[1], 0) {
			return errors.New("persist refers to a missing key")
		}
	default:
		return errors.New("unsupported mutation in AOF")
	}
	return nil
}
