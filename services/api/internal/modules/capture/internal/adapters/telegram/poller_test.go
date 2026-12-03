package telegram

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"lumbung/services/api/internal/modules/capture/internal/app"
)

type script struct {
	mu    sync.Mutex
	calls []int64 // offsets asked for
	steps []func() ([]Update, error)
}

func (s *script) GetUpdates(ctx context.Context, offset int64, _ time.Duration) ([]Update, error) {
	s.mu.Lock()
	s.calls = append(s.calls, offset)
	if len(s.steps) == 0 {
		s.mu.Unlock()
		<-ctx.Done()
		return nil, ctx.Err()
	}
	step := s.steps[0]
	s.steps = s.steps[1:]
	s.mu.Unlock()
	return step()
}

type lock struct{ errs []error }

func (l *lock) TrySessionLock(context.Context, string) (func(), bool, error) {
	if len(l.errs) > 0 {
		err := l.errs[0]
		l.errs = l.errs[1:]
		return func() {}, false, err
	}
	return func() {}, true, nil
}

func upd(ids ...int64) func() ([]Update, error) {
	return func() ([]Update, error) {
		var out []Update
		for _, id := range ids {
			out = append(out, Update{UpdateID: id, Message: &Message{Chat: Chat{ID: 1, Type: "private"}}})
		}
		return out, nil
	}
}

// ADR-0026 rule 3: backoff on errors, offset only after a committed update, stop on 401.
func TestPoller_Flow(t *testing.T) {
	var logs bytes.Buffer
	var handled []int64
	failOnce := true
	s := &script{steps: []func() ([]Update, error){
		func() ([]Update, error) { return nil, errors.New("connection refused") },
		upd(41, 42, 43), // 42 fails once: 43 is not processed, 42 comes again
		upd(40, 42, 43), // 40 is below the offset: skipped
		func() ([]Update, error) { return nil, ErrUnauthorized },
	}}
	var sleeps []time.Duration
	delivered := 0
	p := &Poller{
		Bot: s, Lock: &lock{errs: []error{errors.New("pool busy")}},
		Handle: func(_ context.Context, in app.Incoming) error {
			if in.UpdateID == 42 && failOnce {
				failOnce = false
				return errors.New("deadlock")
			}
			handled = append(handled, in.UpdateID)
			return nil
		},
		Last:    func(context.Context) (int64, error) { return 40, nil },
		Deliver: func(context.Context) (int, error) { delivered++; return 0, errors.New("telegram down") },
		Log:     slog.New(slog.NewTextHandler(&logs, nil)),
		Sleep:   func(_ context.Context, d time.Duration) { sleeps = append(sleeps, d) },
	}
	done := make(chan struct{})
	go func() { p.Run(context.Background()); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("poller did not stop on a rejected token")
	}
	if got := handled; len(got) != 3 || got[0] != 41 || got[1] != 42 || got[2] != 43 {
		t.Fatalf("handled %v", got)
	}
	if got := s.calls; len(got) != 4 || got[0] != 41 || got[1] != 41 || got[2] != 42 || got[3] != 44 {
		t.Fatalf("offsets %v", got)
	}
	if len(sleeps) < 3 || sleeps[0] != IdleRetry || sleeps[1] != BackoffStart {
		t.Fatalf("sleeps %v", sleeps)
	}
	if delivered != 2 {
		t.Fatalf("deliveries %d", delivered)
	}
	for _, want := range []string{"telegram bot token rejected", "update_id=42", "telegram getUpdates failed"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log lacks %q", want)
		}
	}
	if strings.Contains(logs.String(), "fake") {
		t.Error("log mentions a token")
	}

	// the offset cannot be read: wait and retry; a cancelled context stops
	ctx, cancel := context.WithCancel(context.Background())
	p2 := &Poller{Bot: &script{}, Lock: &lock{}, Log: p.Log, Deliver: p.Deliver, Handle: p.Handle,
		Last:  func(context.Context) (int64, error) { return 0, errors.New("db down") },
		Sleep: func(context.Context, time.Duration) { cancel() }}
	p2.Run(ctx)
}
