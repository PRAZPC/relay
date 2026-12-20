// Package engine implements the first supported Relay commands.
package engine

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/PRAZPC/relay/internal/eviction"
	"github.com/PRAZPC/relay/internal/persistence"
	"github.com/PRAZPC/relay/internal/protocol"
	"github.com/PRAZPC/relay/internal/storage"
)

// Engine executes commands against one in-memory database.
type Engine struct {
	mu             sync.RWMutex
	db             *storage.DB
	strings        *storage.StringCmds
	aof            *persistence.AOF
	batch          *transactionRecord
	maxMemoryBytes uint64
	evictionPolicy eviction.EvictionPolicy
}

var errMemoryLimit = errors.New("memory limit exceeded")

// NewEngine creates an engine backed by a new in-memory database.
func NewEngine() *Engine {
	db := storage.New()
	return &Engine{db: db, strings: storage.NewStringCmds(db)}
}

// ConfigureMemory sets the dataset budget and policy after AOF replay.
// A zero budget disables enforcement for callers that do not configure a limit.
func (e *Engine) ConfigureMemory(bytes uint64, policy eviction.EvictionPolicy) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.maxMemoryBytes = bytes
	e.evictionPolicy = policy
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
	case "SET":
		if len(args) != 2 {
			return e.setWithOptions(args)
		}
		return e.mutate(command, args)
	case "DEL":
		return e.mutate(command, args)
	case "MGET", "STRLEN":
		return e.readStrings(command, args)
	case "MSET", "INCR", "DECR", "APPEND":
		return e.writeStrings(command, args)
	case "COMPACT":
		if len(args) != 0 {
			return protocol.Frame{}, wrongArity(command)
		}
		if err := e.compactCommand(); err != nil {
			return protocol.Frame{}, err
		}
		return protocol.Frame{Type: '+', Value: []byte("OK")}, nil
	case "EXPIRE", "PEXPIRE", "PERSIST":
		return e.changeExpiration(command, args)
	case "TTL", "PTTL":
		return e.readTTL(command, args)
	case "TYPE":
		if len(args) != 1 {
			return protocol.Frame{}, wrongArity(command)
		}
		e.mu.RLock()
		defer e.mu.RUnlock()
		return protocol.Frame{Type: '+', Value: []byte(e.db.Type(args[0]))}, nil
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
		if spec, ok := collectionCommands[command]; ok {
			return e.executeCollection(command, args, spec)
		}
		return protocol.Frame{}, fmt.Errorf("unknown command '%s'", command)
	}
}

func (e *Engine) mutate(command string, args []string) (protocol.Frame, error) {
	if command == "SET" && len(args) != 2 || command == "DEL" && len(args) == 0 {
		return protocol.Frame{}, wrongArity(command)
	}
	e.mu.Lock()
	defer e.mu.Unlock()

	if command == "SET" {
		return e.setString(args)
	}
	if err := e.logMutation(command, args); err != nil {
		return protocol.Frame{}, err
	}
	return integer(e.applyDelete(args)), nil
}

func (e *Engine) applyDelete(args []string) int64 {
	var deleted int64
	for _, key := range args {
		if e.strings.Delete(key) {
			deleted++
		}
	}
	return deleted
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
