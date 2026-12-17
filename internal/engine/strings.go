package engine

import (
	"encoding/binary"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/relayproj/relay/internal/protocol"
	"github.com/relayproj/relay/internal/storage"
)

func (e *Engine) readStrings(command string, args []string) (protocol.Frame, error) {
	if len(args) == 0 || (command == "STRLEN" && len(args) != 1) {
		return protocol.Frame{}, wrongArity(command)
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if command == "STRLEN" {
		length, _, err := e.strings.StrLen(args[0])
		return countReply(length, err)
	}
	values, err := e.strings.MGet(args)
	if err != nil {
		return protocol.Frame{}, err
	}
	frames := make([]protocol.Frame, len(args))
	for i, key := range args {
		value, found := values[key]
		frames[i] = optionalBulk(value, found)
	}
	return bulkArray(frames)
}

func (e *Engine) writeStrings(command string, args []string) (protocol.Frame, error) {
	switch command {
	case "MSET":
		if len(args) < 2 || len(args)%2 != 0 {
			return protocol.Frame{}, wrongArity(command)
		}
	case "APPEND":
		if len(args) != 2 {
			return protocol.Frame{}, wrongArity(command)
		}
	default:
		if len(args) != 1 {
			return protocol.Frame{}, wrongArity(command)
		}
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	now := time.Now()
	if command == "MSET" {
		return okStringWrite(e.commitStringWrite(lastValues(args), 0, now))
	}
	value, deadline, exists, err := e.strings.ReadForWrite(args[0], now)
	if err != nil {
		return protocol.Frame{}, err
	}
	var result int64
	if command == "APPEND" {
		if len(args[1]) > protocol.MaxBulkBytes-len(value) {
			return protocol.Frame{}, errors.New("string exceeds protocol bulk limit")
		}
		value += args[1]
		result = int64(len(value))
	} else {
		if !exists {
			value = "0"
		}
		step := int64(1)
		if command == "DECR" {
			step = -1
		}
		result, err = storage.StepInteger(value, step)
		if err != nil {
			return protocol.Frame{}, err
		}
		value = strconv.FormatInt(result, 10)
	}
	if err := e.commitStringWrite([]string{args[0], value}, deadline, now); err != nil {
		return protocol.Frame{}, err
	}
	return integer(result), nil
}

func lastValues(args []string) []string {
	pairs := make([]string, 0, len(args))
	position := make(map[string]int, len(args)/2)
	for i := 0; i < len(args); i += 2 {
		key, value := args[i], args[i+1]
		if index, exists := position[key]; exists {
			pairs[index] = value
		} else {
			position[key] = len(pairs) + 1
			pairs = append(pairs, key, value)
		}
	}
	return pairs
}

func (e *Engine) setWithOptions(args []string) (protocol.Frame, error) {
	if len(args) < 2 || len(args) > 5 {
		return protocol.Frame{}, wrongArity("SET")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	now := time.Now()
	var condition string
	var deadline int64
	for i := 2; i < len(args); i++ {
		switch option := strings.ToUpper(args[i]); option {
		case "NX", "XX":
			if condition != "" {
				return protocol.Frame{}, errors.New("SET accepts only one condition")
			}
			condition = option
		case "EX", "PX":
			if deadline != 0 || i+1 >= len(args) {
				return protocol.Frame{}, errors.New("SET requires one expiration interval")
			}
			unit := "EXPIRE"
			if option == "PX" {
				unit = "PEXPIRE"
			}
			i++
			at, err := expirationDeadline(now, unit, args[i])
			if err != nil {
				return protocol.Frame{}, err
			}
			if at == 0 {
				return protocol.Frame{}, errors.New("SET expiration must be positive")
			}
			deadline = at
		default:
			return protocol.Frame{}, errors.New("SET options are NX, XX, EX, and PX")
		}
	}
	_, exists := e.db.Expiration(args[0], now)
	if condition == "NX" && exists || condition == "XX" && !exists {
		return optionalBulk("", false), nil
	}
	return okStringWrite(e.commitStringWrite(args[:2], deadline, now))
}

func okStringWrite(err error) (protocol.Frame, error) {
	if err != nil {
		return protocol.Frame{}, err
	}
	return protocol.Frame{Type: '+', Value: []byte("OK")}, nil
}

// The record stores final key/value pairs, a shared absolute deadline (zero
// for MSET), and the selected victims. Replay does not re-evaluate conditions.
const stringWriteRecordTag byte = 6

func (e *Engine) commitStringWrite(pairs []string, deadline int64, now time.Time) error {
	var victims []string
	if e.maxMemoryBytes > 0 {
		var ok bool
		victims, ok = e.db.PlanStringWrites(pairs, e.maxMemoryBytes, now, e.evictionPolicy)
		if !ok {
			return errMemoryLimit
		}
	}
	if e.aof != nil {
		payload := binary.BigEndian.AppendUint64([]byte{stringWriteRecordTag}, uint64(deadline))
		payload = binary.BigEndian.AppendUint16(payload, uint16(len(pairs)))
		for _, field := range pairs {
			payload = appendEvictionField(payload, field)
		}
		for _, victim := range victims {
			payload = appendEvictionField(payload, victim)
		}
		if _, err := e.aof.Append(payload); err != nil {
			return errPersistenceWrite
		}
	}
	e.applyStringWrite(pairs, deadline, victims)
	return nil
}

func (e *Engine) replayStringWrite(payload []byte) error {
	if len(payload) < 10 {
		return errors.New("incomplete string write header")
	}
	deadline := int64(binary.BigEndian.Uint64(payload[:8]))
	count := int(binary.BigEndian.Uint16(payload[8:10]))
	fields, err := decodeAOFFields(payload[10:])
	if err != nil {
		return err
	}
	if count < 2 || count%2 != 0 || count >= protocol.MaxArguments || count > len(fields) ||
		deadline < 0 || (deadline != 0 && count != 2) {
		return errors.New("invalid string write header")
	}
	pairs, victims := fields[:count], fields[count:]
	targets := make(map[string]struct{}, count/2)
	for i := 0; i < count; i += 2 {
		targets[pairs[i]] = struct{}{}
	}
	for _, victim := range victims {
		if _, replaced := targets[victim]; replaced {
			return errors.New("string write lists a target as a victim")
		}
	}
	e.applyStringWrite(pairs, deadline, victims)
	return nil
}

func (e *Engine) applyStringWrite(pairs []string, deadline int64, victims []string) {
	for _, victim := range victims {
		e.db.Delete(victim)
	}
	for i := 0; i < len(pairs); i += 2 {
		value := storage.Value{Type: storage.TypeString, Data: pairs[i+1]}
		e.db.SetWithExpiration(pairs[i], value, deadline)
	}
}
