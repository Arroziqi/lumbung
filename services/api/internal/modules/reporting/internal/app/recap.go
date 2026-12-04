package app

import (
	"context"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/modules/reporting/internal/domain"
)

// recapCategories is the number of categories in the weekly recap (BR-027), and
// recapRises the number of price rises (SRS-PRC-005).
const (
	recapCategories = 3
	recapRises      = 3
)

// WeekRecap is the weekly recap's figures (BR-027): the ended week as in the weekly
// report (SRS-RPT-002), its top categories, and the week after it.
type WeekRecap struct {
	Week       domain.Week
	Categories []domain.Share[CategoryRef]
	Next       domain.Week
	// Rises are the items whose price rose most in the week (SRS-PRC-005).
	Rises []PriceChange
}

// GetWeekRecap computes the recap of the week starting on Monday ws (any member).
type GetWeekRecap struct{ *Deps }

// Execute reads the two weeks once and the ended week's categories.
func (uc GetWeekRecap) Execute(ctx context.Context, a actor.Actor, ws calendar.Date) (WeekRecap, error) {
	ws = calendar.MondayOnOrBefore(ws)
	r, err := GetWeeklyReport(uc).Execute(ctx, a, ws.String(), ws.AddDays(7).String())
	if err != nil {
		return WeekRecap{}, err
	}
	cats, err := uc.Spending.ByCategory(ctx, a.HouseholdID, ws, ws.AddDays(6))
	if err != nil {
		return WeekRecap{}, err
	}
	changes, err := uc.Spending.PriceChanges(ctx, a.HouseholdID, ws, ws.AddDays(6))
	if err != nil {
		return WeekRecap{}, err
	}
	out := WeekRecap{Week: r.Weeks[0].Week, Next: r.Weeks[1].Week}
	for _, c := range changes { // rises come first
		if c.Change <= 0 || len(out.Rises) == recapRises {
			break
		}
		out.Rises = append(out.Rises, c)
	}
	for i, c := range cats {
		if i == recapCategories {
			break
		}
		out.Categories = append(out.Categories, c)
	}
	return out, nil
}
