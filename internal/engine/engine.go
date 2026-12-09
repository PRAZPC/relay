// Package engine implements the first supported Relay commands.
package engine

import (
	"fmt"
	"strings"

	"github.com/relayproj/relay/internal/protocol"
	"github.com/relayproj/relay/internal/storage"
)

// Engine executes commands against one in-memory database.
type Engine struct {
	strings *storage.StringCmds
}

// NewEngine creates an engine backed by a new in-memory database.
func NewEngine() *Engine {
	return &Engine{strings: storage.NewStringCmds(storage.New())}
}

// Execute runs a supported command and returns its protocol response frame.
func (e *Engine) Execute(command string, args []string) (protocol.Frame, error) {
	switch strings.ToUpper(command) {
	case "PING":
		if len(args) > 1 {
			return protocol.Frame{}, wrongArity("PING")
		}
		if len(args) == 1 {
			return bulk(args[0]), nil
		}
		return protocol.Frame{Type: '+', Value: []byte("PONG")}, nil
	case "SET":
		if len(args) != 2 {
			return protocol.Frame{}, wrongArity("SET")
		}
		if _, err := e.strings.Set(args[0], args[1], false, false); err != nil {
			return protocol.Frame{}, err
		}
		return protocol.Frame{Type: '+', Value: []byte("OK")}, nil
	case "GET":
		if len(args) != 1 {
			return protocol.Frame{}, wrongArity("GET")
		}
		value, exists, err := e.strings.Get(args[0])
		if err != nil {
			return protocol.Frame{}, err
		}
		if !exists {
			return protocol.Frame{Type: '$', Value: nil}, nil
		}
		return bulk(value), nil
	case "DEL":
		if len(args) < 1 {
			return protocol.Frame{}, wrongArity("DEL")
		}
		var deleted int64
		for _, key := range args {
			if e.strings.Delete(key) {
				deleted++
			}
		}
		return integer(deleted), nil
	case "EXISTS":
		if len(args) < 1 {
			return protocol.Frame{}, wrongArity("EXISTS")
		}
		var count int64
		for _, key := range args {
			if e.strings.Exists(key) {
				count++
			}
		}
		return integer(count), nil
	default:
		return protocol.Frame{}, fmt.Errorf("unknown command '%s'", strings.ToUpper(command))
	}
}

func wrongArity(command string) error {
	return fmt.Errorf("wrong number of arguments for '%s' command", command)
}

func bulk(value string) protocol.Frame {
	return protocol.Frame{Type: '$', Value: []byte(value)}
}

func integer(value int64) protocol.Frame {
	return protocol.Frame{Type: ':', Value: []byte(fmt.Sprintf("%d", value))}
}
