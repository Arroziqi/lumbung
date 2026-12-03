package jobs_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"lumbung/services/api/internal/platform/clock"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/database/dbtest"
	"lumbung/services/api/internal/platform/jobs"
)

// ADR-0027 rules 3–5 against PostgreSQL: two API instances (two runners on one database)
// never run a job at the same time; a run commits or rolls back as one transaction; jobs
// read "now" from the platform clock, so TEST_CLOCK controls them.
func TestRunner_PostgreSQL(t *testing.T) {
	pool := dbtest.New(t, database.PlatformMigrations())
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `CREATE TABLE job_runs (name TEXT NOT NULL, at TIMESTAMPTZ NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	uow := database.NewUnitOfWork(pool)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	clk := clock.StartingAt(time.Date(2026, time.November, 30, 0, 5, 0, 0, time.UTC)) // Monday 07:05 WIB

	entered, release := make(chan struct{}), make(chan struct{})
	record := func(name string, block bool) jobs.Func {
		return func(ctx context.Context) error {
			if _, err := uow.Q(ctx).Exec(ctx, `INSERT INTO job_runs VALUES ($1, $2)`, name, clk.Now()); err != nil {
				return err
			}
			if block {
				close(entered)
				<-release
			}
			return nil
		}
	}
	a := jobs.New(uow, log)
	a.Add(jobs.Job{Name: "recap", Every: time.Minute, Run: record("a", true)})
	b := jobs.New(uow, log)
	b.Add(jobs.Job{Name: "recap", Every: time.Minute, Run: record("b", false)})
	b.Add(jobs.Job{Name: "cleanup", Every: time.Minute, Run: record("b-cleanup", false)})

	done := make(chan jobs.Outcome)
	go func() {
		out, err := a.RunNow(ctx, "recap")
		if err != nil {
			t.Error(err)
		}
		done <- out
	}()
	<-entered
	if out, err := b.RunNow(ctx, "recap"); out != jobs.Skipped || err != nil {
		t.Fatalf("second instance while the first runs: %s %v", out, err)
	}
	if out, err := b.RunNow(ctx, "cleanup"); out != jobs.Ran || err != nil {
		t.Fatalf("another job is not blocked: %s %v", out, err)
	}
	close(release)
	if out := <-done; out != jobs.Ran {
		t.Fatalf("first instance: %s", out)
	}
	// the lock is transaction-scoped: released at commit
	if out, err := b.RunNow(ctx, "recap"); out != jobs.Ran || err != nil {
		t.Fatalf("after the first commit: %s %v", out, err)
	}

	fail := jobs.New(uow, log)
	fail.Add(jobs.Job{Name: "half", Every: time.Minute, Run: func(ctx context.Context) error {
		if err := record("half", false)(ctx); err != nil {
			return err
		}
		return errors.New("outbox send failed")
	}})
	if out, _ := fail.RunNow(ctx, "half"); out != jobs.Failed {
		t.Fatalf("failing job: %s", out)
	}

	rows, err := pool.Query(ctx, `SELECT name, at FROM job_runs ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		var at time.Time
		if err := rows.Scan(&name, &at); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
		if at.Before(time.Date(2026, time.November, 30, 0, 5, 0, 0, time.UTC)) || at.After(time.Date(2026, time.November, 30, 0, 6, 0, 0, time.UTC)) {
			t.Errorf("%s ran at %v: not the test clock", name, at)
		}
	}
	if got := len(names); got != 3 || names[0] != "a" || names[1] != "b" || names[2] != "b-cleanup" {
		t.Fatalf("committed runs %v (the failed run must be rolled back)", names)
	}
}
