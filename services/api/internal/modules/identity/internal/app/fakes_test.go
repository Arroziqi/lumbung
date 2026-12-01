package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity/internal/domain"
	"lumbung/services/api/internal/platform/ratelimit"
)

type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time { return c.t }

type uow struct{}

func (uow) Do(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type store struct {
	users    map[ids.ID]domain.User
	sessions map[string]*domain.Session // by token hash
	resets   map[string]*domain.PasswordReset
	sent     []ResetRequested
}

func newStore() *store {
	return &store{users: map[ids.ID]domain.User{}, sessions: map[string]*domain.Session{}, resets: map[string]*domain.PasswordReset{}}
}

// UserRepo
type users struct{ *store }

func (s users) Create(_ context.Context, u domain.User, _ time.Time) error {
	for _, x := range s.users {
		if strings.EqualFold(x.Email, u.Email) {
			return ErrEmailTaken
		}
	}
	s.users[u.ID] = u
	return nil
}
func (s users) ByEmail(_ context.Context, email string) (domain.User, error) {
	for _, x := range s.users {
		if strings.EqualFold(x.Email, email) {
			return x, nil
		}
	}
	return domain.User{}, ErrNotFound
}
func (s users) ByID(_ context.Context, id ids.ID) (domain.User, error) {
	u, ok := s.users[id]
	if !ok {
		return domain.User{}, ErrNotFound
	}
	return u, nil
}
func (s users) Summaries(_ context.Context, userIDs []ids.ID) ([]domain.User, error) {
	var out []domain.User
	for _, id := range userIDs {
		if u, ok := s.users[id]; ok {
			out = append(out, u)
		}
	}
	return out, nil
}
func (s users) SetPassword(_ context.Context, id ids.ID, hash string, _ time.Time) error {
	u := s.users[id]
	u.PasswordHash = hash
	s.users[id] = u
	return nil
}

func (s users) SetFullName(_ context.Context, id ids.ID, name string, _ time.Time) error {
	u, ok := s.users[id]
	if !ok {
		return ErrNotFound
	}
	u.FullName = name
	s.users[id] = u
	return nil
}

// SessionRepo
type sessions struct{ *store }

func (s sessions) Create(_ context.Context, n NewSession) error {
	s.sessions[n.TokenHash] = &domain.Session{ID: n.ID, UserID: n.UserID, FamilyID: n.FamilyID, ExpiresAt: n.ExpiresAt}
	return nil
}
func (s sessions) ByTokenHash(_ context.Context, h string) (domain.Session, error) {
	x, ok := s.sessions[h]
	if !ok {
		return domain.Session{}, ErrNotFound
	}
	return *x, nil
}
func (s sessions) Rotate(_ context.Context, id ids.ID, now time.Time) (bool, error) {
	for _, x := range s.sessions {
		if x.ID == id && x.RotatedAt == nil && x.RevokedAt == nil {
			x.RotatedAt = &now
			return true, nil
		}
	}
	return false, nil
}
func (s sessions) RevokeFamily(_ context.Context, fam ids.ID, now time.Time) error {
	for _, x := range s.sessions {
		if x.FamilyID == fam && x.RevokedAt == nil {
			x.RevokedAt = &now
		}
	}
	return nil
}
func (s sessions) RevokeUser(_ context.Context, uid ids.ID, now time.Time) error {
	for _, x := range s.sessions {
		if x.UserID == uid && x.RevokedAt == nil {
			x.RevokedAt = &now
		}
	}
	return nil
}
func (s *store) activeSessions(uid ids.ID) int {
	n := 0
	for _, x := range s.sessions {
		if x.UserID == uid && x.RevokedAt == nil && x.RotatedAt == nil {
			n++
		}
	}
	return n
}

// ResetRepo
type resets struct{ *store }

func (s resets) InvalidateUnused(_ context.Context, uid ids.ID, now time.Time) error {
	for _, r := range s.resets {
		if r.UserID == uid && r.UsedAt == nil && r.InvalidatedAt == nil {
			r.InvalidatedAt = &now
		}
	}
	return nil
}
func (s resets) Create(_ context.Context, n NewReset) error {
	s.resets[n.TokenHash] = &domain.PasswordReset{ID: n.ID, UserID: n.UserID, ExpiresAt: n.ExpiresAt}
	return nil
}
func (s resets) ByTokenHash(_ context.Context, h string) (domain.PasswordReset, error) {
	r, ok := s.resets[h]
	if !ok {
		return domain.PasswordReset{}, ErrNotFound
	}
	return *r, nil
}
func (s resets) MarkUsed(_ context.Context, id ids.ID, now time.Time) (bool, error) {
	for _, r := range s.resets {
		if r.ID == id && r.UsedAt == nil && r.InvalidatedAt == nil {
			r.UsedAt = &now
			return true, nil
		}
	}
	return false, nil
}

type notifier struct{ *store }

func (n notifier) PasswordResetRequested(_ context.Context, e ResetRequested) error {
	n.sent = append(n.sent, e)
	return nil
}

// plainHasher marks hashes so tests can assert nothing stores plaintext.
type plainHasher struct{}

func (plainHasher) Hash(p string) (string, error)    { return "hashed:" + p, nil }
func (plainHasher) Verify(h, p string) (bool, error) { return h == "hashed:"+p, nil }

type tokens struct{}

func (tokens) Issue(uid, sid ids.ID) (string, time.Duration, error) {
	return fmt.Sprintf("access:%s:%s", uid, sid), 15 * time.Minute, nil
}

type harness struct {
	*store
	clock *fakeClock
	deps  *Deps
	n     int
}

func newHarness() *harness {
	h := &harness{store: newStore(), clock: &fakeClock{t: time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)}}
	h.deps = &Deps{
		UoW: uow{}, Users: users{h.store}, Sessions: sessions{h.store}, Resets: resets{h.store},
		Hasher: plainHasher{}, Tokens: tokens{}, Limiter: ratelimit.New(h.clock), Notifier: notifier{h.store},
		Clock:    h.clock,
		NewToken: func() string { h.n++; return fmt.Sprintf("token-%03d-xxxxxxxxxxxxxxxxxxxx", h.n) },
	}
	return h
}
