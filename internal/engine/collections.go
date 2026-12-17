package engine

import (
	"errors"
	"time"

	"github.com/PRAZPC/relay/internal/protocol"
	"github.com/PRAZPC/relay/internal/storage"
)

type collectionCommand struct {
	min, max int // Zero max means variadic.
	write    bool
	pairs    bool // Arguments after the key must be in pairs.
}

var collectionCommands = map[string]collectionCommand{
	"LPUSH": {min: 2, write: true}, "RPUSH": {min: 2, write: true},
	"LPOP": {min: 1, max: 2, write: true}, "RPOP": {min: 1, max: 2, write: true},
	"LRANGE": {min: 3, max: 3}, "LLEN": {min: 1, max: 1},
	"SADD": {min: 2, write: true}, "SREM": {min: 2, write: true},
	"SISMEMBER": {min: 2, max: 2}, "SMEMBERS": {min: 1, max: 1}, "SCARD": {min: 1, max: 1},
	"HSET": {min: 3, write: true, pairs: true}, "HGET": {min: 2, max: 2},
	"HMGET": {min: 2}, "HGETALL": {min: 1, max: 1}, "HDEL": {min: 2, write: true},
	"HEXISTS": {min: 2, max: 2}, "HLEN": {min: 1, max: 1},
	"ZADD": {min: 3, write: true, pairs: true}, "ZREM": {min: 2, write: true},
	"ZSCORE": {min: 2, max: 2}, "ZRANK": {min: 2, max: 2},
	"ZRANGE": {min: 3, max: 4}, "ZCARD": {min: 1, max: 1},
	"VADD": {min: 3, write: true}, "VREM": {min: 2, write: true},
	"VGET": {min: 2, max: 2}, "VSEARCH": {min: 3},
}

func (s collectionCommand) accepts(n int) bool {
	return n >= s.min && (s.max == 0 || n <= s.max) && (!s.pairs || n%2 == 1)
}

func (e *Engine) executeCollection(command string, args []string, spec collectionCommand) (protocol.Frame, error) {
	if !spec.accepts(len(args)) {
		return protocol.Frame{}, wrongArity(command)
	}
	if !spec.write {
		e.mu.RLock()
		defer e.mu.RUnlock()
		return runCollection(e.db, command, args)
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	now := time.Now()
	before, existed := e.db.CopyForWrite(args[0], now)
	reply, after, present, err := prepareCollection(command, args, before, existed)
	if err != nil || (!existed && !present) {
		return reply, err
	}
	var victims []string
	if present && e.maxMemoryBytes > 0 {
		var ok bool
		victims, ok = e.db.PlanWrite(args[0], after.Data, e.maxMemoryBytes, now, e.evictionPolicy)
		if !ok {
			return protocol.Frame{}, errMemoryLimit
		}
	}
	if err := e.logCollectionWrite(command, args, !existed, victims); err != nil {
		return protocol.Frame{}, err
	}
	e.applyCollection(args[0], after, present, !existed, victims)
	return reply, nil
}

func prepareCollection(command string, args []string, before storage.Value, existed bool) (protocol.Frame, storage.Value, bool, error) {
	staged := storage.New()
	if existed {
		staged.Set(args[0], before)
	}
	reply, err := runCollection(staged, command, args)
	if err != nil {
		return protocol.Frame{}, storage.Value{}, false, err
	}
	after, present, err := staged.Get(args[0])
	return reply, after, present && !after.EmptyCollection(), err
}

func (e *Engine) applyCollection(key string, value storage.Value, present, reset bool, victims []string) {
	for _, victim := range victims {
		e.db.Delete(victim)
	}
	switch {
	case !present:
		e.db.Delete(key)
	case reset:
		e.db.Set(key, value)
	default:
		e.db.SetKeepingExpiration(key, value)
	}
}

const collectionRecordTag byte = 1

func (e *Engine) logCollectionWrite(command string, args []string, reset bool, victims []string) error {
	if e.aof == nil {
		return nil
	}
	// Network requests have at most 1,024 arguments. The two header bytes
	// following the tag hold the command argument count.
	payload := []byte{collectionRecordTag, 0, byte(len(args) >> 8), byte(len(args))}
	if reset {
		payload[1] = 1
	}
	payload = appendEvictionField(payload, command)
	for _, arg := range args {
		payload = appendEvictionField(payload, arg)
	}
	for _, victim := range victims {
		payload = appendEvictionField(payload, victim)
	}
	if _, err := e.aof.Append(payload); err != nil {
		return errPersistenceWrite
	}
	return nil
}

func (e *Engine) replayCollectionWrite(payload []byte) error {
	if len(payload) < 3 || payload[0] > 1 {
		return errors.New("invalid collection record header")
	}
	reset := payload[0] == 1
	count := int(payload[1])<<8 | int(payload[2])
	fields, err := decodeAOFFields(payload[3:])
	if err != nil {
		return err
	}
	if count < 1 || count >= len(fields) || count >= protocol.MaxArguments {
		return errors.New("invalid collection record argument count")
	}
	command, args, victims := fields[0], fields[1:count+1], fields[count+1:]
	spec, ok := collectionCommands[command]
	if !ok || !spec.write || !spec.accepts(count) {
		return errors.New("invalid collection record command")
	}
	key := args[0]
	for _, victim := range victims {
		if victim == key {
			return errors.New("collection record lists its target as a victim")
		}
	}
	var before storage.Value
	if !reset {
		before, ok = e.db.CopyForWrite(key, time.Time{})
		if !ok {
			return errors.New("collection record refers to a missing key")
		}
	}
	_, value, present, err := prepareCollection(command, args, before, !reset)
	if err != nil {
		return err
	}
	e.applyCollection(key, value, present, reset, victims)
	return nil
}
