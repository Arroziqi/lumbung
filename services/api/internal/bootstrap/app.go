// Package bootstrap is the composition root: it wires platform services and modules
// and owns the process lifecycle. Business logic MUST NOT live here.
package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lumbung/services/api/internal/platform/clock"
	"lumbung/services/api/internal/platform/config"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/events"
	"lumbung/services/api/internal/platform/httpserver"
	"lumbung/services/api/internal/platform/logging"
)

// App holds process-wide dependencies.
type App struct {
	Cfg    config.Config
	Log    *slog.Logger
	Pool   *pgxpool.Pool
	UoW    *database.UnitOfWork
	Bus    *events.Bus
	Clock  clock.Clock
	server *http.Server
}

// New connects to the database and builds the HTTP server.
func New(ctx context.Context, cfg config.Config) (*App, error) {
	log := logging.New(os.Stdout, cfg.LogLevel).With("service", "api", "env", string(cfg.Env))
	slog.SetDefault(log)
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	a := &App{Cfg: cfg, Log: log, Pool: pool, UoW: database.NewUnitOfWork(pool), Bus: events.NewBus(), Clock: clock.System{}}
	handler := httpserver.NewRouter(log, cfg.RequestTimeout, pool, a.mountModules)
	a.server = &http.Server{Addr: cfg.HTTPAddr, Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	return a, nil
}

// mountModules registers module routes. Modules are added here as they are built
// (identity in step 2.6, then M1–M4).
func (a *App) mountModules(api chi.Router) {}

// Run serves until ctx is cancelled, then shuts down gracefully.
func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		a.Log.Info("listening", "addr", a.Cfg.HTTPAddr)
		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()
	select {
	case err := <-errCh:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
	}
	a.Log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), a.Cfg.ShutdownTimeout)
	defer cancel()
	err := a.server.Shutdown(shutdownCtx)
	a.Pool.Close()
	return err
}
