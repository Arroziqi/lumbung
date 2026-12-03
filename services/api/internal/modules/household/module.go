// Package household is the household bounded context. Only this root package is
// public; everything under internal/ is private to the module (enforced by Go).
package household

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"io/fs"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/household/internal/adapters/http"
	"lumbung/services/api/internal/modules/household/internal/adapters/postgres"
	"lumbung/services/api/internal/modules/household/internal/app"
	"lumbung/services/api/internal/modules/identity"
	"lumbung/services/api/internal/platform/auth"
	"lumbung/services/api/internal/platform/clock"
	"lumbung/services/api/internal/platform/database"
	"lumbung/services/api/internal/platform/events"
	"lumbung/services/api/internal/platform/ratelimit"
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
	Users   identity.UserDirectory
	Limiter *ratelimit.Limiter
	// WebBaseURL builds invitation links ({WEB_BASE_URL}/invite#t=<token>).
	WebBaseURL       string
	TrustedProxyHops int
}

// Module wires the module's use cases and adapters.
type Module struct {
	http     *http.Handlers
	resolver Resolver
	delivery InvitationDelivery
	peers    Peers
	primary  Primary
}

// New constructs the module.
func New(d Deps) *Module {
	repo := postgres.New(d.UoW)
	core := &app.Deps{
		UoW: d.UoW, Households: repo, Invitations: repo.Invitations(), Events: busPublisher{d.Bus}, Users: users{d.Users},
		Clock: d.Clock, Limiter: d.Limiter, NewToken: newToken, WebBaseURL: d.WebBaseURL,
	}
	res := resolver{app.ResolveMembership{Deps: core}}
	h := &http.Handlers{
		Create: app.CreateHousehold{Deps: core}, ListMine: app.ListMyHouseholds{Deps: core}, Get: app.GetHousehold{Deps: core},
		Update: app.UpdateHousehold{Deps: core}, Members: app.ListMembers{Deps: core},
		ChangeRole: app.ChangeMemberRole{Deps: core}, Remove: app.RemoveMember{Deps: core},
		CreateInvitation: app.CreateInvitation{Deps: core}, ListInvitations: app.ListInvitations{Deps: core},
		RevokeInvitation: app.RevokeInvitation{Deps: core}, Preview: app.PreviewInvitation{Deps: core}, Accept: app.AcceptInvitation{Deps: core},
		ResendInvitation: app.ResendInvitation{Deps: core},
		TrustedProxyHops: d.TrustedProxyHops,
		RequireAuth:      auth.Require(d.Tokens), RequireMember: auth.RequireMember(res),
	}
	return &Module{http: h, resolver: res, delivery: delivery{app.RecordInvitationSent{Deps: core}}, peers: peers{app.SharesHousehold{Deps: core}}, primary: primary{app.ListMyHouseholds{Deps: core}}}
}

// Resolver returns the membership resolver for other modules' household-scoped routes.
func (m *Module) Resolver() Resolver { return m.resolver }

// Primary returns the contract capture uses to pick a chat user's household (D2-10).
func (m *Module) Primary() Primary { return m.primary }

// Peers returns the contract identity uses for profile photo access (ADR-0023).
func (m *Module) Peers() Peers { return m.peers }

// Delivery returns the contract notification uses to record sent invitation emails.
func (m *Module) Delivery() InvitationDelivery { return m.delivery }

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

func (p busPublisher) InvitationIssued(ctx context.Context, e app.Issued) error {
	return p.bus.Publish(ctx, InvitationCreated{
		InvitationID: e.InvitationID, HouseholdID: e.HouseholdID, Email: e.Email, InviterName: e.InviterName,
		HouseholdName: e.HouseholdName, URL: e.URL, ExpiresAt: e.ExpiresAt,
	})
}

func (p busPublisher) MemberJoined(ctx context.Context, householdID, userID ids.ID, role actor.Role) error {
	return p.bus.Publish(ctx, MemberJoined{HouseholdID: householdID, UserID: userID, Role: string(role)})
}

// newToken returns 32 random bytes as base64url (SRS-HH-007).
func newToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err) // the system random source failed
	}
	return base64.RawURLEncoding.EncodeToString(b)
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
