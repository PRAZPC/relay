package engine

import (
	"context"
	"github.com/relayproj/relay/internal/storage"
)

type Engine struct {
	db *storage.DB
}

func NewEngine(db *storage.DB) *Engine {
	return &Engine{db: db}
}

func (e *Engine) Execute(ctx context.Context, cmd string, args []string) (interface{}, error) {
	return nil, nil
}
