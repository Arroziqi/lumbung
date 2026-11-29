// Package httpserver builds the HTTP router with the platform middleware chain,
// problem+json errors and health endpoints. Modules mount their routes under /api/v1.
package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/platform/logging"
)

// Pinger checks a dependency for readiness (e.g. the database pool).
type Pinger interface {
	Ping(ctx context.Context) error
}

// NewRouter returns the root router: /healthz, /readyz and an /api/v1 sub-router
// passed to mount for module routes.
func NewRouter(log *slog.Logger, requestTimeout time.Duration, db Pinger, mount func(api chi.Router)) http.Handler {
	r := chi.NewRouter()
	r.Use(requestID(log), recoverer, accessLog, bodyLimit, middleware.Timeout(requestTimeout))

	// /healthz MUST NOT touch the database: it is the keep-alive target (ADR-0013).
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			logging.From(r.Context()).Warn("readiness check failed", "err", err)
			WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	r.Route("/api/v1", func(api chi.Router) {
		if mount != nil {
			mount(api)
		}
	})
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { WriteError(w, r, apperr.NotFound()) })
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		WriteError(w, r, apperr.BadRequest("method_not_allowed", "method not allowed"))
	})
	return r
}
