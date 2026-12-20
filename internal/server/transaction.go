package server

import (
	"strings"

	"github.com/PRAZPC/relay/internal/engine"
	"github.com/PRAZPC/relay/internal/protocol"
	"github.com/PRAZPC/relay/internal/transaction"
)

func transactionCommand(command string) bool {
	switch command {
	case "MULTI", "EXEC", "DISCARD", "WATCH", "UNWATCH":
		return true
	default:
		return false
	}
}

func executeTransactionCommand(db *engine.Engine, tx *transaction.ConnectionState, args []string) protocol.Frame {
	command := args[0]
	if transactionCommand(command) && (command != "WATCH" && len(args) != 1 || command == "WATCH" && len(args) < 2) {
		return errorFrame("ERR wrong number of arguments for '" + command + "' command")
	}
	ok := protocol.Frame{Type: '+', Value: []byte("OK")}
	switch command {
	case "WATCH", "UNWATCH":
		if tx.Active {
			return errorFrame("ERR " + command + " is unavailable inside MULTI")
		}
		if command == "UNWATCH" {
			tx.Unwatch()
		} else if err := tx.Watch(args[1:], db.WatchKeys); err != nil {
			return errorFrame("ERR " + err.Error())
		}
		return ok
	case "MULTI":
		if tx.Active {
			return errorFrame("ERR MULTI calls cannot be nested")
		}
		tx.Active = true
		return ok
	case "DISCARD", "EXEC":
		if !tx.Active {
			return errorFrame("ERR " + command + " without MULTI")
		}
		defer tx.Reset()
		if command == "DISCARD" {
			return ok
		}
		if tx.Rejected {
			return errorFrame("EXECABORT transaction contains a rejected command")
		}
		reply, err := db.ExecuteBatch(tx.Commands, tx.Watches)
		if err != nil {
			message := "EXECABORT " + strings.NewReplacer("\r", " ", "\n", " ").Replace(err.Error())
			// Relay's parser allows 64 bytes in a RESP line after its type byte.
			return errorFrame(message[:min(len(message), 62)])
		}
		return reply
	default:
		if err := engine.ValidateQueuedCommand(command, len(args)-1); err != nil {
			tx.Reject()
			return errorFrame("ERR " + err.Error())
		}
		if err := tx.Queue(transaction.Command{Name: command, Args: args[1:]}); err != nil {
			return errorFrame("ERR " + err.Error())
		}
		return protocol.Frame{Type: '+', Value: []byte("QUEUED")}
	}
}
