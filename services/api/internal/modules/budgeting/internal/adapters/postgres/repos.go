// Package postgres implements the budgeting repository with sqlc queries (schema
// budgeting, database schema §6). Revision tables are only ever inserted into.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/budgeting/internal/adapters/postgres/sqlc"
	"lumbung/services/api/internal/modules/budgeting/internal/app"
	"lumbung/services/api/internal/modules/budgeting/internal/domain"
	"lumbung/services/api/internal/platform/database"
)

// Querier returns the DBTX of the current transaction or the pool.
type Querier interface {
	Q(ctx context.Context) database.DBTX
}

// Budgets implements app.BudgetRepo.
type Budgets struct{ db Querier }

// New returns the budget repository.
func New(db Querier) *Budgets { return &Budgets{db: db} }

func (r *Budgets) q(ctx context.Context) *sqlc.Queries { return sqlc.New(r.db.Q(ctx)) }

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
func date(d calendar.Date) pgtype.Date  { return pgtype.Date{Time: d.Time(), Valid: true} }
func dateOf(d pgtype.Date) calendar.Date {
	return calendar.NewDate(d.Time.Year(), d.Time.Month(), d.Time.Day())
}

func target(t *money.IDR) pgtype.Int8 {
	if t == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: int64(*t), Valid: true}
}

