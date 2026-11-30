// Package household is the household bounded context. Only this root package is
// public; everything under internal/ is private to the module (enforced by Go).
package household

import (
	"context"
	"embed"
	"io/fs"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household/internal/adapters/http"
	"lumbung/services/api/internal/modules/household/internal/adapters/postgres"
	"lumbung/services/api/internal/modules/household/internal/app"
	"lumbung/services/api/internal/modules/identity"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/clock"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/events"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Deps are the platform services this module needs. Add other modules' public
// contracts here as interfaces (never their internals).
type Deps struct {
	UoW    *database.UnitOfWork
	Bus    *events.Bus
	Clock  clock.Clock
	Tokens *auth.Tokens
	// Users is identity's public user lookup (names and emails of members).
	Users identity.UserDirectory
}

// Module wires the module's use cases and adapters.
type Module struct {
	http     *http.Handlers
	resolver Resolver
}

// New constructs the module.
func New(d Deps) *Module {
	core := &app.Deps{UoW: d.UoW, Households: postgres.New(d.UoW), Events: busPublisher{d.Bus}, Users: users{d.Users}, Clock: d.Clock}
	res := resolver{app.ResolveMembership{Deps: core}}
	h := &http.Handlers{
		Create: app.CreateHousehold{Deps: core}, ListMine: app.ListMyHouseholds{Deps: core}, Get: app.GetHousehold{Deps: core},
		Update: app.UpdateHousehold{Deps: core}, Members: app.ListMembers{Deps: core},
		ChangeRole: app.ChangeMemberRole{Deps: core}, Remove: app.RemoveMember{Deps: core},
		RequireAuth: auth.Require(d.Tokens), RequireMember: auth.RequireMember(res),
	}
	return &Module{http: h, resolver: res}
}

// Resolver returns the membership resolver for other modules' household-scoped routes.
func (m *Module) Resolver() Resolver { return m.resolver }

// Routes mounts the module's HTTP endpoints under /api/v1.
func (m *Module) Routes(r chi.Router) { m.http.Routes(r) }

// Subscribe registers handlers for other modules' events.
func (m *Module) Subscribe(*events.Bus) {}

// Migrations returns the module's schema migrations.
func Migrations() database.MigrationSet {
	sub, _ := fs.Sub(migrationsFS, "migrations")
	return database.MigrationSet{Schema: "household", FS: sub}
}

// busPublisher publishes household events on the in-process bus. Publish runs sync-in-tx
// subscribers immediately (inside the caller's transaction) and defers the others.
type busPublisher struct{ bus *events.Bus }

func (p busPublisher) HouseholdCreated(ctx context.Context, e app.Created) error {
	return p.bus.Publish(ctx, HouseholdCreated{HouseholdID: e.HouseholdID, CreatedBy: e.CreatedBy, Timezone: e.Timezone})
}

func (p busPublisher) MemberRemoved(ctx context.Context, householdID, userID ids.ID) error {
	return p.bus.Publish(ctx, MemberRemoved{HouseholdID: householdID, UserID: userID})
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
		out[id] = app.UserInfo{FullName: s.FullName, Email: s.Email, AvatarURL: s.AvatarURL}
	}
	return out, nil
}
