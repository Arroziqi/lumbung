package jobs

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"lumbung/services/api/internal/platform/database"
)

// fakeUoW runs fn directly; the lock query answers `locked`.
type fakeUoW struct {
	mu        sync.Mutex
	locked    bool
	rollbacks int
	commits   int
}

type row struct{ v bool }

func (r row) Scan(dest ...any) error { *(dest[0].(*bool)) = r.v; return nil }

type db struct{ u *fakeUoW }

func (db) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}
func (db) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, errors.New("unused") }
func (d db) QueryRow(_ context.Context, sql string, _ ...any) pgx.Row {
	d.u.mu.Lock()
	defer d.u.mu.Unlock()
	return row{v: !d.u.locked && strings.Contains(sql, "pg_try_advisory_xact_lock")}
}
func (db) SendBatch(context.Context, *pgx.Batch) pgx.BatchResults { return nil }
func (db) CopyFrom(context.Context, pgx.Identifier, []string, pgx.CopyFromSource) (int64, error) {
	return 0, nil
}

func (u *fakeUoW) Do(ctx context.Context, fn func(context.Context) error) error {
	err := fn(ctx)
	u.mu.Lock()
	defer u.mu.Unlock()
	if err != nil {
		u.rollbacks++
	} else {
		u.commits++
	}
	return err
}
func (u *fakeUoW) Q(context.Context) database.DBTX { return db{u} }

// timer hands out one channel per wait and records the durations asked for.
type timer struct {
	mu    sync.Mutex
	waits []time.Duration
	chans chan chan time.Time
}

func newTimer() *timer { return &timer{chans: make(chan chan time.Time, 16)} }

func (t *timer) after(d time.Duration) <-chan time.Time {
	c := make(chan time.Time, 1)
	t.mu.Lock()
	t.waits = append(t.waits, d)
	t.mu.Unlock()
	t.chans <- c
	return c
}

// fire releases the next wait.
func (t *timer) fire(tb testing.TB) {
	tb.Helper()
	select {
	case c := <-t.chans:
		c <- time.Time{}
	case <-time.After(2 * time.Second):
		tb.Fatal("no wait to fire")
	}
}

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)) }

// ADR-0027 rule 2: catch-up run after the start delay, then every interval; rule 6:
// shutdown stops the loop and lets a run in progress finish.
func TestSchedule_ADR0027(t *testing.T) {
	tm := newTimer()
	u := &fakeUoW{}
	r := New(u, quiet(), WithStartDelay(3*time.Second), WithTimer(tm.after))
	runs := make(chan context.Context, 8)
	release := make(chan struct{})
	r.Add(Job{Name: "reply-retry", Every: 5 * time.Second, Run: func(ctx context.Context) error {
		runs <- ctx
		<-release
		return nil
	}})
	ctx, cancel := context.WithCancel(context.Background())
	r.Start(ctx)

	tm.fire(t) // catch-up
	first := <-runs
	release <- struct{}{}
	tm.fire(t) // first interval
	second := <-runs
	cancel() // shutdown during the second run
	if second.Err() != nil {
		t.Fatal("shutdown must not cancel a run in progress")
	}
	done := make(chan struct{})
	go func() { r.Wait(); close(done) }()
	select {
	case <-done:
		t.Fatal("Wait returned before the run finished")
	case <-time.After(50 * time.Millisecond):
	}
	release <- struct{}{}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Wait did not return after shutdown")
	}
	if _, ok := first.Deadline(); !ok {
		t.Error("a run has the job's timeout")
	}
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if len(tm.waits) < 2 || tm.waits[0] != 3*time.Second || tm.waits[1] != 5*time.Second {
		t.Fatalf("waits %v", tm.waits)
	}
	if u.commits != 2 {
		t.Fatalf("commits %d", u.commits)
	}
}

// ADR-0027 rule 3 (lock held elsewhere → skipped) and failures roll back.
func TestTick_Outcomes(t *testing.T) {
	ctx := context.Background()
	var logs bytes.Buffer
	u := &fakeUoW{}
	r := New(u, slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	calls := 0
	r.Add(Job{Name: "ok", Every: time.Hour, Run: func(context.Context) error { calls++; return nil }})
	r.Add(Job{Name: "boom", Every: time.Hour, Run: func(context.Context) error { return errors.New("smtp down") }})
	r.Add(Job{Name: "panic", Every: time.Hour, Timeout: time.Second, Run: func(context.Context) error { panic("nil map") }})

	if out, err := r.RunNow(ctx, "ok"); out != Ran || err != nil || calls != 1 {
		t.Fatalf("ok: %s %v", out, err)
	}
	u.locked = true
	if out, err := r.RunNow(ctx, "ok"); out != Skipped || err != nil || calls != 1 {
		t.Fatalf("locked: %s %v", out, err)
	}
	u.locked = false
	if out, err := r.RunNow(ctx, "boom"); out != Failed || err == nil || err.Error() != "smtp down" {
		t.Fatalf("boom: %s %v", out, err)
	}
	if out, err := r.RunNow(ctx, "panic"); out != Failed || err == nil || !strings.Contains(err.Error(), "panic panicked: nil map") {
		t.Fatalf("panic: %s %v", out, err)
	}
	if u.rollbacks != 3 { // skipped, boom, panic
		t.Fatalf("rollbacks %d", u.rollbacks)
	}
	if _, err := r.RunNow(ctx, "nope"); err == nil {
		t.Fatal("unknown job")
	}
	for _, want := range []string{`level=ERROR msg="job failed" job=boom`, `level=DEBUG msg="job tick" job=ok outcome=ran`, "outcome=skipped"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log lacks %q:\n%s", want, logs.String())
		}
	}
	if got := strings.Join(r.Names(), ","); got != "ok,boom,panic" {
		t.Fatalf("names %s", got)
	}
}

func TestAdd_Rejects(t *testing.T) {
	ok := Job{Name: "a", Every: time.Second, Run: func(context.Context) error { return nil }}
	for name, f := range map[string]func(r *Runner){
		"no name":     func(r *Runner) { r.Add(Job{Every: time.Second, Run: ok.Run}) },
		"no interval": func(r *Runner) { r.Add(Job{Name: "a", Run: ok.Run}) },
		"no func":     func(r *Runner) { r.Add(Job{Name: "a", Every: time.Second}) },
		"duplicate":   func(r *Runner) { r.Add(ok); r.Add(ok) },
		"after start": func(r *Runner) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			r.Start(ctx)
			r.Add(ok)
		},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("want panic")
				}
			}()
			f(New(&fakeUoW{}, quiet()))
		})
	}
	r := New(&fakeUoW{}, quiet())
	r.Add(ok)
	if r.jobs[0].Timeout != DefaultTimeout {
		t.Fatal("default timeout")
	}
}
