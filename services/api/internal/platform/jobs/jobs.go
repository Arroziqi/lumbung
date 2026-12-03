// Package jobs is the in-process job runner of ADR-0027: named jobs run on an interval
// inside the API process, each run in its own database transaction that first takes a
// transaction-scoped advisory lock keyed by the job's name, so only one instance runs a
// job at a time. Jobs decide what to do from stored state and the platform clock, never
// from "the tick happened" (ADR-0027 rule 4). Modules own their job functions; the
// runner owns scheduling only.
package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"lumbung/services/api/internal/platform/database"
)

// Defaults (ADR-0027 rules 2 and 6).
const (
	// DefaultStartDelay is the wait before the catch-up run after start, so the API is
	// serving before jobs compete for connections.
	DefaultStartDelay = 2 * time.Second
	// DefaultTimeout bounds one run; a run is not cancelled by shutdown (its
	// transaction finishes), only by this timeout.
	DefaultTimeout = time.Minute
)

// Func is the work of one run. It runs inside the job's transaction (ctx carries it, so
// UnitOfWork.Do and UnitOfWork.Q join it) while the job's advisory lock is held.
type Func func(ctx context.Context) error

// Job is a named function run every interval.
type Job struct {
	Name    string        // unique; also the advisory lock key
	Every   time.Duration // interval between runs (> 0)
	Timeout time.Duration // per run; 0 = DefaultTimeout
	Run     Func
}

// UnitOfWork is the transaction boundary (database.UnitOfWork).
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
	Q(ctx context.Context) database.DBTX
}

// Outcome of one tick.
type Outcome string

const (
	Ran     Outcome = "ran"     // the job ran and its transaction committed
	Skipped Outcome = "skipped" // another instance held the lock
	Failed  Outcome = "failed"  // the job returned an error or panicked; rolled back
)

// Runner schedules jobs. Register every job with Add before Start.
type Runner struct {
	uow        UnitOfWork
	log        *slog.Logger
	jobs       []Job
	startDelay time.Duration
	after      func(time.Duration) <-chan time.Time
	wg         sync.WaitGroup
	started    bool
}

// Option changes a Runner (tests).
type Option func(*Runner)

// WithStartDelay sets the wait before the first run.
func WithStartDelay(d time.Duration) Option { return func(r *Runner) { r.startDelay = d } }

// WithTimer replaces time.After, so tests fire ticks on demand.
func WithTimer(after func(time.Duration) <-chan time.Time) Option {
	return func(r *Runner) { r.after = after }
}

// New returns a runner with no jobs.
func New(uow UnitOfWork, log *slog.Logger, opts ...Option) *Runner {
	r := &Runner{uow: uow, log: log, startDelay: DefaultStartDelay, after: time.After}
	for _, o := range opts {
		o(r)
	}
	return r
}

// Add registers a job. A duplicate name, a non-positive interval, a nil function or a
// call after Start is a programming error and panics.
func (r *Runner) Add(j Job) {
	switch {
	case r.started:
		panic("jobs: Add after Start")
	case j.Name == "" || j.Run == nil || j.Every <= 0:
		panic(fmt.Sprintf("jobs: invalid job %q", j.Name))
	}
	for _, x := range r.jobs {
		if x.Name == j.Name {
			panic(fmt.Sprintf("jobs: duplicate job %q", j.Name))
		}
	}
	if j.Timeout <= 0 {
		j.Timeout = DefaultTimeout
	}
	r.jobs = append(r.jobs, j)
}

// Names lists the registered jobs in registration order.
func (r *Runner) Names() []string {
	out := make([]string, len(r.jobs))
	for i, j := range r.jobs {
		out[i] = j.Name
	}
	return out
}

// Start runs every job once after the start delay (catch-up) and then every interval,
// until ctx is cancelled. Wait returns when every loop has stopped; a run in progress
// finishes its transaction first (ADR-0027 rule 6).
func (r *Runner) Start(ctx context.Context) {
	r.started = true
	for _, j := range r.jobs {
		r.wg.Add(1)
		go func() {
			defer r.wg.Done()
			wait := r.startDelay
			for {
				select {
				case <-ctx.Done():
					return
				case <-r.after(wait):
				}
				_, _ = r.tick(ctx, j) // outcome and error are logged by tick
				wait = j.Every
			}
		}()
	}
}

// Wait blocks until the loops started by Start have stopped.
func (r *Runner) Wait() { r.wg.Wait() }

// RunNow runs one tick of the named job now, as the scheduler would (tests, and any
// caller that needs a run without waiting for the interval).
func (r *Runner) RunNow(ctx context.Context, name string) (Outcome, error) {
	for _, j := range r.jobs {
		if j.Name == name {
			return r.tick(ctx, j)
		}
	}
	return Failed, fmt.Errorf("jobs: no job %q", name)
}

// errSkipped rolls back the empty transaction of a skipped tick.
var errSkipped = errors.New("jobs: lock held elsewhere")

// tick runs j in a transaction holding its advisory lock. Shutdown does not cancel a
// run in progress; the job's timeout does.
func (r *Runner) tick(parent context.Context, j Job) (out Outcome, err error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), j.Timeout)
	defer cancel()
	start := time.Now()
	defer func() {
		d := time.Since(start)
		switch out {
		case Failed:
			r.log.Error("job failed", "job", j.Name, "duration_ms", d.Milliseconds(), "err", err)
		default:
			r.log.Debug("job tick", "job", j.Name, "outcome", string(out), "duration_ms", d.Milliseconds())
		}
	}()
	err = r.uow.Do(ctx, func(ctx context.Context) error {
		var got bool
		if err := r.uow.Q(ctx).QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(hashtextextended($1, 0))`, "jobs:"+j.Name).Scan(&got); err != nil {
			return fmt.Errorf("advisory lock: %w", err)
		}
		if !got {
			return errSkipped
		}
		return safeRun(ctx, j)
	})
	switch {
	case errors.Is(err, errSkipped):
		return Skipped, nil
	case err != nil:
		return Failed, err
	}
	return Ran, nil
}

// safeRun turns a panic into an error inside the transaction, so it is rolled back and
// its connection released.
func safeRun(ctx context.Context, j Job) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("jobs: %s panicked: %v", j.Name, p)
		}
	}()
	return j.Run(ctx)
}
