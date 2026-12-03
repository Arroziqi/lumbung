package bootstrap

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/platform/clock"
	"lumbung/services/api/internal/platform/config"
	"lumbung/services/api/internal/platform/database/dbtest"
	"lumbung/services/api/internal/platform/events"
	"lumbung/services/api/internal/platform/jobs"
)

// withJobs is a module with periodic jobs.
type withJobs struct{ names []string }

func (withJobs) Routes(chi.Router)     {}
func (withJobs) Subscribe(*events.Bus) {}
func (m withJobs) Jobs() []jobs.Job {
	out := make([]jobs.Job, len(m.names))
	for i, n := range m.names {
		out[i] = jobs.Job{Name: n, Every: time.Minute, Run: func(context.Context) error { return nil }}
	}
	return out
}

type withoutJobs struct{}

func (withoutJobs) Routes(chi.Router)     {}
func (withoutJobs) Subscribe(*events.Bus) {}

// ADR-0027 rule 1: modules own their jobs; the composition root registers them.
func TestRegisterJobs(t *testing.T) {
	a := &App{Jobs: jobs.New(nil, slog.Default())}
	a.modules = []module{withJobs{names: []string{"capture.reply-retry"}}, withoutJobs{}, withJobs{names: []string{"capture.cleanup", "capture.recap"}}}
	a.registerJobs()
	if got := strings.Join(a.Jobs.Names(), ","); got != "capture.reply-retry,capture.cleanup,capture.recap" {
		t.Fatalf("jobs %s", got)
	}
}

// The composition root migrates, connects, serves health endpoints and shuts down
// cleanly (integration; ADR-0017).
func TestApp_StartServeShutdown(t *testing.T) {
	pool := dbtest.New(t) // fresh database with only the platform set
	cfg := config.Config{
		Env: config.EnvTest, HTTPAddr: "127.0.0.1:0", DatabaseURL: pool.Config().ConnString(),
		LogLevel: "error", ShutdownTimeout: 5 * time.Second, RequestTimeout: 5 * time.Second,
		MigrateOnStart: true,
	}
	app, err := New(t.Context(), cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	var n int
	if err := app.Pool.QueryRow(t.Context(),
		`SELECT count(*) FROM information_schema.schemata WHERE schema_name = 'identity'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("identity schema after MigrateOnStart: n=%d err=%v", n, err)
	}
	for path, want := range map[string]int{"/healthz": http.StatusOK, "/readyz": http.StatusOK, "/api/v1/nope": http.StatusNotFound} {
		rec := httptest.NewRecorder()
		app.server.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != want {
			t.Errorf("GET %s = %d; want %d", path, rec.Code, want)
		}
	}

	// the jobs runner starts and stops with the server (ADR-0027 rule 6)
	app.Jobs.Add(jobs.Job{Name: "noop", Every: time.Hour, Run: func(context.Context) error { return nil }})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx) }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}

// TEST_CLOCK (APP_ENV=test only, ADR-0022) replaces the system clock for every module.
func TestAppClock(t *testing.T) {
	t.Parallel()
	log := slog.New(slog.DiscardHandler)
	if _, ok := appClock(config.Config{Env: config.EnvDev}, log).(clock.System); !ok {
		t.Fatal("without TEST_CLOCK the app must use the system clock")
	}
	start := time.Date(2026, time.November, 18, 3, 0, 0, 0, time.UTC)
	got := appClock(config.Config{Env: config.EnvTest, TestClock: start}, log).Now()
	if got.Before(start) || got.Sub(start) > time.Minute {
		t.Fatalf("Now = %v; want just after %v", got, start)
	}
}
