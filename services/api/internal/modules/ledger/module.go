// Package ledger is the ledger bounded context: categories, transactions and items.
// Only this root package is public; everything under internal/ is private to the module.
package ledger

import (
	"context"
	"embed"
	"fmt"
	"io/fs"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/modules/household"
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
}

// Module wires the module's use cases and adapters.
type Module struct {
	http *http.Handlers
	seed app.SeedDefaults
}

// New constructs the module.
func New(d Deps) *Module {
	core := &app.Deps{UoW: d.UoW, Categories: postgres.New(d.UoW), Clock: d.Clock}
	h := &http.Handlers{
		ListCategories: app.ListCategories{Deps: core}, CreateCategory: app.CreateCategory{Deps: core},
		UpdateCategory: app.UpdateCategory{Deps: core}, ArchiveCategory: app.ArchiveCategory{Deps: core},
		RequireAuth: auth.Require(d.Tokens), RequireMember: auth.RequireMember(d.Members),
	}
	return &Module{http: h, seed: app.SeedDefaults{Deps: core}}
}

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
