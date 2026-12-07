// Package budgeting is the budgeting bounded context: the household's budget periods,
// period budgets and adaptive weekly targets. Only this root package is public; internal/ is private to the module.
package budgeting

import (
	"context"
	"embed"
	"io/fs"
	"time"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/budgeting/internal/adapters/http"
	"lumbung/services/api/internal/modules/budgeting/internal/adapters/postgres"
	"lumbung/services/api/internal/modules/budgeting/internal/adapters/subscribers"
	"lumbung/services/api/internal/modules/budgeting/internal/app"
	"lumbung/services/api/internal/modules/household"
	"lumbung/services/api/internal/modules/identity"
	"lumbung/services/api/internal/modules/ledger"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/clock"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/events"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Deps are the platform services and other modules' contracts this module needs.
type Deps struct {
	UoW      *database.UnitOfWork
	Bus      *events.Bus
	Clock    clock.Clock
	Tokens   *auth.Tokens
	Members  household.Resolver
	Spending ledger.SpendingReader
	Users    identity.UserDirectory
}

// Module wires the module's use cases and adapters.
type Module struct {
	http    *http.Handlers
	correct app.RebalanceOnCorrection
	reader  BudgetReader
	periods PeriodReader
}

// New constructs the module.
func New(d Deps) *Module {
	core := &app.Deps{
		UoW: d.UoW, Budgets: postgres.New(d.UoW), Periods: postgres.NewPeriods(d.UoW), Spending: spending{d.Spending}, Users: users{d.Users},
		Households: households{d.Members}, Clock: d.Clock,
	}
	return &Module{correct: app.RebalanceOnCorrection{Deps: core}, reader: reader{app.ReadBudget{Deps: core}}, periods: periods{core}, http: &http.Handlers{
		Put: app.PutBudget{Deps: core}, Get: app.GetBudget{Deps: core}, List: app.ListBudgets{Deps: core}, Revisions: app.ListRevisions{Deps: core},
		Settings: app.GetPeriodSettings{Deps: core}, Change: app.ChangeStartDay{Deps: core}, Cancel: app.CancelPeriodChange{Deps: core}, Periods: app.ListPeriods{Deps: core},
		RequireAuth: auth.Require(d.Tokens), RequireMember: auth.RequireMember(d.Members),
	}}
}

// Budgets returns the BudgetReader contract for reporting.
func (m *Module) Budgets() BudgetReader { return m.reader }

// Periods returns the PeriodReader contract for reporting and capture (ADR-0031).
func (m *Module) Periods() PeriodReader { return m.periods }

// Routes mounts the module's HTTP endpoints under /api/v1.
func (m *Module) Routes(r chi.Router) { m.http.Routes(r) }

// Subscribe registers handlers for other modules' events: ledger transaction changes
// rebalance planned targets after commit (budget engine §4.5).
func (m *Module) Subscribe(b *events.Bus) { subscribers.Register(b, m.correct) }

// Migrations returns the module's schema migrations.
func Migrations() database.MigrationSet {
	sub, _ := fs.Sub(migrationsFS, "migrations")
	return database.MigrationSet{Schema: "budgeting", FS: sub}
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

// users adapts identity.UserDirectory to the app port.
type users struct{ dir identity.UserDirectory }

func (u users) Users(ctx context.Context, userIDs []ids.ID) (map[ids.ID]app.UserInfo, error) {
	found, err := u.dir.GetUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[ids.ID]app.UserInfo, len(found))
	for id, s := range found {
		out[id] = app.UserInfo{FullName: s.FullName, AvatarURL: s.AvatarURL}
	}
	return out, nil
}

// households adapts household.Resolver to the app port: the event's actor just wrote to
// the household as an active member, so resolving them yields its timezone without a new
// household contract.
type households struct{ r household.Resolver }

func (h households) Timezone(ctx context.Context, householdID, userID ids.ID) (*time.Location, bool, error) {
	a, ok, err := h.r.Resolve(ctx, userID, householdID)
	if err != nil || !ok {
		return nil, ok, err
	}
	return a.Timezone, true, nil
}
