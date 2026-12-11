package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	relayconfig "github.com/relayproj/relay/internal/config"
	"github.com/relayproj/relay/internal/server"
)

func main() {
	// Parse configuration
	cfg, err := relayconfig.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		os.Exit(1)
	}

	// Set up structured logging
	level := new(slog.Level)
	if err := level.UnmarshalText([]byte(cfg.Logging.Level)); err != nil {
		level.Set(slog.LevelInfo)
	} else {
		slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: level})))
	}

	// Create and start the server
	srv := server.New(cfg)

	// Handle graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		slog.Info("Received shutdown signal, stopping server...")
		srv.Stop()
		cancel()
	}()

	// Run the server
	if err := srv.Run(ctx); err != nil {
		slog.Error("Server error", "error", err)
		os.Exit(1)
	}

	slog.Info("Server stopped gracefully")
}
