package bootstrap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"lumbung/services/api/internal/platform/config"
	"lumbung/services/api/internal/platform/database/dbtest"
)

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
