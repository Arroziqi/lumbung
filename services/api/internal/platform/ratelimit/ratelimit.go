// Package ratelimit is an in-process fixed-window rate limiter (cross-cutting concerns §8:
// counters may live in-process while the API runs as a single instance, ADR-0013).
// Replace it with a shared store before running more than one instance.
package ratelimit

import (
	"sync"
	"time"

	"lumbung/services/api/internal/platform/clock"
)

type window struct {
	start time.Time
	count int
}

// Limiter counts events per key in fixed windows. Safe for concurrent use.
type Limiter struct {
	mu    sync.Mutex
	clock clock.Clock
	m     map[string]window
	calls int
}

// New returns an empty limiter.
func New(c clock.Clock) *Limiter { return &Limiter{clock: c, m: map[string]window{}} }

// Allow records one event for key and reports whether it is within limit events per
// period. When it is not, retryAfter is the time until the window resets.
func (l *Limiter) Allow(key string, limit int, period time.Duration) (ok bool, retryAfter time.Duration) {
	now := l.clock.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls++
	if l.calls%1024 == 0 {
		l.sweep(now)
	}
	w, found := l.m[key]
	if !found || now.Sub(w.start) >= period {
		w = window{start: now}
	}
	w.count++
	l.m[key] = w
	if w.count > limit {
		return false, period - now.Sub(w.start)
	}
	return true, 0
}

// sweep drops windows older than a day (the longest period in use is one hour).
func (l *Limiter) sweep(now time.Time) {
	for k, w := range l.m {
		if now.Sub(w.start) > 24*time.Hour {
			delete(l.m, k)
		}
	}
}
