package auth

import (
	"context"
	"net/http"
	"strings"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/platform/httpserver"
)

type ctxKey struct{}

// WithClaims stores verified claims in ctx.
func WithClaims(ctx context.Context, c Claims) context.Context {
	return context.WithValue(ctx, ctxKey{}, c)
}

// FromContext returns the verified claims of the request, if any.
func FromContext(ctx context.Context) (Claims, bool) {
	c, ok := ctx.Value(ctxKey{}).(Claims)
	return c, ok
}

// UserID returns the authenticated user's ID, if any.
func UserID(ctx context.Context) (ids.ID, bool) {
	c, ok := FromContext(ctx)
	return c.UserID, ok
}

// Require rejects requests without a valid Bearer access token with 401
// `unauthenticated` (SRS-AUTH-008) and stores the claims for handlers.
func Require(t *Tokens) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || raw == "" {
				httpserver.WriteError(w, r, apperr.Unauthenticated(""))
				return
			}
			c, err := t.Verify(strings.TrimSpace(raw))
			if err != nil {
				httpserver.WriteError(w, r, apperr.Unauthenticated(""))
				return
			}
			next.ServeHTTP(w, r.WithContext(WithClaims(r.Context(), c)))
		})
	}
}
