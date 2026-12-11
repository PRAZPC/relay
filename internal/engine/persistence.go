package engine

import (
	"bytes"
	"errors"
	"io"

	"github.com/relayproj/relay/internal/persistence"
	"github.com/relayproj/relay/internal/protocol"
)

// OpenEngine restores an engine from its append-only log.
func OpenEngine(path string) (*Engine, error) {
	engine := NewEngine()
	aof, err := persistence.OpenAOF(path, protocol.MaxFrameBytes, engine.replayMutation)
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
	if _, err := e.aof.Append(payload.Bytes()); err != nil {
		return errors.New("persistence write failed")
	}
	return nil
}

func (e *Engine) replayMutation(payload []byte) error {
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
	if args[0] != "SET" && args[0] != "DEL" {
		return errors.New("unsupported mutation in AOF")
	}
	// The AOF is attached after replay, so this applies without appending.
	_, err = e.Execute(args[0], args[1:])
	return err
}
