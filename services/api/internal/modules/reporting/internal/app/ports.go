// Package app holds the reporting use cases: read-only compositions of ledger and
// budgeting through their public contracts (SRS-RPT-007). Reporting owns no tables.
package app

import (
	"context"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/reporting/internal/domain"
)

// CategoryRef is a category as reports show it.
type CategoryRef struct {
	ID       ids.ID
	Name     string
	Icon     *string
	Color    *string
	Archived bool
}

// PriceChange is an item's price change over a range (BR-031 rule 5).
type PriceChange struct {
	Name, Unit   string
	Previous     money.IDR
	PreviousDate calendar.Date
	Current      money.IDR
	Change       money.IDR
}

// TransactionSummary is one row of the recent list (contract TransactionSummary).
type TransactionSummary struct {
	ID        ids.ID
	Date      calendar.Date
	Category  CategoryRef
	Total     money.IDR
	ItemCount int
	Title     string
	CreatedBy ids.ID
}

// Spending reads actual spending from ledger (SpendingReader, BR-004).
type Spending interface {
	// ByDay returns spending per day ("YYYY-MM-DD") in from..to; days without spending are absent.
	ByDay(ctx context.Context, householdID ids.ID, from, to calendar.Date) (map[string]money.IDR, error)
	// ByCategory returns spending per category in from..to, largest first.
	ByCategory(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]domain.Share[CategoryRef], error)
	// TopItems returns up to limit item names by spend in from..to.
	TopItems(ctx context.Context, householdID ids.ID, from, to calendar.Date, limit int) ([]ItemSpending, error)
	// PriceChanges lists BR-031 rule 5 changes in from..to, rises first (ledger order).
	PriceChanges(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]PriceChange, error)
}

// Income reads income (ledger IncomeReader, SRS-INC-006).
type Income interface {
	// Income returns the total income dated from..to.
	Income(ctx context.Context, householdID ids.ID, from, to calendar.Date) (money.IDR, error)
}

// ItemSpending is the spend on one item name (contract ItemSpending).
type ItemSpending struct {
	Name   string
	Amount money.IDR
	Times  int
}

// Transactions lists recent transactions from ledger (TransactionReader).
type Transactions interface {
	Recent(ctx context.Context, householdID ids.ID, upTo calendar.Date, limit int) ([]TransactionSummary, error)
}

// Budgets reads reconciled budgets from budgeting (BudgetReader); found is false when
// the period has none.
type Budgets interface {
	Budget(ctx context.Context, a actor.Actor, p calendar.Period) (b domain.Budget, found bool, err error)
}

// PeriodInfo is one of the household's budget periods; Transition marks a transition
// period (BR-032, BR-033).
type PeriodInfo struct {
	calendar.Period
	Transition bool
}

// Periods reads the household's budget periods from budgeting (PeriodReader, ADR-0031).
type Periods interface {
	PeriodOf(ctx context.Context, householdID ids.ID, d calendar.Date) (PeriodInfo, error)
	// Periods lists the periods overlapping [from, to], in order.
	Periods(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]PeriodInfo, error)
	// Resolve reads an API period value (start date or YYYY-MM); validation errors on field.
	Resolve(ctx context.Context, householdID ids.ID, field, raw string) (PeriodInfo, error)
}

// Clock returns the current instant.
type Clock interface{ Now() time.Time }

// Deps are the ports shared by the use cases.
type Deps struct {
	Spending     Spending
	Income       Income
	Transactions Transactions
	Budgets      Budgets
	Periods      Periods
	Clock        Clock
}
