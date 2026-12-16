package engine

import (
	"encoding/binary"
	"errors"
	"time"

	"github.com/relayproj/relay/internal/protocol"
	"github.com/relayproj/relay/internal/storage"
)

// An eviction write stores the replacement and its victim keys in one AOF
// record. The tag is distinct from the RESP frames used for older records.
const evictionRecordTag byte = 0

// A write starts from within budget. The selected victims cost at most the
// growth plus one final victim. The replacement and each victim fit a SET frame,
// and charged key overhead exceeds the binary field overhead.
const maxAOFRecordBytes = 4 * protocol.MaxFrameBytes

func (e *Engine) setString(args []string) (protocol.Frame, error) {
	key, value := args[0], args[1]
	var victims []string
	if e.maxMemoryBytes > 0 {
		var ok bool
		victims, ok = e.db.PlanWrite(key, value, e.maxMemoryBytes, time.Now(), e.evictionPolicy)
		if !ok {
			return protocol.Frame{}, errMemoryLimit
		}
	}
	if len(victims) == 0 {
		if err := e.logMutation("SET", args); err != nil {
			return protocol.Frame{}, err
		}
	} else if e.aof != nil {
		payload := encodeEvictionWrite(key, value, victims)
		if _, err := e.aof.Append(payload); err != nil {
			return protocol.Frame{}, errPersistenceWrite
		}
	}
	e.applyEvictionWrite(key, value, victims)
	return protocol.Frame{Type: '+', Value: []byte("OK")}, nil
}

func (e *Engine) applyEvictionWrite(key, value string, victims []string) {
	for _, victim := range victims {
		e.db.Delete(victim)
	}
	e.db.Set(key, storage.Value{Type: storage.TypeString, Data: value})
}

func encodeEvictionWrite(key, value string, victims []string) []byte {
	size := 1 + 8 + len(key) + len(value)
	for _, victim := range victims {
		size += 4 + len(victim)
	}
	record := make([]byte, 1, size)
	record[0] = evictionRecordTag
	record = appendEvictionField(record, key)
	record = appendEvictionField(record, value)
	for _, victim := range victims {
		record = appendEvictionField(record, victim)
	}
	return record
}

func appendEvictionField(record []byte, field string) []byte {
	record = binary.BigEndian.AppendUint32(record, uint32(len(field)))
	return append(record, field...)
}

func (e *Engine) replayEvictionWrite(payload []byte) error {
	fields, err := decodeAOFFields(payload)
	if err != nil {
		return err
	}
	if len(fields) < 3 {
		return errors.New("eviction record requires a key, value, and at least one victim")
	}
	key, value, victims := fields[0], fields[1], fields[2:]
	for _, victim := range victims {
		if victim == key {
			return errors.New("eviction record lists its replacement key as a victim")
		}
	}
	e.applyEvictionWrite(key, value, victims)
	return nil
}

func decodeAOFFields(payload []byte) ([]string, error) {
	var fields []string
	for len(payload) > 0 {
		if len(payload) < 4 {
			return nil, errors.New("truncated AOF field length")
		}
		length := binary.BigEndian.Uint32(payload[:4])
		payload = payload[4:]
		if length > protocol.MaxBulkBytes || length > uint32(len(payload)) {
			return nil, errors.New("invalid AOF field length")
		}
		fields = append(fields, string(payload[:length]))
		payload = payload[length:]
	}
	return fields, nil
}
