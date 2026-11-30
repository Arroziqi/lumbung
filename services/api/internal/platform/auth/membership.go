package auth

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/platform/httpserver"
)

// MembershipResolver resolves the caller's active membership in a household. The
// household module implements it (household.Resolver); ok is false for non-members.
type MembershipResolver interface {
	Resolve(ctx context.Context, userID, householdID ids.ID) (a actor.Actor, ok bool, err error)
}

type actorKey struct{}

// WithActor stores the resolved actor in ctx.
func WithActor(ctx context.Context, a actor.Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, a)
}

// ActorFrom returns the actor resolved by RequireMember, if any.
func ActorFrom(ctx context.Context) (actor.Actor, bool) {
	a, ok := ctx.Value(actorKey{}).(actor.Actor)
	return a, ok
}

// RequireMember resolves the actor for the {householdId} route parameter once per
// request. It must run after Require. Non-members, unknown households and malformed
// IDs all get 404 `not_found`, never 403 (SRS-HH-013), so a household's existence is
// not revealed.
func RequireMember(res MembershipResolver) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			uid, ok := UserID(r.Context())
			if !ok {
				httpserver.WriteError(w, r, apperr.Unauthenticated(""))
				return
			}
			hid, err := ids.Parse(chi.URLParam(r, "householdId"))
			if err != nil {
				httpserver.WriteError(w, r, apperr.NotFound())
				return
			}
			a, ok, err := res.Resolve(r.Context(), uid, hid)
			switch {
			case err != nil:
				httpserver.WriteError(w, r, apperr.Internal(err))
				return
			case !ok:
				httpserver.WriteError(w, r, apperr.NotFound())
				return
			}
			next.ServeHTTP(w, r.WithContext(WithActor(r.Context(), a)))
		})
	}
}
