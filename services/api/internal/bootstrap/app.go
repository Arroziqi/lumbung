// Package bootstrap is the composition root: it wires platform services and modules
// and owns the process lifecycle. Business logic MUST NOT live here.
package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/clock"
	"lumbung/services/api/internal/platform/config"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/events"
	"lumbung/services/api/internal/platform/httpserver"
	"lumbung/services/api/internal/platform/jobs"
	"lumbung/services/api/internal/platform/logging"
	"lumbung/services/api/internal/platform/ratelimit"
)

// App holds process-wide dependencies.
type App struct {
	Cfg     config.Config
	Log     *slog.Logger
	Pool    *pgxpool.Pool
	UoW     *database.UnitOfWork
	Bus     *events.Bus
	Clock   clock.Clock
	Tokens  *auth.Tokens
	Limiter *ratelimit.Limiter
	// Jobs runs the modules' periodic jobs in this process (ADR-0027).
	Jobs    *jobs.Runner
	modules []module
	server  *http.Server
}

// New connects to the database and builds the HTTP server.
func New(ctx context.Context, cfg config.Config) (*App, error) {
	log := logging.New(os.Stdout, cfg.LogLevel).With("service", "api", "env", string(cfg.Env))
	slog.SetDefault(log)
	if cfg.MigrateOnStart {
		if err := database.Migrate(ctx, cfg.DatabaseURL, MigrationSets(), log); err != nil {
			return nil, err
		}
	}
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	a := &App{Cfg: cfg, Log: log, Pool: pool, UoW: database.NewUnitOfWork(pool), Bus: events.NewBus(), Clock: appClock(cfg, log)}
	a.Jobs = jobs.New(a.UoW, log)
	key := cfg.JWTKeyCurrent
	if key == "" { // dev/test only (config enforces prod)
		log.Warn("JWT_SIGNING_KEY_CURRENT not set: using an ephemeral key; access tokens die with the process")
		key = auth.GenerateKey()
	}
	keys, err := auth.NewKeyring(key, cfg.JWTKeyPrevious)
	if err != nil {
		pool.Close()
		return nil, err
	}
	a.Tokens = auth.NewTokens(keys, a.Clock)
	a.Limiter = ratelimit.New(a.Clock)
	if err := a.buildModules(); err != nil {
		pool.Close()
		return nil, err
	}
	a.registerJobs()
	handler := httpserver.NewRouter(log, cfg.RequestTimeout, pool, a.mountModules)
	a.server = &http.Server{Addr: cfg.HTTPAddr, Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	return a, nil
}

// appClock is the one clock every module gets: the system clock, or in APP_ENV=test with
// TEST_CLOCK set (config rejects it elsewhere) a clock that starts at that instant and
// then advances in real time (ADR-0022).
func appClock(cfg config.Config, log *slog.Logger) clock.Clock {
	if cfg.TestClock.IsZero() {
		return clock.System{}
	}
	log.Warn("TEST_CLOCK set: the app clock starts at a fixed instant", "test_clock", cfg.TestClock.UTC().Format(time.RFC3339))
	return clock.StartingAt(cfg.TestClock)
}

// Run serves and runs the jobs and module workers (the Telegram poller) until ctx is
// cancelled, then shuts down gracefully: the HTTP server first, then the jobs (a run in
// progress finishes its transaction) and workers, then the database pool.
func (a *App) Run(ctx context.Context) error {
	// Listen before the workers start: the Telegram poller may call this very server
	// (the fake Bot API, ADR-0029) and must not begin in backoff.
	ln, err := net.Listen("tcp", a.Cfg.HTTPAddr)
	if err != nil {
		a.Pool.Close()
		return fmt.Errorf("http server: %w", err)
	}
	errCh := make(chan error, 1)
	go func() {
		a.Log.Info("listening", "addr", ln.Addr().String())
		if err := a.server.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()
	jobsCtx, stopJobs := context.WithCancel(ctx)
	defer stopJobs()
	a.Jobs.Start(jobsCtx)
	var waits []func()
	for _, m := range a.modules {
		if bm, ok := m.(backgroundModule); ok {
			waits = append(waits, bm.Background(jobsCtx))
		}
	}
	stopAll := func() {
		stopJobs()
		a.Jobs.Wait()
		for _, w := range waits {
			w()
		}
	}
	select {
	case err := <-errCh:
		stopAll()
		a.Pool.Close()
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
	}
	a.Log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), a.Cfg.ShutdownTimeout)
	defer cancel()
	err = a.server.Shutdown(shutdownCtx)
	stopAll()
	a.Pool.Close()
	return err
}
