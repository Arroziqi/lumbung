// Package app holds the budgeting use cases. Each loads its monthly budget under a row
// lock, reconciles it (ADR-0007), applies the engine and persists the result with one
// revision per target change, in one transaction (budget engine §4).
package app

import (
	"context"
	"errors"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/budgeting/internal/domain"
)

var (
	// ErrNotFound is returned when the household has no budget for the period.
	ErrNotFound = errors.New("budgeting: not found")
	// ErrExists is returned by Insert when a concurrent request created the budget first.
	ErrExists = errors.New("budgeting: budget exists")
)

// Stored is a monthly budget as persisted: the engine state plus row identities.
type Stored struct {
	ID          ids.ID
	HouseholdID ids.ID
	Revision    int // current budget revision
	UpdatedAt   time.Time
	Budget      domain.Budget
	// Allocs runs parallel to Budget.Segments.
	Allocs []Alloc
}

// Alloc identifies a weekly_allocations row and its latest revision number.
type Alloc struct {
	ID       ids.ID
	Revision int
}

// Revision is one entry of the budget's history (AC-017-2).
type Revision struct {
	Number    int
	Amount    money.IDR
	Reason    *string
	ChangedBy ids.ID
	CreatedAt time.Time
}

// StoredPeriod is a budget's stored period and amount.
type StoredPeriod struct {
	Period calendar.Period
	Amount money.IDR
}

// BudgetRepo stores budgets keyed by their period's start date (ADR-0031); every call is
// scoped to one household (BR-001).
type BudgetRepo interface {
	// ForUpdate locks and loads the budget of the period starting on start with its
	// current allocations, or ErrNotFound. Budget.Period is the stored range.
	ForUpdate(ctx context.Context, householdID ids.ID, start calendar.Date) (Stored, error)
	// ID returns the budget's ID and stored period without locking, or ErrNotFound.
	ID(ctx context.Context, householdID ids.ID, start calendar.Date) (ids.ID, calendar.Period, error)
	// Periods lists the budgets whose period starts in [from, to), by start.
	Periods(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]StoredPeriod, error)
	// LastBefore returns the budget with the latest period start before d.
	LastBefore(ctx context.Context, householdID ids.ID, d calendar.Date) (StoredPeriod, bool, error)
	// Refit stores a future budget refitted to new period dates (OQ-30).
	Refit(ctx context.Context, s Stored, now time.Time) error
	// Insert stores a new budget and its allocation rows; ErrExists on a concurrent create.
	Insert(ctx context.Context, s Stored, createdBy ids.ID, now time.Time) error
	UpdateAmount(ctx context.Context, s Stored, now time.Time) error
	AddRevision(ctx context.Context, budgetID ids.ID, r Revision) error
	Revisions(ctx context.Context, budgetID ids.ID) ([]Revision, error)
	SaveAllocation(ctx context.Context, a Alloc, s domain.Segment, now time.Time) error
	AddAllocationRevision(ctx context.Context, a Alloc, target *money.IDR, reason domain.Reason, by *ids.ID, now time.Time) error
}

// PeriodRepo stores the household's start-day changes (BR-033).
type PeriodRepo interface {
	Changes(ctx context.Context, householdID ids.ID) ([]domain.PeriodChange, error)
	// Lock serializes start-day changes of one household until the transaction ends.
	Lock(ctx context.Context, householdID ids.ID) error
	DeletePending(ctx context.Context, householdID ids.ID, today calendar.Date) error
	Insert(ctx context.Context, householdID ids.ID, c domain.PeriodChange, by ids.ID, now time.Time) error
}

// Spending reads actual spending per day from ledger (SpendingReader, BR-004).
type Spending interface {
	ByDay(ctx context.Context, householdID ids.ID, from, to calendar.Date) (map[string]money.IDR, error)
}

// UserInfo is what members see of a revision's author.
type UserInfo struct {
	FullName  string
	AvatarURL *string
}

// Users looks up user details by ID (identity.UserDirectory).
type Users interface {
	Users(ctx context.Context, userIDs []ids.ID) (map[ids.ID]UserInfo, error)
}

// Households resolves a household's timezone through the actor of a ledger event
// (household.Resolver); ok is false when that user is no longer an active member.
type Households interface {
	Timezone(ctx context.Context, householdID, userID ids.ID) (loc *time.Location, ok bool, err error)
}

// UnitOfWork runs fn in one database transaction (joining an outer one if present).
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// Clock returns the current instant.
type Clock interface{ Now() time.Time }

// Deps are the ports shared by all use cases.
type Deps struct {
	UoW        UnitOfWork
	Budgets    BudgetRepo
	Periods    PeriodRepo
	Spending   Spending
	Users      Users
	Households Households
	Clock      Clock
}
