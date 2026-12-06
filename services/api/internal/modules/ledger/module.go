// Package ledger is the ledger bounded context: categories, transactions and items.
// Only this root package is public; everything under internal/ is private to the module.
package ledger

import (
	"context"
	"embed"
	"fmt"
	"io/fs"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household"
	"lumbung/services/api/internal/modules/identity"
	"lumbung/services/api/internal/modules/ledger/internal/adapters/http"
	"lumbung/services/api/internal/modules/ledger/internal/adapters/postgres"
	"lumbung/services/api/internal/modules/ledger/internal/app"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/clock"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/events"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Deps are the platform services and contracts this module needs.
type Deps struct {
	UoW    *database.UnitOfWork
	Bus    *events.Bus
	Clock  clock.Clock
	Tokens *auth.Tokens
	// Members resolves household membership for /households/{householdId}/… routes.
	Members household.Resolver
	// Users names transaction authors (identity's public user lookup).
	Users identity.UserDirectory
}

// Module wires the module's use cases and adapters.
type Module struct {
	http     *http.Handlers
	seed     app.SeedDefaults
	spending SpendingReader
	income   IncomeReader
	recent   TransactionReader
	history  HistoryReader
	writer   TransactionWriter
}

// New constructs the module.
func New(d Deps) *Module {
	repo := postgres.New(d.UoW)
	core := &app.Deps{
		UoW: d.UoW, Categories: repo, Transactions: repo.Transactions(), Users: users{d.Users},
		Events: busPublisher{d.Bus}, Clock: d.Clock,
	}
	h := &http.Handlers{
		ListCategories: app.ListCategories{Deps: core}, CreateCategory: app.CreateCategory{Deps: core},
		UpdateCategory: app.UpdateCategory{Deps: core}, ArchiveCategory: app.ArchiveCategory{Deps: core},
		Record: app.RecordTransaction{Deps: core}, RecordIncome: app.RecordIncome{Deps: core},
		List: app.ListTransactions{Deps: core}, Get: app.GetTransaction{Deps: core},
		Update: app.UpdateTransaction{Deps: core}, Delete: app.DeleteTransaction{Deps: core},
		Suggest:     app.ListSuggestions{Deps: core},
		RequireAuth: auth.Require(d.Tokens), RequireMember: auth.RequireMember(d.Members),
	}
	return &Module{
		http: h, seed: app.SeedDefaults{Deps: core}, spending: spending{app.Spending{Deps: core}}, income: spending{app.Spending{Deps: core}},
		recent: transactions{app.RecentTransactions{Deps: core}}, history: history{uc: app.HistorySnapshot{Deps: core}, income: app.IncomeHistory{Deps: core}, spending: app.Spending{Deps: core}},
		writer: writer{income: app.RecordIncome{Deps: core}, many: app.RecordMany{Deps: core}, one: app.RecordTransaction{Deps: core}, delete: app.DeleteTransaction{Deps: core}, get: app.GetTransaction{Deps: core}, update: app.UpdateTransaction{Deps: core}},
	}
}

// History returns the HistoryReader contract for capture (SRS-PRS-009).
func (m *Module) History() HistoryReader { return m.history }

// Writer returns the TransactionWriter contract for capture (SRS-TRX-016, 017).
func (m *Module) Writer() TransactionWriter { return m.writer }

// Income returns the IncomeReader contract for reporting (SRS-INC-006).
func (m *Module) Income() IncomeReader { return m.income }

// Spending returns the SpendingReader contract for budgeting and reporting.
func (m *Module) Spending() SpendingReader { return m.spending }

// Transactions returns the TransactionReader contract for reporting.
func (m *Module) Transactions() TransactionReader { return m.recent }

// Routes mounts the module's HTTP endpoints under /api/v1.
func (m *Module) Routes(r chi.Router) { m.http.Routes(r) }

// Subscribe registers after-commit handlers. The sync-in-tx seeding handler is
// registered by bootstrap (ADR-0006: sync subscriptions are listed explicitly there).
func (m *Module) Subscribe(*events.Bus) {}

// SeedDefaultCategories handles household.HouseholdCreated inside the household's
// transaction (SRS-HH-003): a failure rolls the new household back.
func (m *Module) SeedDefaultCategories() events.Handler {
	return func(ctx context.Context, e events.Event) error {
		ev, ok := e.(household.HouseholdCreated)
		if !ok {
			return fmt.Errorf("unexpected event %T", e)
		}
		return m.seed.Execute(ctx, ev.HouseholdID)
	}
}

// Migrations returns the module's schema migrations.
func Migrations() database.MigrationSet {
	sub, _ := fs.Sub(migrationsFS, "migrations")
	return database.MigrationSet{Schema: "ledger", FS: sub}
}

// busPublisher publishes ledger events on the in-process bus (after commit).
type busPublisher struct{ bus *events.Bus }

func (p busPublisher) TransactionRecorded(ctx context.Context, e app.Recorded) error {
	return p.bus.Publish(ctx, TransactionRecorded{
		HouseholdID: e.HouseholdID, TransactionID: e.TransactionID, CategoryID: e.CategoryID, Date: e.Date, TotalAmount: e.Total, Actor: e.Actor,
	})
}

func (p busPublisher) TransactionChanged(ctx context.Context, e app.Changed) error {
	return p.bus.Publish(ctx, TransactionChanged{
		HouseholdID: e.HouseholdID, TransactionID: e.TransactionID, OldDate: e.OldDate, NewDate: e.NewDate,
		OldTotal: e.OldTotal, NewTotal: e.NewTotal, Actor: e.Actor,
	})
}

func (p busPublisher) TransactionDeleted(ctx context.Context, e app.Recorded) error {
	return p.bus.Publish(ctx, TransactionDeleted{HouseholdID: e.HouseholdID, TransactionID: e.TransactionID, Date: e.Date, TotalAmount: e.Total, Actor: e.Actor})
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
