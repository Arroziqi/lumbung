// Package __module__ is the __module__ bounded context. Only this root package is
// public; everything under internal/ is private to the module (enforced by Go).
package __module__

import (
	"embed"
	"io/fs"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/platform/clock"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/events"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Deps are the platform services this module needs. Add other modules' public
// contracts here as interfaces (never their internals).
type Deps struct {
	UoW   *database.UnitOfWork
	Bus   *events.Bus
	Clock clock.Clock
}

// Module wires the module's use cases and adapters.
type Module struct{ deps Deps }

// New constructs the module.
func New(d Deps) *Module { return &Module{deps: d} }

// Routes mounts the module's HTTP endpoints under /api/v1.
func (m *Module) Routes(r chi.Router) {}

// Subscribe registers handlers for other modules' events.
func (m *Module) Subscribe(b *events.Bus) {}

// Migrations returns the module's schema migrations.
func Migrations() database.MigrationSet {
	sub, _ := fs.Sub(migrationsFS, "migrations")
	return database.MigrationSet{Schema: "__module__", FS: sub}
}
