package engine

import (
	"context"
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/relayproj/relay/internal/protocol"
)

// expireAtRecord stores a Unix nanosecond deadline in the AOF.
const expireAtRecord = "EXPIREATNS"

func (e *Engine) changeExpiration(command string, args []string) (protocol.Frame, error) {
	if command == "PERSIST" && len(args) != 1 || command != "PERSIST" && len(args) != 2 {
		return protocol.Frame{}, wrongArity(command)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	now := time.Now()

	var at int64
	if command != "PERSIST" {
		var err error
		at, err = expirationDeadline(now, command, args[1])
		if err != nil {
			return protocol.Frame{}, err
		}
	}
	key := args[0]
	previous, exists := e.db.Expiration(key, now)
	if !exists || command == "PERSIST" && previous == 0 {
		return integer(0), nil
	}
	switch {
	case command == "PERSIST":
		if err := e.logMutation(command, args); err != nil {
			return protocol.Frame{}, err
		}
		e.db.SetExpiration(key, 0)
	case at == 0:
		if err := e.logMutation("DEL", args[:1]); err != nil {
			return protocol.Frame{}, err
		}
		e.db.Delete(key)
	default:
		if err := e.logMutation(expireAtRecord, []string{key, strconv.FormatInt(at, 10)}); err != nil {
			return protocol.Frame{}, err
		}
		e.db.SetExpiration(key, at)
	}
	return integer(1), nil
}

func expirationDeadline(now time.Time, command, input string) (int64, error) {
	amount, err := strconv.ParseInt(input, 10, 64)
	if err != nil {
		return 0, errors.New("expiration must be a signed 64-bit integer")
	}
	if amount <= 0 {
		return 0, nil
	}
	unit := ttlUnit(command)
	if amount > math.MaxInt64/unit || now.UnixNano() > math.MaxInt64-amount*unit {
		return 0, errors.New("expiration deadline is out of range")
	}
	return now.UnixNano() + amount*unit, nil
}

func (e *Engine) readTTL(command string, args []string) (protocol.Frame, error) {
	if len(args) != 1 {
		return protocol.Frame{}, wrongArity(command)
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	now := time.Now()
	at, exists := e.db.Expiration(args[0], now)
	if !exists {
		return integer(-2), nil
	}
	if at == 0 {
		return integer(-1), nil
	}
	return integer((at - now.UnixNano()) / ttlUnit(command)), nil
}

func ttlUnit(command string) int64 {
	if command == "PTTL" || command == "PEXPIRE" {
		return int64(time.Millisecond)
	}
	return int64(time.Second)
}

// RunExpiration removes overdue keys in bounded batches until ctx is canceled.
func (e *Engine) RunExpiration(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.mu.Lock()
			e.db.ExpireKeys(time.Now(), 128)
			e.mu.Unlock()
		}
	}
}
