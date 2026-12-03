package telegram_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture"
	"lumbung/services/api/internal/modules/capture/internal/adapters/postgres"
	"lumbung/services/api/internal/modules/capture/internal/adapters/telegram"
	"lumbung/services/api/internal/modules/capture/internal/adapters/telegram/fakebot"
	"lumbung/services/api/internal/modules/capture/internal/app"
	"lumbung/services/api/internal/modules/capture/internal/domain/chat"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/database/dbtest"
)

// movable is a clock the test moves forward (outbox retry times).
type movable struct {
	mu sync.Mutex
	t  time.Time
}

func (m *movable) Now() time.Time      { m.mu.Lock(); defer m.mu.Unlock(); return m.t }
func (m *movable) add(d time.Duration) { m.mu.Lock(); m.t = m.t.Add(d); m.mu.Unlock() }

type noHousehold struct{}

func (noHousehold) Primary(context.Context, ids.ID) (app.HouseholdRef, bool, error) {
	return app.HouseholdRef{}, false, nil
}

type noName struct{}

func (noName) Name(context.Context, ids.ID) (string, error) { return "", nil }

type rig struct {
	t       *testing.T
	uow     *database.UnitOfWork
	clock   *movable
	bot     *fakebot.Server
	repo    *postgres.Chat
	deliver app.DeliverReplies
	poller  func() *telegram.Poller
}

func newRig(t *testing.T) *rig {
	t.Helper()
	pool := dbtest.New(t, capture.Migrations())
	uow := database.NewUnitOfWork(pool)
	clk := &movable{t: time.Date(2026, time.December, 2, 5, 0, 0, 0, time.UTC)}
	bot := fakebot.New(clk.Now)
	srv := httptest.NewServer(bot.Handler())
	t.Cleanup(srv.Close)
	client := telegram.NewClient(srv.URL, "fake")
	repo := postgres.NewChat(uow)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	r := &rig{t: t, uow: uow, clock: clk, bot: bot, repo: repo}
	r.deliver = app.DeliverReplies{Repo: repo, Channel: client, UoW: uow, Clock: clk, Log: log}
	handle := app.HandleUpdate{Repo: repo, Links: postgres.NewLinks(uow), Households: noHousehold{}, Users: noName{}, UoW: uow, Clock: clk, NewID: ids.New}
	r.poller = func() *telegram.Poller {
		return &telegram.Poller{Bot: client, Lock: uow, Handle: handle.Execute, Last: repo.LastUpdateID, Deliver: r.deliver.Execute,
			Log: log, Timeout: 200 * time.Millisecond, Sleep: func(ctx context.Context, d time.Duration) {
				select {
				case <-ctx.Done():
				case <-time.After(20 * time.Millisecond):
				}
			}}
	}
	return r
}

// run starts a poller; stop cancels it and waits.
func (r *rig) run() (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); r.poller().Run(ctx) }()
	return func() { cancel(); <-done }
}

