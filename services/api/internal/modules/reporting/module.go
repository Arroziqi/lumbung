// Package reporting is the reporting bounded context: read-only dashboard and reports
// composed from ledger and budgeting through their public contracts (SRS-RPT-007). It
// owns no schema. Only this root package is public; internal/ is private to the module.
package reporting

import (
	"context"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/budgeting"
	"lumbung/services/api/internal/modules/household"
	"lumbung/services/api/internal/modules/ledger"
	"lumbung/services/api/internal/modules/reporting/internal/adapters/http"
	"lumbung/services/api/internal/modules/reporting/internal/app"
	"lumbung/services/api/internal/modules/reporting/internal/domain"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/clock"
	"lumbung/services/api/internal/platform/events"
)

// Deps are the platform services and other modules' contracts this module needs.
type Deps struct {
	Clock        clock.Clock
	Tokens       *auth.Tokens
	Members      household.Resolver
	Spending     ledger.SpendingReader
	Income       ledger.IncomeReader
	Transactions ledger.TransactionReader
	Budgets      budgeting.BudgetReader
	Periods      budgeting.PeriodReader
}

// Module wires the module's use cases and adapters.
type Module struct {
	http     *http.Handlers
	overview OverviewReader
	recap    RecapReader
}

// New constructs the module.
func New(d Deps) *Module {
	core := &app.Deps{Spending: spending{d.Spending}, Income: d.Income, Transactions: transactions{d.Transactions}, Budgets: budgets{d.Budgets}, Periods: periods{d.Periods}, Clock: d.Clock}
	return &Module{http: &http.Handlers{
		Dashboard:   app.GetDashboard{Deps: core},
		Weekly:      app.GetWeeklyReport{Deps: core},
		Monthly:     app.GetMonthlyReport{Deps: core},
		RequireAuth: auth.Require(d.Tokens), RequireMember: auth.RequireMember(d.Members),
	}, overview: overview{app.GetDashboard{Deps: core}}, recap: recap{app.GetWeekRecap{Deps: core}}}
}

// Recap returns the RecapReader contract for capture's weekly recap (SRS-RCP-005).
func (m *Module) Recap() RecapReader { return m.recap }

// Overview returns the OverviewReader contract for capture's chat questions (BR-026).
func (m *Module) Overview() OverviewReader { return m.overview }

// Routes mounts the module's HTTP endpoints under /api/v1.
func (m *Module) Routes(r chi.Router) { m.http.Routes(r) }

// Subscribe registers nothing: reports are computed on read.
func (m *Module) Subscribe(*events.Bus) {}

func ref(c ledger.CategoryRef) app.CategoryRef {
	return app.CategoryRef{ID: c.ID, Name: c.Name, Icon: c.Icon, Color: c.Color, Archived: c.Archived}
}

// spending adapts ledger.SpendingReader to the app port.
type spending struct{ r ledger.SpendingReader }

func (s spending) ByDay(ctx context.Context, householdID ids.ID, from, to calendar.Date) (map[string]money.IDR, error) {
	days, err := s.r.ActualByDay(ctx, householdID, from, to)
	if err != nil {
		return nil, err
	}
	out := make(map[string]money.IDR, len(days))
	for _, d := range days {
		out[d.Date.String()] = d.Amount
	}
	return out, nil
}

func (s spending) PriceChanges(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]app.PriceChange, error) {
	rows, err := s.r.PriceChanges(ctx, householdID, from, to)
	if err != nil {
		return nil, err
	}
	out := make([]app.PriceChange, 0, len(rows))
	for _, r := range rows {
		out = append(out, app.PriceChange{Name: r.Name, Unit: r.Unit, Previous: r.Previous, PreviousDate: r.PreviousDate, Current: r.Current, Change: r.Change})
	}
	return out, nil
}

func (s spending) ByCategory(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]domain.Share[app.CategoryRef], error) {
	rows, err := s.r.ActualByCategory(ctx, householdID, from, to)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Share[app.CategoryRef], 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.Share[app.CategoryRef]{Category: ref(r.Category), Amount: r.Amount})
	}
	return out, nil
}

func (s spending) TopItems(ctx context.Context, householdID ids.ID, from, to calendar.Date, limit int) ([]app.ItemSpending, error) {
	rows, err := s.r.TopItems(ctx, householdID, from, to, limit)
	if err != nil {
		return nil, err
	}
	out := make([]app.ItemSpending, 0, len(rows))
	for _, r := range rows {
		out = append(out, app.ItemSpending{Name: r.Name, Amount: r.Amount, Times: r.Times})
	}
	return out, nil
}

// transactions adapts ledger.TransactionReader to the app port.
type transactions struct{ r ledger.TransactionReader }

func (t transactions) Recent(ctx context.Context, householdID ids.ID, upTo calendar.Date, limit int) ([]app.TransactionSummary, error) {
	rows, err := t.r.Recent(ctx, householdID, upTo, limit)
	if err != nil {
		return nil, err
	}
	out := make([]app.TransactionSummary, 0, len(rows))
	for _, x := range rows {
		out = append(out, app.TransactionSummary{ID: x.ID, Date: x.Date, Category: ref(x.Category), Total: x.Total, ItemCount: x.ItemCount, Title: x.Title, CreatedBy: x.CreatedBy})
	}
	return out, nil
}

// periods adapts budgeting.PeriodReader to the app port.
type periods struct{ r budgeting.PeriodReader }

func pinfo(v budgeting.PeriodInfo) app.PeriodInfo {
	return app.PeriodInfo{Period: v.Period, Transition: v.Transition}
}

func (p periods) PeriodOf(ctx context.Context, householdID ids.ID, d calendar.Date) (app.PeriodInfo, error) {
	v, err := p.r.PeriodOf(ctx, householdID, d)
	return pinfo(v), err
}

func (p periods) Periods(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]app.PeriodInfo, error) {
	vs, err := p.r.Periods(ctx, householdID, from, to)
	if err != nil {
		return nil, err
	}
	out := make([]app.PeriodInfo, 0, len(vs))
	for _, v := range vs {
		out = append(out, pinfo(v))
	}
	return out, nil
}

func (p periods) Resolve(ctx context.Context, householdID ids.ID, field, raw string) (app.PeriodInfo, error) {
	v, err := p.r.Resolve(ctx, householdID, field, raw)
	return pinfo(v), err
}

// budgets adapts budgeting.BudgetReader to the app port.
type budgets struct{ r budgeting.BudgetReader }

func (b budgets) Budget(ctx context.Context, a actor.Actor, p calendar.Period) (domain.Budget, bool, error) {
	v, found, err := b.r.Budget(ctx, a, p)
	if err != nil || !found {
		return domain.Budget{}, found, err
	}
	out := domain.Budget{Period: v.Period, Amount: v.Amount, Segments: make([]domain.Segment, 0, len(v.Segments))}
	for _, s := range v.Segments {
		out.Segments = append(out.Segments, domain.Segment{
			Segment: calendar.Segment{WeekStart: s.WeekStart, Start: s.Start, End: s.End, Days: s.Days},
			Period:  v.Period, Target: s.Target, Status: s.Status,
		})
	}
	return out, true, nil
}
