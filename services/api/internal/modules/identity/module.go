// Package identity is the identity bounded context. Only this root package is
// public; everything under internal/ is private to the module (enforced by Go).
package identity

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"io/fs"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/modules/identity/internal/adapters/http"
	"lumbung/services/api/internal/modules/identity/internal/adapters/password"
	"lumbung/services/api/internal/modules/identity/internal/adapters/postgres"
	"lumbung/services/api/internal/modules/identity/internal/adapters/webp"
	"lumbung/services/api/internal/modules/identity/internal/app"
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
	UoW     *database.UnitOfWork
	Bus     *events.Bus
	Clock   clock.Clock
	Tokens  *auth.Tokens
	Limiter *ratelimit.Limiter
	// CookieSecure sets Secure on the refresh cookie (false only in local development).
	CookieSecure     bool
	TrustedProxyHops int
	// Peers tells whether two users share a household (household.Peers; SRS-PRF-004).
	Peers HouseholdPeers
}

// Module wires the module's use cases and adapters.
type Module struct {
	deps Deps
	http *http.Handlers
	dir  UserDirectory
}

// New constructs the module.
func New(d Deps) *Module {
	repos := postgres.New(d.UoW)
	core := &app.Deps{
		UoW: d.UoW, Users: repos.Users(), Sessions: repos.Sessions(), Resets: repos.Resets(),
		Hasher: password.Argon2id{P: password.Default}, Tokens: d.Tokens, Limiter: d.Limiter,
		Notifier: busNotifier{d.Bus}, Clock: d.Clock, NewToken: newToken,
		Avatars: repos.Avatars(), Images: webp.Normalizer{}, Peers: d.Peers,
	}
	h := &http.Handlers{
		Register: app.Register{Deps: core}, Login: app.Login{Deps: core}, Refresh: app.Refresh{Deps: core},
		Logout: app.Logout{Deps: core}, RequestReset: app.RequestPasswordReset{Deps: core},
		ResetPassword: app.ResetPassword{Deps: core}, GetMe: app.GetMe{Deps: core},
		UpdateProfile: app.UpdateProfile{Deps: core},
		Avatar:        http.AvatarHandlers{Put: app.PutAvatar{Deps: core}, Delete: app.DeleteAvatar{Deps: core}, Get: app.GetAvatar{Deps: core}},
		RequireAuth:   auth.Require(d.Tokens), CookieSecure: d.CookieSecure, TrustedProxyHops: d.TrustedProxyHops,
	}
	return &Module{deps: d, http: h, dir: directory{app.LookupUsers{Deps: core}}}
}

// Directory returns the user lookup for other modules (contract.go).
func (m *Module) Directory() UserDirectory { return m.dir }

// Routes mounts the module's HTTP endpoints under /api/v1.
func (m *Module) Routes(r chi.Router) { m.http.Routes(r) }

// Subscribe registers handlers for other modules' events.
func (m *Module) Subscribe(*events.Bus) {}

// Migrations returns the module's schema migrations.
func Migrations() database.MigrationSet {
	sub, _ := fs.Sub(migrationsFS, "migrations")
	return database.MigrationSet{Schema: "identity", FS: sub}
}

// newToken returns 32 random bytes as base64url (SRS-AUTH-010).
func newToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err) // the system random source failed
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// busNotifier publishes identity events on the in-process bus (after commit).
type busNotifier struct{ bus *events.Bus }

func (n busNotifier) PasswordResetRequested(ctx context.Context, e app.ResetRequested) error {
	return n.bus.Publish(ctx, PasswordResetRequested{UserID: e.UserID, Email: e.Email, FullName: e.FullName, Token: e.Token, ExpiresAt: e.ExpiresAt})
}
