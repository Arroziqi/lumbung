package app

import (
	"context"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/budgeting/internal/domain"
)

// timeline loads the household's budget periods (budget engine §9).
func (d *Deps) timeline(ctx context.Context, householdID ids.ID) (domain.Timeline, error) {
	cs, err := d.Periods.Changes(ctx, householdID)
	if err != nil {
		return domain.Timeline{}, err
	}
	return domain.NewTimeline(cs), nil
}

func (d *Deps) resolve(ctx context.Context, householdID ids.ID, raw string) (calendar.Period, error) {
	tl, err := d.timeline(ctx, householdID)
	if err != nil {
		return calendar.Period{}, err
	}
	return ResolvePeriod(tl, raw)
}

// ResolvePeriod reads a period path value (ADR-0031 decision 4): the period's start date
// YYYY-MM-DD, or YYYY-MM for a period that starts on the 1st of that month. Any other
// date is not a period of the household: 422 not_period_start.
func ResolvePeriod(tl domain.Timeline, raw string) (calendar.Period, error) {
	return resolveOn(tl, "period", raw)
}

func resolveOn(tl domain.Timeline, field, raw string) (calendar.Period, error) {
	invalid := apperr.Validation(apperr.FieldError{Field: field, Code: "invalid_format"})
	var start calendar.Date
	switch len(raw) {
	case len("2006-01"):
		m, err := calendar.ParsePeriod(raw)
		if err != nil {
			return calendar.Period{}, invalid
		}
		start = m.Start
	case len(time.DateOnly):
		d, err := calendar.ParseDate(raw)
		if err != nil {
			return calendar.Period{}, invalid
		}
		start = d
	default:
		return calendar.Period{}, invalid
	}
	if start.Year() < 2000 || start.Year() > 9999 {
		return calendar.Period{}, invalid
	}
	p := tl.PeriodOf(start)
	if p.Start != start {
		return calendar.Period{}, apperr.Validation(apperr.FieldError{Field: field, Code: "not_period_start"})
	}
	return p, nil
}

// PendingChange is a start-day change that has not taken effect (BR-033).
type PendingChange struct {
	StartDay      int
	EffectiveFrom calendar.Date
	// Transition is nil when the change needs no transition period.
	Transition *calendar.Period
	// Suggested is the transition period's suggested budget (BR-033 rule 3); nil without a
	// transition period or an earlier budget.
	Suggested *money.IDR
}

// PeriodSettings is the household's budget period setting (S-22, SRS-PER-001).
type PeriodSettings struct {
	StartDay            int // start day of the regular periods in effect today
	Current             calendar.Period
	CurrentIsTransition bool
	Pending             *PendingChange
}

func (d *Deps) settings(ctx context.Context, householdID ids.ID, tl domain.Timeline, td calendar.Date) (PeriodSettings, error) {
	cur := tl.PeriodOf(td)
	out := PeriodSettings{StartDay: tl.StartDayOn(td), Current: cur, CurrentIsTransition: tl.IsTransition(cur)}
	pc, ok := tl.Pending(td)
	if !ok {
		return out, nil
	}
	pending := &PendingChange{StartDay: pc.StartDay, EffectiveFrom: pc.EffectiveFrom}
	if tp, ok := pc.Transition(); ok {
		pending.Transition = &tp
		last, found, err := d.Budgets.LastBefore(ctx, householdID, tp.Start)
		if err != nil {
			return PeriodSettings{}, err
		}
		if found {
			v := min(domain.SuggestedBudget(last.Amount, tp.Days()), money.MaxBudget)
			pending.Suggested = &v
		}
	}
	out.Pending = pending
	return out, nil
}

// GetPeriodSettings returns the budget period setting (any member; US-040).
type GetPeriodSettings struct{ *Deps }

