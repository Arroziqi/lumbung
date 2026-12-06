package app

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/budgeting/internal/domain"
)

const (
	monthsAhead = 12  // SRS-BUD-002
	maxReason   = 500 // SRS-BUD-003
)

func today(a actor.Actor, now time.Time) calendar.Date {
	loc := a.Timezone
	if loc == nil {
		loc = time.UTC
	}
	return calendar.Today(now, loc)
}

// actuals reads the period's daily spending once and answers A(a,b) from it, so every
// rollover of one operation sees the same ledger data (budget engine §4.2).
func (d *Deps) actuals(ctx context.Context, householdID ids.ID, p calendar.Period) (domain.Actuals, map[string]money.IDR, error) {
	byDay, err := d.Spending.ByDay(ctx, householdID, p.First(), p.Last())
	if err != nil {
		return nil, nil, err
	}
	return func(from, to calendar.Date) money.IDR {
		var sum money.IDR
		for k, v := range byDay {
			if k >= from.String() && k <= to.String() {
				sum += v
			}
		}
		return sum
	}, byDay, nil
}

// persist writes allocation revisions for changes (in order) and saves every segment
// whose status, target or revision moved (SRS-BUD-008).
func (d *Deps) persist(ctx context.Context, s *Stored, before []domain.Segment, changes []domain.Change, by *ids.ID, now time.Time) error {
	moved := map[int]bool{}
	for _, c := range changes {
		s.Allocs[c.Index].Revision++
		moved[c.Index] = true
		who := by
		if c.Reason == domain.ReasonRollover {
			who = nil // rollovers are not triggered by a person (database schema §6)
		}
		if err := d.Budgets.AddAllocationRevision(ctx, s.Allocs[c.Index], c.Target, c.Reason, who, now); err != nil {
			return err
		}
	}
	for i, seg := range s.Budget.Segments {
		if moved[i] || seg.Status != before[i].Status {
			if err := d.Budgets.SaveAllocation(ctx, s.Allocs[i], seg, now); err != nil {
				return err
			}
		}
	}
	return nil
}

func snapshot(b domain.Budget) []domain.Segment { return append([]domain.Segment(nil), b.Segments...) }

// Detail is a reconciled budget with its spending (contract MonthlyBudgetDetail).
type Detail struct {
	Stored
	Actual    money.IDR
	Remaining money.IDR
	// UtilizationTenths is round_half_up(actual ÷ amount × 1000), i.e. percent × 10; nil
	// when the amount is 0 (SRS-RPT rules: 1 decimal, null when the divisor is 0).
	UtilizationTenths *int64
	SegmentActual     []money.IDR
	Created           bool
}

func detail(s Stored, actual domain.Actuals) Detail {
	b := s.Budget
	d := Detail{Stored: s, Actual: actual(b.Period.First(), b.Period.Last())}
	d.Remaining = b.Amount - d.Actual
	if b.Amount > 0 {
		t := (int64(d.Actual)*1000*2 + int64(b.Amount)) / (2 * int64(b.Amount))
		d.UtilizationTenths = &t
	}
	for _, seg := range b.Segments {
		d.SegmentActual = append(d.SegmentActual, actual(seg.Start, seg.End))
	}
	return d
}

// load locks, reconciles and persists the budget of p (ADR-0007; SRS-BUD-010).
func (d *Deps) load(ctx context.Context, a actor.Actor, p calendar.Period, now time.Time) (Stored, domain.Actuals, error) {
	s, err := d.Budgets.ForUpdate(ctx, a.HouseholdID, p.Start)
	if err != nil {
		return Stored{}, nil, err
	}
	if s.Budget.Period != p { // a future budget left behind by a start-day change (OQ-30)
		return Stored{}, nil, ErrNotFound
	}
	actual, _, err := d.actuals(ctx, a.HouseholdID, p)
	if err != nil {
		return Stored{}, nil, err
	}
	before := snapshot(s.Budget)
	changes := s.Budget.Reconcile(today(a, now), actual)
	return s, actual, d.persist(ctx, &s, before, changes, nil, now)
}

// PutCmd sets the budget of a period.
type PutCmd struct {
	Period string
	Amount *int64
	Reason *string
}

// PutBudget creates or changes a monthly budget (owner; US-015, US-017; SRS-BUD-001..005;
// budget engine §4.5): new → initial allocation then reconcile; changed amount →
// reconcile, budget revision, future rebalance; same amount → reconcile only.
type PutBudget struct{ *Deps }

