package httpserver

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"lumbung/services/api/internal/kernel/apperr"
)

func TestClientIP(t *testing.T) {
	t.Parallel()
	req := func(remote string, xff ...string) *http.Request {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = remote
		for _, v := range xff {
			r.Header.Add("X-Forwarded-For", v)
		}
		return r
	}
	tests := []struct {
		name string
		r    *http.Request
		hops int
		want string
	}{
		{"peer", req("203.0.113.5:443"), 0, "203.0.113.5"},
		{"peer ignores xff", req("10.0.0.1:1", "6.6.6.6"), 0, "10.0.0.1"},
		{"one proxy", req("10.0.0.1:1", "6.6.6.6, 203.0.113.9"), 1, "203.0.113.9"},
		{"two proxies, two headers", req("10.0.0.1:1", "6.6.6.6, 203.0.113.9", "10.1.1.1"), 2, "203.0.113.9"},
		{"too few entries", req("10.0.0.1:1", "203.0.113.9"), 2, "invalid IP"},
		{"mapped v4", req("[::ffff:192.0.2.1]:80"), 0, "192.0.2.1"},
		{"garbage", req("nonsense"), 0, "invalid IP"},
	}
	for _, tt := range tests {
		if got := ClientIP(tt.r, tt.hops).String(); got != tt.want {
			t.Errorf("%s: ClientIP = %s; want %s", tt.name, got, tt.want)
		}
	}
}

func TestDecodeJSON(t *testing.T) {
	t.Parallel()
	var v struct{ A string }
	if err := DecodeJSON(httptest.NewRequest("POST", "/", strings.NewReader(`{"a":"x","extra":1}`)), &v); err != nil || v.A != "x" {
		t.Fatalf("valid body = %v, %+v", err, v)
	}
	err := DecodeJSON(httptest.NewRequest("POST", "/", strings.NewReader(`{`)), &v)
	if e, ok := apperr.As(err); !ok || e.Code != "validation_failed" || e.Fields[0].Code != "invalid_format" {
		t.Fatalf("malformed = %v", err)
	}
	r := httptest.NewRequest("POST", "/", strings.NewReader(`{"a":"`+strings.Repeat("x", 100)+`"}`))
	r.Body = http.MaxBytesReader(httptest.NewRecorder(), r.Body, 10)
	err = DecodeJSON(r, &v)
	if e, ok := apperr.As(err); !ok || e.Fields[0].Code != "too_long" {
		t.Fatalf("too big = %v", err)
	}
}

func TestWriteError_RetryAfter(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	WriteError(rec, httptest.NewRequest("GET", "/", nil), apperr.RateLimitedFor(1500_000_000))
	if rec.Code != 429 || rec.Header().Get("Retry-After") != "2" {
		t.Fatalf("status %d Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
	}
}