// Execute reads the setting with "today" in the household's timezone.
func (uc GetPeriodSettings) Execute(ctx context.Context, a actor.Actor) (PeriodSettings, error) {
	td := today(a, uc.Clock.Now().UTC())
	tl, err := uc.timeline(ctx, a.HouseholdID)
	if err != nil {
		return PeriodSettings{}, err
	}
	return uc.settings(ctx, a.HouseholdID, tl, td)
}

// ChangeStartDay sets the start day (owner only; SRS-PER-002, BR-033, AC-040-1, 3, 5).
// The current period runs to its end; a pending change is replaced. Budgets already set
// for future periods whose dates change keep their amount and are spread over the new
// dates (OQ-30); past and current periods are never touched (SRS-PER-004).
type ChangeStartDay struct{ *Deps }

// Execute validates 1–28 and applies the change in one transaction.
func (uc ChangeStartDay) Execute(ctx context.Context, a actor.Actor, startDay *int) (PeriodSettings, error) {
	if !a.IsOwner() {
		return PeriodSettings{}, apperr.Forbidden()
	}
	if startDay == nil {
		return PeriodSettings{}, apperr.Validation(apperr.FieldError{Field: "start_day", Code: "required"})
	}
	if *startDay < calendar.MinStartDay || *startDay > calendar.MaxStartDay {
		return PeriodSettings{}, apperr.Validation(apperr.FieldError{Field: "start_day", Code: "out_of_range"})
	}
	return uc.apply(ctx, a, func(tl domain.Timeline, td calendar.Date) (domain.Timeline, *domain.PeriodChange) {
		return tl.ChangeStartDay(td, *startDay)
	})
}

// CancelPeriodChange drops the pending start-day change (owner only; S-22). Without one
// it changes nothing.
type CancelPeriodChange struct{ *Deps }

// Execute applies the cancel in one transaction.
func (uc CancelPeriodChange) Execute(ctx context.Context, a actor.Actor) (PeriodSettings, error) {
	if !a.IsOwner() {
		return PeriodSettings{}, apperr.Forbidden()
	}
	return uc.apply(ctx, a, func(tl domain.Timeline, td calendar.Date) (domain.Timeline, *domain.PeriodChange) {
		return tl.Applied(td), nil
	})
}

func (d *Deps) apply(ctx context.Context, a actor.Actor, change func(domain.Timeline, calendar.Date) (domain.Timeline, *domain.PeriodChange)) (PeriodSettings, error) {
	now := d.Clock.Now().UTC()
	td := today(a, now)
	var out PeriodSettings
	err := d.UoW.Do(ctx, func(ctx context.Context) error {
		if err := d.Periods.Lock(ctx, a.HouseholdID); err != nil {
			return err
		}
		tl, err := d.timeline(ctx, a.HouseholdID)
		if err != nil {
			return err
		}
		next, c := change(tl, td)
		if err := d.Periods.DeletePending(ctx, a.HouseholdID, td); err != nil {
			return err
		}
		if c != nil {
			if err := d.Periods.Insert(ctx, a.HouseholdID, *c, a.UserID, now); err != nil {
				return err
			}
		}
		if err := d.refit(ctx, a, next, td, now); err != nil {
			return err
		}
		out, err = d.settings(ctx, a.HouseholdID, next, td)
		return err
	})
	return out, err
}

