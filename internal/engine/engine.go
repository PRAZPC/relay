// Package engine implements the first supported Relay commands.
package engine

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/relayproj/relay/internal/persistence"
	"github.com/relayproj/relay/internal/protocol"
	"github.com/relayproj/relay/internal/storage"
)

// Engine executes commands against one in-memory database.
type Engine struct {
	mu             sync.RWMutex
	db             *storage.DB
	strings        *storage.StringCmds
	aof            *persistence.AOF
	maxMemoryBytes uint64
}

var errMemoryLimit = errors.New("memory limit exceeded")

// NewEngine creates an engine backed by a new in-memory database.
func NewEngine() *Engine {
	db := storage.New()
	return &Engine{db: db, strings: storage.NewStringCmds(db)}
}

// SetMemoryLimit sets the string dataset budget after any AOF replay.
// A zero budget disables enforcement for callers that do not configure a limit.
func (e *Engine) SetMemoryLimit(bytes uint64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.maxMemoryBytes = bytes
}

// Execute runs a supported command and returns its protocol response frame.
func (e *Engine) Execute(command string, args []string) (protocol.Frame, error) {
	command = strings.ToUpper(command)
	switch command {
	case "PING":
		if len(args) > 1 {
			return protocol.Frame{}, wrongArity("PING")
		}
		if len(args) == 1 {
			return bulk(args[0]), nil
		}
		return protocol.Frame{Type: '+', Value: []byte("PONG")}, nil
	case "SET", "DEL":
		return e.mutate(command, args)
	case "EXPIRE", "PEXPIRE", "PERSIST":
		return e.changeExpiration(command, args)
	case "TTL", "PTTL":
		return e.readTTL(command, args)
	case "GET":
		if len(args) != 1 {
			return protocol.Frame{}, wrongArity("GET")
		}
		e.mu.RLock()
		defer e.mu.RUnlock()
		value, exists, err := e.strings.Get(args[0])
		if err != nil {
			return protocol.Frame{}, err
		}
		if !exists {
			return protocol.Frame{Type: '$', Value: nil}, nil
		}
		return bulk(value), nil
	case "EXISTS":
		if len(args) < 1 {
			return protocol.Frame{}, wrongArity("EXISTS")
		}
		e.mu.RLock()
		defer e.mu.RUnlock()
		var count int64
		for _, key := range args {
			if e.strings.Exists(key) {
				count++
			}
		}
		return integer(count), nil
	default:
		return protocol.Frame{}, fmt.Errorf("unknown command '%s'", command)
	}
}

func (e *Engine) mutate(command string, args []string) (protocol.Frame, error) {
	if command == "SET" && len(args) != 2 || command == "DEL" && len(args) == 0 {
		return protocol.Frame{}, wrongArity(command)
	}
	e.mu.Lock()
	defer e.mu.Unlock()

	if command == "SET" && e.maxMemoryBytes > 0 &&
		!e.db.CanSetString(args[0], args[1], e.maxMemoryBytes, time.Now()) {
		return protocol.Frame{}, errMemoryLimit
	}
	if err := e.logMutation(command, args); err != nil {
		return protocol.Frame{}, err
	}
	if command == "SET" {
		if _, err := e.strings.Set(args[0], args[1], false, false); err != nil {
			return protocol.Frame{}, err
		}
		return protocol.Frame{Type: '+', Value: []byte("OK")}, nil
	}
	var deleted int64
	for _, key := range args {
		if e.strings.Delete(key) {
			deleted++
		}
	}
	return integer(deleted), nil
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
