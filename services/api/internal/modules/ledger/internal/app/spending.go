package app

import (
	"context"
	"errors"
	"sort"
	"strings"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
)

// Spending serves the ledger SpendingReader contract: actual spending is always read
// from ledger, never stored elsewhere (BR-004, budget engine §1). Deleted transactions
// never count (SRS-TRX-009).
type Spending struct{ *Deps }

// ByDay returns the spending per day in from..to; days without spending are absent.
func (uc Spending) ByDay(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]DaySpending, error) {
	if from.After(to) {
		return nil, nil
	}
	return uc.Transactions.SpendingByDay(ctx, householdID, from, to)
}

// Actual returns the total spending in from..to (0 when from is after to).
func (uc Spending) Actual(ctx context.Context, householdID ids.ID, from, to calendar.Date) (money.IDR, error) {
	days, err := uc.ByDay(ctx, householdID, from, to)
	if err != nil {
		return 0, err
	}
	var sum money.IDR
	for _, d := range days {
		sum += d.Amount
	}
	return sum, nil
}

// Income returns the total income dated from..to (SRS-INC-006); 0 when from is after to.
func (uc Spending) Income(ctx context.Context, householdID ids.ID, from, to calendar.Date) (money.IDR, error) {
	if from.After(to) {
		return 0, nil
	}
	return uc.Transactions.IncomeTotal(ctx, householdID, from, to)
}

// ByCategory returns the spending per category in from..to, largest first; categories
// without spending are absent (SRS-RPT-005).
func (uc Spending) ByCategory(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]CategorySpending, error) {
	if from.After(to) {
		return nil, nil
	}
	return uc.Transactions.SpendingByCategory(ctx, householdID, from, to)
}

// maxRecent bounds TransactionReader.Recent (the overview shows 5, AC-018-1).
const maxRecent = 20

// RecentTransactions serves the ledger TransactionReader contract (reporting).
type RecentTransactions struct{ *Deps }

// Execute returns up to limit (1..20) transactions dated on or before upTo, newest first.
func (uc RecentTransactions) Execute(ctx context.Context, householdID ids.ID, upTo calendar.Date, limit int) ([]Summary, error) {
	limit = min(max(limit, 1), maxRecent)
	return uc.Transactions.Recent(ctx, householdID, upTo, limit)
}

// Title is the description, or the first item's name when there is none (contract
// TransactionSummary.title).
func (s Summary) Title() string {
	if s.Description != nil && strings.TrimSpace(*s.Description) != "" {
		return *s.Description
	}
	return s.FirstItem
}

// TopItems returns up to limit (1..20) item names by spend in from..to (SRS-RPT-003);
// nothing when from is after to.
func (uc Spending) TopItems(ctx context.Context, householdID ids.ID, from, to calendar.Date, limit int) ([]ItemSpending, error) {
	if from.After(to) {
		return nil, nil
	}
	return uc.Transactions.TopItems(ctx, householdID, from, to, min(max(limit, 1), maxRecent))
}

// PriceChanges lists the price changes of items bought in from..to (BR-031 rule 5,
// SRS-TRX-019): rises first, then by absolute change, then by name. Nothing when from is
// after to.
func (uc Spending) PriceChanges(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]RangePriceChange, error) {
	if from.After(to) {
		return nil, nil
	}
	rows, err := uc.Transactions.PriceChanges(ctx, householdID, from, to)
	if err != nil {
		return nil, err
	}
	SortPriceChanges(rows)
	return rows, nil
}

// SortPriceChanges orders rises first, then by absolute change, then by name and unit.
func SortPriceChanges(rows []RangePriceChange) {
	abs := func(v money.IDR) money.IDR {
		if v < 0 {
			return -v
		}
		return v
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i].Change(), rows[j].Change()
		if (a > 0) != (b > 0) {
			return a > 0
		}
		if abs(a) != abs(b) {
			return abs(a) > abs(b)
		}
		if rows[i].Name != rows[j].Name {
			return rows[i].Name < rows[j].Name
		}
		return rows[i].Unit < rows[j].Unit
	})
}

// FindDuplicate looks for a live transaction on day with the same total and the same item
// names ignoring case (BR-021 possible_duplicate); found is false when there is none.
func (uc Spending) FindDuplicate(ctx context.Context, householdID ids.ID, day calendar.Date, total money.IDR, names []string) (Summary, bool, error) {
	set := map[string]bool{}
	for _, n := range names {
		if k := strings.Join(strings.Fields(strings.ToLower(n)), " "); k != "" {
			set[k] = true
		}
	}
	if len(set) == 0 {
		return Summary{}, false, nil
	}
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	s, err := uc.Transactions.FindDuplicate(ctx, householdID, day, total, keys)
	if errors.Is(err, ErrNotFound) {
		return Summary{}, false, nil
	}
	return s, err == nil, err
}
