package app

import (
	"context"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
)

// Snapshot is the household history the entry parser reads (SRS-PRS-009).
type Snapshot struct {
	Items        []domain.ItemHistory
	Categories   []domain.Category
	LastCategory *ids.ID
}

// HistorySnapshot builds the snapshot for one member: items of the window, all categories
// (archived ones are marked), and the member's last used category.
type HistorySnapshot struct{ *Deps }

// Execute reads the snapshot; it changes nothing.
func (uc HistorySnapshot) Execute(ctx context.Context, householdID, userID ids.ID, since calendar.Date) (Snapshot, error) {
	rows, err := uc.Transactions.History(ctx, householdID, since)
	if err != nil {
		return Snapshot{}, err
	}
	cats, err := uc.Categories.List(ctx, householdID, true, domain.KindExpense)
	if err != nil {
		return Snapshot{}, err
	}
	last, err := uc.Transactions.LastCategory(ctx, householdID, userID)
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{Items: domain.BuildHistory(rows), Categories: cats, LastCategory: last}, nil
}

// IncomeSnapshot is what the chat needs to record income (BR-036 rule 1).
type IncomeSnapshot struct {
	Categories   []domain.Category // income categories, archived ones marked
	LastCategory *ids.ID           // the member's last used income category
}

// IncomeHistory reads the household's income categories and the member's last used one.
type IncomeHistory struct{ *Deps }

// Execute reads the snapshot; it changes nothing.
func (uc IncomeHistory) Execute(ctx context.Context, householdID, userID ids.ID) (IncomeSnapshot, error) {
	cats, err := uc.Categories.List(ctx, householdID, true, domain.KindIncome)
	if err != nil {
		return IncomeSnapshot{}, err
	}
	last, err := uc.Transactions.LastIncomeCategory(ctx, householdID, userID)
	if err != nil {
		return IncomeSnapshot{}, err
	}
	return IncomeSnapshot{Categories: cats, LastCategory: last}, nil
}
