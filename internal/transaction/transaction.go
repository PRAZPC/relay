package transaction

import (
	"errors"

	"github.com/PRAZPC/relay/internal/protocol"
	"github.com/PRAZPC/relay/internal/storage"
)

const (
	MaxCommands = 256
	maxBytes    = protocol.MaxFrameBytes
	maxWatches  = 1024
)

type Command struct {
	Name string
	Args []string
}

// ConnectionState belongs to a single command loop.
type ConnectionState struct {
	Active     bool
	Rejected   bool
	Commands   []Command
	Watches    map[string]*storage.Watch
	queueBytes int
	watchBytes int
}

func (s *ConnectionState) Watch(keys []string, register func([]string) []*storage.Watch) error {
	seen := make(map[string]bool, len(keys))
	newKeys := make([]string, 0, len(keys))
	bytes := s.watchBytes
	for _, key := range keys {
		if s.Watches[key] == nil && !seen[key] {
			seen[key] = true
			newKeys = append(newKeys, key)
			bytes += len(key) + 16
		}
	}
	if len(s.Watches)+len(newKeys) > maxWatches || bytes > maxBytes {
		return errors.New("watched key limit exceeded")
	}
	if s.Watches == nil {
		s.Watches = make(map[string]*storage.Watch)
	}
	for i, watch := range register(newKeys) {
		s.Watches[newKeys[i]] = watch
	}
	s.watchBytes = bytes
	return nil
}

func (s *ConnectionState) Queue(command Command) error {
	if s.Rejected {
		return errors.New("transaction already rejected")
	}
	bytes := s.queueBytes + len(command.Name) + 16
	for _, arg := range command.Args {
		bytes += len(arg) + 16
	}
	if len(s.Commands) == MaxCommands || bytes > maxBytes {
		s.Reject()
		return errors.New("transaction queue limit exceeded")
	}
	s.Commands = append(s.Commands, command)
	s.queueBytes = bytes
	return nil
}

func (s *ConnectionState) Reject() {
	s.Rejected = true
	s.Commands = nil
	s.queueBytes = 0
}

func (s *ConnectionState) Unwatch() {
	for _, watch := range s.Watches {
		watch.Release()
	}
	s.Watches = nil
	s.watchBytes = 0
}

func (s *ConnectionState) Reset() {
	s.Unwatch()
	*s = ConnectionState{}
}