// Execute validates and applies the change in one transaction.
func (uc PutBudget) Execute(ctx context.Context, a actor.Actor, cmd PutCmd) (Detail, error) {
	if !a.IsOwner() {
		return Detail{}, apperr.Forbidden()
	}
	now := uc.Clock.Now().UTC()
	td := today(a, now)
	tl, err := uc.timeline(ctx, a.HouseholdID)
	if err != nil {
		return Detail{}, err
	}
	p, err := ResolvePeriod(tl, cmd.Period)
	if err != nil {
		return Detail{}, err
	}
	var errs []apperr.FieldError
	if cur := tl.PeriodOf(td).Start; p.Start.After(calendar.NewDate(cur.Year(), cur.Month()+monthsAhead, cur.Day())) {
		errs = append(errs, apperr.FieldError{Field: "period", Code: "period_too_far"})
	}
	if cmd.Amount == nil {
		errs = append(errs, apperr.FieldError{Field: "amount", Code: "required"})
	} else if *cmd.Amount < 0 || money.IDR(*cmd.Amount) > money.MaxBudget {
		errs = append(errs, apperr.FieldError{Field: "amount", Code: "out_of_range"})
	}
	var reason *string
	if cmd.Reason != nil {
		if r := strings.TrimSpace(*cmd.Reason); r != "" {
			if utf8.RuneCountInString(r) > maxReason {
				errs = append(errs, apperr.FieldError{Field: "reason", Code: "too_long"})
			}
			reason = &r
		}
	}
	if len(errs) > 0 {
		return Detail{}, apperr.Validation(errs...)
	}
	amt := money.IDR(*cmd.Amount)
	by := a.UserID
	var out Detail
	run := func() error {
		return uc.UoW.Do(ctx, func(ctx context.Context) error {
			s, actual, err := uc.load(ctx, a, p, now)
			if errors.Is(err, ErrNotFound) {
				return uc.create(ctx, a, p, amt, reason, now, &out)
			}
			if err != nil {
				return err
			}
			if s.Budget.Amount != amt {
				before := snapshot(s.Budget)
				s.Budget.Amount = amt
				s.Revision++
				if err := uc.Budgets.UpdateAmount(ctx, s, now); err != nil {
					return err
				}
				if err := uc.Budgets.AddRevision(ctx, s.ID, Revision{Number: s.Revision, Amount: amt, Reason: reason, ChangedBy: by, CreatedAt: now}); err != nil {
					return err
				}
				changes := s.Budget.RebalanceFuture(td, actual, domain.ReasonBudget)
				if err := uc.persist(ctx, &s, before, changes, &by, now); err != nil {
					return err
				}
				s.UpdatedAt = now
			}
			out = detail(s, actual)
			return nil
		})
	}
	err = run()
	if errors.Is(err, ErrExists) { // created concurrently: apply as a change instead
		err = run()
	}
	return out, err
}

func (uc PutBudget) create(ctx context.Context, a actor.Actor, p calendar.Period, amt money.IDR, reason *string, now time.Time, out *Detail) error {
	actual, _, err := uc.actuals(ctx, a.HouseholdID, p)
	if err != nil {
		return err
	}
	td := today(a, now)
	b, initial := domain.InitialAllocation(p, amt, td, actual)
	s := Stored{ID: ids.New(), HouseholdID: a.HouseholdID, Revision: 1, UpdatedAt: now, Budget: b, Allocs: make([]Alloc, len(b.Segments))}
	for i := range s.Allocs {
		s.Allocs[i] = Alloc{ID: ids.New()}
	}
	// Rows are inserted with the state after creation and reconcile; revisions then
	// replay every change in order.
	changes := append(append([]domain.Change(nil), initial...), s.Budget.Reconcile(td, actual)...)
	final := s
	final.Allocs = append([]Alloc(nil), s.Allocs...)
	for _, c := range changes {
		final.Allocs[c.Index].Revision++
	}
	if err := uc.Budgets.Insert(ctx, final, a.UserID, now); err != nil {
		return err
	}
	if err := uc.Budgets.AddRevision(ctx, s.ID, Revision{Number: 1, Amount: amt, Reason: reason, ChangedBy: a.UserID, CreatedAt: now}); err != nil {
		return err
	}
	by := a.UserID
	for _, c := range changes {
		s.Allocs[c.Index].Revision++
		who := &by
		if c.Reason == domain.ReasonRollover {
			who = nil
		}
		if err := uc.Budgets.AddAllocationRevision(ctx, s.Allocs[c.Index], c.Target, c.Reason, who, now); err != nil {
			return err
		}
	}
	*out = detail(s, actual)
	out.Created = true
	return nil
}

