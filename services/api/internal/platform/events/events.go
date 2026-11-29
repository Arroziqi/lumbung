// Package events is the in-process event bus (ADR-0006). Handlers run either
// synchronously inside the publisher's transaction (only where atomicity is required,
// listed explicitly in bootstrap) or after commit (default). After-commit handlers are
// retried up to 3 times and failures are logged.
package events

import (
	"context"
	"fmt"
	"sync"

	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/logging"
)

// Event is implemented by event structs published by modules (see <module>/events.go).
type Event interface{ EventName() string }

// Handler handles one event. It MUST be idempotent.
type Handler func(ctx context.Context, e Event) error

// Mode selects when a handler runs.
type Mode int

const (
	AfterCommit Mode = iota
	SyncInTx
)

type sub struct {
	name string
	h    Handler
	mode Mode
}

// Bus dispatches events to subscribers. Safe for concurrent use.
type Bus struct {
	mu   sync.RWMutex
	subs map[string][]sub
}

// NewBus returns an empty bus.
func NewBus() *Bus { return &Bus{subs: map[string][]sub{}} }

// Subscribe registers a handler for an event name.
func (b *Bus) Subscribe(eventName, handlerName string, mode Mode, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs[eventName] = append(b.subs[eventName], sub{name: handlerName, h: h, mode: mode})
}

// Publish runs sync handlers now (an error aborts the publisher's transaction) and
// schedules after-commit handlers.
func (b *Bus) Publish(ctx context.Context, e Event) error {
	b.mu.RLock()
	subs := append([]sub(nil), b.subs[e.EventName()]...)
	b.mu.RUnlock()
	for _, s := range subs {
		if s.mode == SyncInTx {
			if err := s.h(ctx, e); err != nil {
				return fmt.Errorf("event %s handler %s: %w", e.EventName(), s.name, err)
			}
		}
	}
	for _, s := range subs {
		if s.mode != AfterCommit {
			continue
		}
		s := s
		database.AfterCommit(ctx, func(ctx context.Context) {
			var err error
			for attempt := 1; attempt <= 3; attempt++ {
				if err = s.h(ctx, e); err == nil {
					return
				}
			}
			logging.From(ctx).Error("event handler failed", "event", e.EventName(), "handler", s.name, "err", err)
		})
	}
	return nil
}
