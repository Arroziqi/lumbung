// Command api runs the Lumbung HTTP API (Go modular monolith).
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata" // IANA zones in the binary, so timezone validation does not depend on the host (SRS-HH-001)

	"lumbung/services/api/internal/bootstrap"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/config"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/logging"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "api:", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) > 1 && os.Args[1] == "keygen" {
		fmt.Println(auth.GenerateKey()) // value for JWT_SIGNING_KEY_CURRENT
		return nil
	}
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		return database.Migrate(ctx, cfg.DatabaseURL, bootstrap.MigrationSets(), logging.New(os.Stdout, cfg.LogLevel))
	}
	app, err := bootstrap.New(ctx, cfg)
	if err != nil {
		return err
	}
	return app.Run(ctx)
}