// refit spreads each future budget whose period start is still a period start, but whose
// end moved, over its new dates (OQ-30). Nothing in a future period has started, so this
// is an initial allocation of the same amount; the old allocation rows stay, superseded,
// with their revisions. Budgets whose start is no longer a period start are left as they
// are and are not read (load, ListBudgets).
func (d *Deps) refit(ctx context.Context, a actor.Actor, tl domain.Timeline, td calendar.Date, now time.Time) error {
	future, err := d.Budgets.Periods(ctx, a.HouseholdID, td.AddDays(1), calendar.NewDate(10000, time.January, 1))
	if err != nil {
		return err
	}
	none := func(_, _ calendar.Date) money.IDR { return 0 }
	by := a.UserID
	for _, sp := range future {
		np := tl.PeriodOf(sp.Period.Start)
		if np.Start != sp.Period.Start || np == sp.Period {
			continue
		}
		s, err := d.Budgets.ForUpdate(ctx, a.HouseholdID, sp.Period.Start)
		if err != nil {
			return err
		}
		b, initial := domain.InitialAllocation(np, s.Budget.Amount, td, none)
		s.Budget = b
		s.Allocs = make([]Alloc, len(b.Segments))
		for i := range s.Allocs {
			s.Allocs[i] = Alloc{ID: ids.New(), Revision: 1}
		}
		if err := d.Budgets.Refit(ctx, s, now); err != nil {
			return err
		}
		for _, c := range initial {
			if err := d.Budgets.AddAllocationRevision(ctx, s.Allocs[c.Index], c.Target, c.Reason, &by, now); err != nil {
				return err
			}
		}
	}
	return nil
}

// PeriodInfo is a period with its transition flag (PeriodReader, budget-periods list).
type PeriodInfo struct {
	calendar.Period
	Transition bool
}

func infos(tl domain.Timeline, ps ...calendar.Period) []PeriodInfo {
	out := make([]PeriodInfo, 0, len(ps))
	for _, p := range ps {
		out = append(out, PeriodInfo{Period: p, Transition: tl.IsTransition(p)})
	}
	return out
}

// PeriodOf answers the PeriodReader contract: the household's period containing d.
func (d *Deps) PeriodOf(ctx context.Context, householdID ids.ID, day calendar.Date) (PeriodInfo, error) {
	tl, err := d.timeline(ctx, householdID)
	if err != nil {
		return PeriodInfo{}, err
	}
	return infos(tl, tl.PeriodOf(day))[0], nil
}

// PeriodsBetween answers the PeriodReader contract: the periods overlapping [from, to].
func (d *Deps) PeriodsBetween(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]PeriodInfo, error) {
	tl, err := d.timeline(ctx, householdID)
	if err != nil {
		return nil, err
	}
	return infos(tl, tl.Periods(from, to)...), nil
}

// ResolveInfo answers the PeriodReader contract: ResolvePeriod with errors on field.
func (d *Deps) ResolveInfo(ctx context.Context, householdID ids.ID, field, raw string) (PeriodInfo, error) {
	tl, err := d.timeline(ctx, householdID)
	if err != nil {
		return PeriodInfo{}, err
	}
	p, err := resolveOn(tl, field, raw)
	if err != nil {
		return PeriodInfo{}, err
	}
	return infos(tl, p)[0], nil
}

// maxListDays bounds the budget-periods list (about two years).
const maxListDays = 731

// ListPeriods returns the household's periods overlapping [from, to] (any member; S-10,
// S-12 navigation, labels by range).
type ListPeriods struct{ *Deps }

// Execute validates the dates (YYYY-MM-DD, from ≤ to, at most 731 days).
func (uc ListPeriods) Execute(ctx context.Context, a actor.Actor, rawFrom, rawTo string) ([]PeriodInfo, error) {
	var errs []apperr.FieldError
	parse := func(field, raw string) calendar.Date {
		if raw == "" {
			errs = append(errs, apperr.FieldError{Field: field, Code: "required"})
			return calendar.Date{}
		}
		v, err := calendar.ParseDate(raw)
		if err != nil || v.Year() < 2000 || v.Year() > 9999 {
			errs = append(errs, apperr.FieldError{Field: field, Code: "invalid_format"})
		}
		return v
	}
	from, to := parse("from", rawFrom), parse("to", rawTo)
	if len(errs) == 0 && (to.Before(from) || from.DaysUntil(to) > maxListDays) {
		errs = append(errs, apperr.FieldError{Field: "to", Code: "out_of_range"})
	}
	if len(errs) > 0 {
		return nil, apperr.Validation(errs...)
	}
	return uc.PeriodsBetween(ctx, a.HouseholdID, from, to)
}
