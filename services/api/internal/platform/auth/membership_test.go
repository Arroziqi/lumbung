package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/ids"
)

type fakeResolver struct {
	member ids.ID
	err    error
}

func (f fakeResolver) Resolve(_ context.Context, uid, hid ids.ID) (actor.Actor, bool, error) {
	if f.err != nil {
		return actor.Actor{}, false, f.err
	}
	if uid != f.member {
		return actor.Actor{}, false, nil
	}
	return actor.Actor{UserID: uid, HouseholdID: hid, Role: actor.RoleMember}, true, nil
}

// SRS-HH-013: members pass with an actor; everyone else gets 404, never 403.
func TestRequireMember(t *testing.T) {
	t.Parallel()
	member, stranger, hid := ids.New(), ids.New(), ids.New()
	route := func(res MembershipResolver) http.Handler {
		r := chi.NewRouter()
		r.With(RequireMember(res)).Get("/households/{householdId}", func(w http.ResponseWriter, r *http.Request) {
			a, ok := ActorFrom(r.Context())
			if !ok || a.UserID != member || a.HouseholdID != hid {
				t.Errorf("actor = %+v, %v", a, ok)
			}
			w.WriteHeader(204)
		})
		return r
	}
	tests := []struct {
		name string
		user *ids.ID
		path string
		res  fakeResolver
		want int
	}{
		{"member", &member, "/households/" + hid.String(), fakeResolver{member: member}, 204},
		{"non-member", &stranger, "/households/" + hid.String(), fakeResolver{member: member}, 404},
		{"malformed id", &member, "/households/not-a-uuid", fakeResolver{member: member}, 404},
		{"no claims", nil, "/households/" + hid.String(), fakeResolver{member: member}, 401},
		{"resolver error", &member, "/households/" + hid.String(), fakeResolver{err: errors.New("db down")}, 500},
	}
	for _, tt := range tests {
		req := httptest.NewRequest("GET", tt.path, nil)
		if tt.user != nil {
			req = req.WithContext(WithClaims(req.Context(), Claims{UserID: *tt.user}))
		}
		rec := httptest.NewRecorder()
		route(tt.res).ServeHTTP(rec, req)
		if rec.Code != tt.want {
			t.Errorf("%s: status %d; want %d", tt.name, rec.Code, tt.want)
		}
	}
	if _, ok := ActorFrom(context.Background()); ok {
		t.Error("no actor expected")
	}
}