// GetBudget returns the reconciled budget of a period (any member; US-016).
type GetBudget struct{ *Deps }

// Execute reconciles under the row lock before reading (budget engine §4.5).
func (uc GetBudget) Execute(ctx context.Context, a actor.Actor, period string) (Detail, error) {
	p, err := uc.resolve(ctx, a.HouseholdID, period)
	if err != nil {
		return Detail{}, err
	}
	var out Detail
	err = uc.UoW.Do(ctx, func(ctx context.Context) error {
		s, actual, err := uc.load(ctx, a, p, uc.Clock.Now().UTC())
		if err != nil {
			return err
		}
		out = detail(s, actual)
		return nil
	})
	if errors.Is(err, ErrNotFound) {
		return Detail{}, apperr.NotFound()
	}
	return out, err
}

// ListBudgets returns the budgets whose period starts in a year, each reconciled (any
// member).
type ListBudgets struct{ *Deps }

// Execute validates the year (2000–9999) and reconciles every budget it returns. A
// future budget left behind by a start-day change is not listed (OQ-30).
func (uc ListBudgets) Execute(ctx context.Context, a actor.Actor, year int) ([]Stored, error) {
	if year < 2000 || year > 9999 {
		return nil, apperr.Validation(apperr.FieldError{Field: "year", Code: "out_of_range"})
	}
	var out []Stored
	err := uc.UoW.Do(ctx, func(ctx context.Context) error {
		tl, err := uc.timeline(ctx, a.HouseholdID)
		if err != nil {
			return err
		}
		stored, err := uc.Budgets.Periods(ctx, a.HouseholdID, calendar.NewDate(year, time.January, 1), calendar.NewDate(year+1, time.January, 1))
		if err != nil {
			return err
		}
		now := uc.Clock.Now().UTC()
		for _, sp := range stored {
			if tl.PeriodOf(sp.Period.Start) != sp.Period {
				continue
			}
			s, _, err := uc.load(ctx, a, sp.Period, now)
			if err != nil {
				return err
			}
			out = append(out, s)
		}
		return nil
	})
	return out, err
}

// RevisionView is a revision with its author.
type RevisionView struct {
	Revision
	ChangedByUser UserInfo
}

// ListRevisions returns the budget history of a period, newest first (AC-017-2).
type ListRevisions struct{ *Deps }

// Execute answers not_found when the period has no budget.
func (uc ListRevisions) Execute(ctx context.Context, a actor.Actor, period string) ([]RevisionView, error) {
	p, err := uc.resolve(ctx, a.HouseholdID, period)
	if err != nil {
		return nil, err
	}
	id, stored, err := uc.Budgets.ID(ctx, a.HouseholdID, p.Start)
	if errors.Is(err, ErrNotFound) || (err == nil && stored != p) {
		return nil, apperr.NotFound()
	}
	if err != nil {
		return nil, err
	}
	revs, err := uc.Budgets.Revisions(ctx, id)
	if err != nil {
		return nil, err
	}
	var who []ids.ID
	for _, r := range revs {
		who = append(who, r.ChangedBy)
	}
	users, err := uc.Users.Users(ctx, who)
	if err != nil {
		return nil, err
	}
	out := make([]RevisionView, 0, len(revs))
	for _, r := range revs {
		out = append(out, RevisionView{Revision: r, ChangedByUser: users[r.ChangedBy]})
	}
	return out, nil
}

// ReadBudget serves the BudgetReader contract (reporting): the reconciled budget of a
// period, read like getBudget (budget engine §4.5 "any budgeting/reporting read").
type ReadBudget struct{ *Deps }

// Execute returns ErrNotFound when the period has no budget.
func (uc ReadBudget) Execute(ctx context.Context, a actor.Actor, p calendar.Period) (Stored, error) {
	var out Stored
	err := uc.UoW.Do(ctx, func(ctx context.Context) error {
		s, _, err := uc.load(ctx, a, p, uc.Clock.Now().UTC())
		out = s
		return err
	})
	return out, err
}
