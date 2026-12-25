//go:build js && wasm

package main

import (
	"encoding/json"
	"github.com/PRAZPC/relay/internal/engine"
	"github.com/PRAZPC/relay/internal/protocol"
	"github.com/PRAZPC/relay/internal/server"
	"github.com/PRAZPC/relay/internal/transaction"
	"strings"
	"syscall/js"
)

func decode(f protocol.Frame) any {
	if f.Type == '*' {
		if f.Array == nil {
			return nil
		}
		a := []any{}
		for _, v := range f.Array {
			a = append(a, decode(v))
		}
		return a
	}
	if f.Value == nil {
		return nil
	}
	return string(f.Value)
}
func main() {
	var tx transaction.ConnectionState
	var db *engine.Engine
	js.Global().Set("relayRun", js.FuncOf(func(_ js.Value, params []js.Value) any {
		line := params[0].String()
		if db == nil || line == "" {
			tx.Reset()
			db = engine.NewEngine()
			db.ConfigureMemory(1<<20, "noeviction")
		}
		args := strings.Fields(line)
		state := map[string]any{}
		if len(args) > 0 {
			args[0] = strings.ToUpper(args[0])
			frame := server.Local(db, &tx, args)
			state["result"] = decode(frame)
			state["type"] = string(frame.Type)
		}
		state["rows"] = db.Inspect()
		state["active"] = tx.Active
		state["queued"] = len(tx.Commands)
		state["watches"] = len(tx.Watches)
		data, _ := json.Marshal(state)
		return string(data)
	}))
	select {}
}