func uuidOf(id *ids.ID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func ym(p calendar.Period) (int16, int16) { return int16(p.Year), int16(p.Month) } //nolint:gosec // 2000–9999, 1–12

// ForUpdate locks the budget row and loads its allocations (budget engine §4).
func (r *Budgets) ForUpdate(ctx context.Context, householdID ids.ID, p calendar.Period) (app.Stored, error) {
	y, m := ym(p)
	row, err := r.q(ctx).GetBudgetForUpdate(ctx, sqlc.GetBudgetForUpdateParams{HouseholdID: householdID, PeriodYear: y, PeriodMonth: m})
	if errors.Is(err, pgx.ErrNoRows) {
		return app.Stored{}, app.ErrNotFound
	}
	if err != nil {
		return app.Stored{}, err
	}
	s := app.Stored{
		ID: row.ID, HouseholdID: householdID, Revision: int(row.CurrentRevision), UpdatedAt: row.UpdatedAt.Time.UTC(),
		Budget: domain.Budget{Period: p, Amount: money.IDR(row.Amount)},
	}
	allocs, err := r.q(ctx).ListAllocations(ctx, row.ID)
	if err != nil {
		return app.Stored{}, err
	}
	for _, x := range allocs {
		seg := domain.Segment{Status: domain.Status(x.Status)}
		seg.WeekStart, seg.Start, seg.End, seg.Days = dateOf(x.WeekStart), dateOf(x.SegmentStart), dateOf(x.SegmentEnd), int(x.DayCount)
		if x.TargetAmount.Valid {
			v := money.IDR(x.TargetAmount.Int64)
			seg.Target = &v
		}
		s.Budget.Segments = append(s.Budget.Segments, seg)
		s.Allocs = append(s.Allocs, app.Alloc{ID: x.ID, Revision: int(x.RevisionNumber)})
	}
	return s, nil
}

// ID returns the budget's ID without a lock.
func (r *Budgets) ID(ctx context.Context, householdID ids.ID, p calendar.Period) (ids.ID, error) {
	y, m := ym(p)
	row, err := r.q(ctx).GetBudget(ctx, sqlc.GetBudgetParams{HouseholdID: householdID, PeriodYear: y, PeriodMonth: m})
	if errors.Is(err, pgx.ErrNoRows) {
		return ids.ID{}, app.ErrNotFound
	}
	return row.ID, err
}

// PeriodsOfYear lists the periods of a year that have a budget.
func (r *Budgets) PeriodsOfYear(ctx context.Context, householdID ids.ID, year int) ([]calendar.Period, error) {
	months, err := r.q(ctx).ListBudgetPeriods(ctx, sqlc.ListBudgetPeriodsParams{HouseholdID: householdID, PeriodYear: int16(year)}) //nolint:gosec // validated 2000–9999
	if err != nil {
		return nil, err
	}
	out := make([]calendar.Period, 0, len(months))
	for _, m := range months {
		out = append(out, calendar.Period{Year: year, Month: time.Month(m)})
	}
	return out, nil
}

// Insert stores a new budget and its allocations; a concurrent create is app.ErrExists.
func (r *Budgets) Insert(ctx context.Context, s app.Stored, createdBy ids.ID, now time.Time) error {
	q := r.q(ctx)
	y, m := ym(s.Budget.Period)
	err := q.InsertBudget(ctx, sqlc.InsertBudgetParams{ID: s.ID, HouseholdID: s.HouseholdID, PeriodYear: y, PeriodMonth: m, Amount: int64(s.Budget.Amount), CreatedBy: createdBy, CreatedAt: ts(now)})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "uq_monthly_budgets_period" {
		return app.ErrExists
	}
	if err != nil {
		return err
	}
	for i, seg := range s.Budget.Segments {
		if err := q.InsertAllocation(ctx, sqlc.InsertAllocationParams{
			ID: s.Allocs[i].ID, MonthlyBudgetID: s.ID, HouseholdID: s.HouseholdID, WeekStart: date(seg.WeekStart),
			SegmentStart: date(seg.Start), SegmentEnd: date(seg.End), DayCount: int16(seg.Days), //nolint:gosec // 1–7
			TargetAmount: target(seg.Target), Status: string(seg.Status), RevisionNumber: int32(s.Allocs[i].Revision), CreatedAt: ts(now), //nolint:gosec // small
		}); err != nil {
			return err
		}
	}
	return nil
}

// UpdateAmount saves the amount and current revision.
func (r *Budgets) UpdateAmount(ctx context.Context, s app.Stored, now time.Time) error {
	return r.q(ctx).UpdateBudgetAmount(ctx, sqlc.UpdateBudgetAmountParams{ID: s.ID, HouseholdID: s.HouseholdID, Amount: int64(s.Budget.Amount), CurrentRevision: int32(s.Revision), UpdatedAt: ts(now)}) //nolint:gosec // small
}

// AddRevision appends a budget revision (SRS-BUD-003).
func (r *Budgets) AddRevision(ctx context.Context, budgetID ids.ID, rv app.Revision) error {
	reason := pgtype.Text{}
	if rv.Reason != nil {
		reason = pgtype.Text{String: *rv.Reason, Valid: true}
	}
	return r.q(ctx).InsertBudgetRevision(ctx, sqlc.InsertBudgetRevisionParams{
		ID: ids.New(), MonthlyBudgetID: budgetID, RevisionNumber: int32(rv.Number), Amount: int64(rv.Amount), //nolint:gosec // small
		Reason: reason, ChangedBy: rv.ChangedBy, CreatedAt: ts(rv.CreatedAt),
	})
}

// Revisions lists budget revisions, newest first.
func (r *Budgets) Revisions(ctx context.Context, budgetID ids.ID) ([]app.Revision, error) {
	rows, err := r.q(ctx).ListBudgetRevisions(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	out := make([]app.Revision, 0, len(rows))
	for _, x := range rows {
		rv := app.Revision{Number: int(x.RevisionNumber), Amount: money.IDR(x.Amount), ChangedBy: x.ChangedBy, CreatedAt: x.CreatedAt.Time.UTC()}
		if x.Reason.Valid {
			v := x.Reason.String
			rv.Reason = &v
		}
		out = append(out, rv)
	}
	return out, nil
}

// SaveAllocation stores a segment's current target, status and revision number.
func (r *Budgets) SaveAllocation(ctx context.Context, a app.Alloc, s domain.Segment, now time.Time) error {
	return r.q(ctx).UpdateAllocation(ctx, sqlc.UpdateAllocationParams{ID: a.ID, TargetAmount: target(s.Target), Status: string(s.Status), RevisionNumber: int32(a.Revision), UpdatedAt: ts(now)}) //nolint:gosec // small
}

// AddAllocationRevision appends one allocation revision (SRS-BUD-008).
func (r *Budgets) AddAllocationRevision(ctx context.Context, a app.Alloc, t *money.IDR, reason domain.Reason, by *ids.ID, now time.Time) error {
	return r.q(ctx).InsertAllocationRevision(ctx, sqlc.InsertAllocationRevisionParams{
		ID: ids.New(), AllocationID: a.ID, RevisionNumber: int32(a.Revision), TargetAmount: target(t), //nolint:gosec // small
		Reason: string(reason), TriggeredBy: uuidOf(by), CreatedAt: ts(now),
	})
}
