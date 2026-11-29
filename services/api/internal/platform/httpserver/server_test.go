package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/apperr"
)

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

func newTestRouter(db Pinger) http.Handler {
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	return NewRouter(log, 5*time.Second, db, func(api chi.Router) {
		api.Get("/boom", func(w http.ResponseWriter, r *http.Request) {
			WriteError(w, r, apperr.Validation(apperr.FieldError{Field: "items[0].quantity", Code: "must_be_positive"}))
		})
		api.Get("/panic", func(http.ResponseWriter, *http.Request) { panic("x") })
	})
}

func do(h http.Handler, method, path string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealthzDoesNotNeedDatabase(t *testing.T) {
	t.Parallel()
	rec := do(newTestRouter(fakeDB{err: errors.New("down")}), http.MethodGet, "/healthz", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("healthz = %d", rec.Code)
	}
}

func TestReadyz(t *testing.T) {
	t.Parallel()
	if rec := do(newTestRouter(fakeDB{}), http.MethodGet, "/readyz", nil); rec.Code != http.StatusOK {
		t.Fatalf("readyz ok = %d", rec.Code)
	}
	if rec := do(newTestRouter(fakeDB{err: errors.New("down")}), http.MethodGet, "/readyz", nil); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("readyz down = %d", rec.Code)
	}
}

func TestProblemJSON(t *testing.T) {
	t.Parallel()
	id := "0193b6f1-6a0e-7c41-9f63-2a7f1f0a9a10"
	rec := do(newTestRouter(fakeDB{}), http.MethodGet, "/api/v1/boom", map[string]string{"X-Request-ID": id})
	if rec.Code != http.StatusUnprocessableEntity || rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("got %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	var p Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if p.Code != "validation_failed" || p.RequestID != id || len(p.Errors) != 1 || rec.Header().Get("X-Request-ID") != id {
		t.Fatalf("problem = %+v", p)
	}
}

func TestPanicAndNotFoundAreProblems(t *testing.T) {
	t.Parallel()
	h := newTestRouter(fakeDB{})
	rec := do(h, http.MethodGet, "/api/v1/panic", nil)
	var p Problem
	_ = json.Unmarshal(rec.Body.Bytes(), &p)
	if rec.Code != 500 || p.Code != "internal_error" || p.Detail != "" || p.RequestID == "" {
		t.Fatalf("panic → %d %+v", rec.Code, p)
	}
	if rec := do(h, http.MethodGet, "/nope", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("404 → %d", rec.Code)
	}
}
