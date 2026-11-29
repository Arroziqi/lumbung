// Command api runs the Lumbung HTTP API (Go modular monolith).
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"lumbung/services/api/internal/bootstrap"
	"lumbung/services/api/internal/platform/config"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "api:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	app, err := bootstrap.New(ctx, cfg)
	if err != nil {
		return err
	}
	return app.Run(ctx)
}
