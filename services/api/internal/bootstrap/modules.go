package bootstrap

import (
	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/modules/identity"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/events"
)

// module is what every bounded context exposes to the composition root.
type module interface {
	Routes(r chi.Router)
	Subscribe(b *events.Bus)
}

// MigrationSets lists schemas in dependency order: platform first, then modules
// (database schema doc §1: identity → household → ledger → budgeting).
func MigrationSets() []database.MigrationSet {
	return []database.MigrationSet{
		database.PlatformMigrations(),
		identity.Migrations(),
	}
}

// buildModules constructs modules and registers event subscriptions.
// Sync-in-transaction subscriptions (ADR-0006) must be listed explicitly here.
func (a *App) buildModules() {
	a.modules = []module{
		identity.New(identity.Deps{UoW: a.UoW, Bus: a.Bus, Clock: a.Clock}),
	}
	for _, m := range a.modules {
		m.Subscribe(a.Bus)
	}
}

// mountModules registers module routes under /api/v1.
func (a *App) mountModules(api chi.Router) {
	for _, m := range a.modules {
		m.Routes(api)
	}
}
