package app

import (
	"context"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/modules/reporting/internal/domain"
)

// GetWeeklyReport builds the weekly report (any member; US-019, SRS-RPT-002, 004).
type GetWeeklyReport struct{ *Deps }

// parseDay reads a required query date.
func parseDay(field, raw string) (calendar.Date, *apperr.FieldError) {
	if raw == "" {
		return calendar.Date{}, &apperr.FieldError{Field: field, Code: "required"}
	}
	d, err := calendar.ParseDate(raw)
	if err != nil {
		return calendar.Date{}, &apperr.FieldError{Field: field, Code: "invalid_format"}
	}
	if d.Before(minDate) {
		return calendar.Date{}, &apperr.FieldError{Field: field, Code: "date_too_old"}
	}
	return d, nil
}

// WeekRange validates from/to and expands them to whole weeks (≤ 26).
func WeekRange(rawFrom, rawTo string) (from, to calendar.Date, err error) {
	var errs []apperr.FieldError
	from, fe := parseDay("from", rawFrom)
	if fe != nil {
		errs = append(errs, *fe)
	}
	to, te := parseDay("to", rawTo)
	if te != nil {
		errs = append(errs, *te)
	}
	if fe == nil && te == nil {
		first := calendar.MondayOnOrBefore(from)
		last := calendar.MondayOnOrBefore(to)
		if to.Before(from) || first.DaysUntil(last)/7+1 > domain.MaxWeeks {
			errs = append(errs, apperr.FieldError{Field: "to", Code: "out_of_range"})
		}
	}
	if len(errs) > 0 {
		return calendar.Date{}, calendar.Date{}, apperr.Validation(errs...)
	}
	return from, to, nil
}

// Execute reads daily spending once (from the week before the range) and the budgets of
// every budget period the weeks touch (SRS-PER-003), then builds the report in the domain.
func (uc GetWeeklyReport) Execute(ctx context.Context, a actor.Actor, rawFrom, rawTo string) (domain.WeeklyReport, error) {
	from, to, err := WeekRange(rawFrom, rawTo)
	if err != nil {
		return domain.WeeklyReport{}, err
	}
	first := calendar.MondayOnOrBefore(from)
	last := calendar.MondayOnOrBefore(to).AddDays(6)
	byDay, err := uc.Spending.ByDay(ctx, a.HouseholdID, first.AddDays(-7), last)
	if err != nil {
		return domain.WeeklyReport{}, err
	}
	ps, err := uc.Periods.Periods(ctx, a.HouseholdID, first, last)
	if err != nil {
		return domain.WeeklyReport{}, err
	}
	var budgets []domain.Budget
	for _, p := range ps {
		b, found, err := uc.Budgets.Budget(ctx, a, p.Period)
		if err != nil {
			return domain.WeeklyReport{}, err
		}
		if found {
			budgets = append(budgets, b)
		}
	}
	return domain.Weekly(from, to, budgets, today(a, uc.Clock.Now()), actuals(byDay)), nil
}