// waitSent waits until chatID got n calls.
func (r *rig) waitSent(chatID int64, n int) []fakebot.Sent {
	r.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		got := r.bot.SentTo(chatID)
		if len(got) >= n || time.Now().After(deadline) {
			if len(got) != n {
				r.t.Fatalf("chat %d: %d calls, want %d: %+v", chatID, len(got), n, got)
			}
			return got
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (r *rig) count(sql string, args ...any) int {
	r.t.Helper()
	var n int
	if err := r.uow.Q(context.Background()).QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		r.t.Fatal(err)
	}
	return n
}

// SRS-CHN-007, SRS-CHN-008, SRS-CHT-001, SRS-CHT-009, SRS-CHT-010, SRS-CHT-012 (replies
// right after the update, not after the retry interval).
func TestPoller_RepliesOnceAndResumes(t *testing.T) {
	r := newRig(t)
	stop := r.run()
	start := time.Now()
	r.bot.Push(fakebot.Inject{FromID: 77, Text: "teh 10k"})
	if got := r.waitSent(77, 1); got[0].Text != chat.NotLinked {
		t.Fatalf("unlinked reply %+v", got)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatalf("reply took %v (SRS-CHT-012 ≤ 2 s)", time.Since(start))
	}
	r.bot.Push(fakebot.Inject{FromID: 77, ChatID: -100, ChatType: "group", Text: "halo"})
	if got := r.waitSent(-100, 1); got[0].Text != chat.PrivateOnly {
		t.Fatalf("group reply %+v", got)
	}
	r.bot.Push(fakebot.Inject{FromID: 77, Photo: true})
	r.waitSent(77, 2)
	cb := r.bot.Push(fakebot.Inject{FromID: 77, CallbackData: "x", MessageID: 3})
	deadline := time.Now().Add(5 * time.Second)
	for len(r.bot.SentTo(0)) < 4 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if all := r.bot.SentTo(0); len(all) != 4 || all[3].Method != app.MethodAnswer {
		t.Fatalf("callback answer %+v", all)
	}

	// the log keeps no text for unlinked senders (SRS-CHN-008) and one row per update
	if n := r.count(`SELECT count(*) FROM capture.telegram_updates WHERE text IS NULL`); n != 4 {
		t.Fatalf("logged updates without text: %d", n)
	}
	if n := r.count(`SELECT count(*) FROM capture.telegram_updates WHERE update_id = $1 AND outcome = 'ignored'`, cb); n != 1 {
		t.Fatal("callback logged as ignored")
	}

	// a redelivered update (lost acknowledgement) is not processed again (SRS-CHT-009)
	first, _ := json.Marshal(map[string]any{"update_id": cb - 3, "message": map[string]any{"message_id": 2, "from": map[string]any{"id": 77}, "chat": map[string]any{"id": 77, "type": "private"}, "date": 1, "text": "teh 10k"}})
	stop()
	r.bot.Redeliver(first, cb-3)
	stop = r.run() // a restart resumes after the last logged update
	r.bot.Push(fakebot.Inject{FromID: 88, Text: "kopi"})
	r.waitSent(88, 1)
	// the fake records the call before the poller marks the row sent: wait for the commit
	r.waitCount(5, `SELECT count(*) FROM capture.outbox WHERE sent_at IS NOT NULL`)
	stop()
	if got := r.bot.SentTo(77); len(got) != 2 {
		t.Fatalf("redelivered update answered again: %+v", got)
	}
}

// waitCount waits until the query returns want.
func (r *rig) waitCount(want int, sql string, args ...any) {
	r.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		n := r.count(sql, args...)
		if n == want {
			return
		}
		if time.Now().After(deadline) {
			r.t.Fatalf("%s: %d, want %d", sql, n, want)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// ADR-0026 rule 3: only one poller per database (session advisory lock).
func TestPoller_OneInstance(t *testing.T) {
	r := newRig(t)
	release, ok, err := r.uow.TrySessionLock(context.Background(), telegram.PollerLock)
	if err != nil || !ok {
		t.Fatalf("lock %v %v", ok, err)
	}
	stop := r.run() // stays idle while another session holds the lock
	r.bot.Push(fakebot.Inject{FromID: 77, Text: "teh"})
	time.Sleep(300 * time.Millisecond)
	if got := r.bot.SentTo(77); len(got) != 0 {
		t.Fatalf("idle instance replied: %+v", got)
	}
	stop()
	release()
	stop = r.run()
	r.waitSent(77, 1)
	stop()
}

// ADR-0025 rule 5, ADR-0026 rule 4: undelivered replies are retried with backoff,
// Telegram's retry_after is respected, permanent failures and expired replies stop.
func TestOutbox_Retry(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	handle := app.HandleUpdate{Repo: r.repo, Links: postgres.NewLinks(r.uow), Households: noHousehold{}, Users: noName{}, UoW: r.uow, Clock: r.clock, NewID: ids.New}
	in := func(id, chatID int64) app.Incoming {
		return app.Incoming{UpdateID: id, ChatID: chatID, Private: true, FromID: chatID}
	}

	r.bot.Fail(app.MethodSend, http.StatusBadGateway, 0, 1)
	if err := handle.Execute(ctx, in(1, 77)); err != nil {
		t.Fatal(err)
	}
	if n, err := r.deliver.Execute(ctx); err != nil || n != 0 {
		t.Fatalf("first attempt: %d %v", n, err)
	}
	if n, _ := r.deliver.Execute(ctx); n != 0 {
		t.Fatal("not due before the backoff")
	}
	r.clock.add(app.ReplyBaseDelay)
	if n, err := r.deliver.Execute(ctx); err != nil || n != 1 || len(r.bot.SentTo(77)) != 1 {
		t.Fatalf("retry: %d %v", n, err)
	}

	r.bot.Fail(app.MethodSend, http.StatusTooManyRequests, 30, 1)
	_ = handle.Execute(ctx, in(2, 78))
	_, _ = r.deliver.Execute(ctx)
	r.clock.add(29 * time.Second)
	if n, _ := r.deliver.Execute(ctx); n != 0 {
		t.Fatal("sent before retry_after")
	}
	r.clock.add(time.Second)
	if n, _ := r.deliver.Execute(ctx); n != 1 {
		t.Fatal("not sent after retry_after")
	}

	r.bot.Fail(app.MethodSend, http.StatusForbidden, 0, 1) // the user blocked the bot
	_ = handle.Execute(ctx, in(3, 79))
	_, _ = r.deliver.Execute(ctx)
	if n := r.count(`SELECT count(*) FROM capture.outbox WHERE chat_id = 79 AND failed_at IS NOT NULL AND attempts = 0`); n != 1 {
		t.Fatal("permanent failure not marked")
	}

	r.bot.Fail(app.MethodSend, http.StatusInternalServerError, 0, 100)
	_ = handle.Execute(ctx, in(4, 80))
	_, _ = r.deliver.Execute(ctx)
	r.clock.add(app.ReplyTTL + time.Hour)
	_, _ = r.deliver.Execute(ctx)
	if n := r.count(`SELECT count(*) FROM capture.outbox WHERE chat_id = 80 AND failed_at IS NOT NULL AND last_error = 'expired'`); n != 1 {
		t.Fatal("expired reply not dropped")
	}
	// a repeated update queues nothing (BR-024)
	if err := handle.Execute(ctx, in(1, 77)); err != nil {
		t.Fatal(err)
	}
	if n := r.count(`SELECT count(*) FROM capture.outbox WHERE chat_id = 77`); n != 1 {
		t.Fatalf("repeat queued a reply: %d", n)
	}
}
