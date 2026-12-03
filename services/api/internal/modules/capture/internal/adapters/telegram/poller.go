package telegram

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"lumbung/services/api/internal/modules/capture/internal/app"
)

// PollerLock is the advisory lock that makes one API process the only poller
// (ADR-0026 rule 3, SRS-CHT-001).
const PollerLock = "capture.telegram_poller"

// Poller timing (ADR-0026 rule 3).
const (
	PollTimeout  = 50 * time.Second // getUpdates long-poll timeout
	BackoffStart = time.Second
	BackoffMax   = 30 * time.Second
	IdleRetry    = 30 * time.Second // how often an idle instance tries to become the poller
)

// Locker takes the poller's session lock (database.UnitOfWork).
type Locker interface {
	TrySessionLock(ctx context.Context, name string) (release func(), ok bool, err error)
}

// Updates is the Bot API getUpdates call (Client).
type Updates interface {
	GetUpdates(ctx context.Context, offset int64, timeout time.Duration) ([]Update, error)
}

// Poller receives updates by long polling and hands each to capture's processing
// transaction; the next offset is sent only after that transaction commits, and the
// update log makes a redelivered update a no-op (SRS-CHT-009).
type Poller struct {
	Bot     Updates
	Lock    Locker
	Handle  func(ctx context.Context, in app.Incoming) error // HandleUpdate.Execute
	Last    func(ctx context.Context) (int64, error)         // ChatRepo.LastUpdateID
	Deliver func(ctx context.Context) (int, error)           // DeliverReplies.Execute
	Log     *slog.Logger
	Timeout time.Duration                              // 0 = PollTimeout
	Sleep   func(ctx context.Context, d time.Duration) // tests; nil = real sleep
}

// Run polls until ctx is cancelled or the token is rejected.
func (p *Poller) Run(ctx context.Context) {
	sleep := p.Sleep
	if sleep == nil {
		sleep = func(ctx context.Context, d time.Duration) {
			select {
			case <-ctx.Done():
			case <-time.After(d):
			}
		}
	}
	timeout := p.Timeout
	if timeout <= 0 {
		timeout = PollTimeout
	}
	for ctx.Err() == nil {
		release, ok, err := p.Lock.TrySessionLock(ctx, PollerLock)
		if err != nil || !ok {
			if err != nil && ctx.Err() == nil {
				p.Log.Warn("telegram poller lock", "err", err)
			}
			sleep(ctx, IdleRetry) // another instance polls (SRS-CHT-001)
			continue
		}
		stop := p.poll(ctx, timeout, sleep)
		release()
		if stop {
			return
		}
	}
}

// poll serves while holding the lock; true means stop for good (bad token).
func (p *Poller) poll(ctx context.Context, timeout time.Duration, sleep func(context.Context, time.Duration)) bool {
	last, err := p.Last(ctx)
	if err != nil {
		p.Log.Error("telegram poller offset", "err", err)
		sleep(ctx, BackoffMax)
		return false
	}
	offset := last + 1
	wait := BackoffStart
	p.Log.Info("telegram poller started", "offset", offset)
	for ctx.Err() == nil {
		updates, err := p.Bot.GetUpdates(ctx, offset, timeout)
		if err != nil {
			if ctx.Err() != nil {
				return false
			}
			if errors.Is(err, ErrUnauthorized) {
				p.Log.Error("telegram bot token rejected: chat stopped until the API restarts")
				return true
			}
			p.Log.Warn("telegram getUpdates failed", "err", err, "retry_in", wait.String())
			sleep(ctx, wait)
			wait = min(wait*2, BackoffMax)
			continue
		}
		wait = BackoffStart
		for _, u := range updates {
			if u.UpdateID < offset {
				continue // already processed (Telegram resends until the offset moves)
			}
			if err := p.Handle(ctx, Incoming(u)); err != nil {
				// Not acknowledged: the same update comes again on the next call.
				p.Log.Error("telegram update failed", "update_id", u.UpdateID, "err", err)
				sleep(ctx, wait)
				break
			}
			offset = u.UpdateID + 1
		}
		if len(updates) > 0 {
			if _, err := p.Deliver(ctx); err != nil {
				p.Log.Warn("telegram replies", "err", err) // the retry job tries again
			}
		}
	}
	return false
}
