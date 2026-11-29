package app

import (
	"context"
	"errors"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity/internal/domain"
)

// Refresh rotates a refresh token (SRS-AUTH-005, AC-002-3, AC-002-5).
type Refresh struct{ *Deps }

func sessionExpired() error { return apperr.Unauthenticated("session_expired") }

// Execute rotates the presented token; reuse of a rotated token revokes the family.
func (uc Refresh) Execute(ctx context.Context, token string, c Client) (SessionResult, error) {
	if token == "" {
		return SessionResult{}, sessionExpired()
	}
	var res SessionResult
	var reused bool
	err := uc.UoW.Do(ctx, func(ctx context.Context) error {
		s, err := uc.Sessions.ByTokenHash(ctx, domain.HashToken(token))
		if errors.Is(err, ErrNotFound) {
			return sessionExpired()
		}
		if err != nil {
			return err
		}
		now := uc.Clock.Now()
		switch domain.DecideRefresh(s, now) {
		case domain.RefreshDenied:
			return sessionExpired()
		case domain.RefreshReuse:
			reused = true
			return uc.Sessions.RevokeFamily(ctx, s.FamilyID, now)
		case domain.RefreshOK:
		}
		rotated, err := uc.Sessions.Rotate(ctx, s.ID, now)
		if err != nil {
			return err
		}
		if !rotated { // a concurrent request rotated it first: treat as reuse
			reused = true
			return uc.Sessions.RevokeFamily(ctx, s.FamilyID, now)
		}
		u, err := uc.Users.ByID(ctx, s.UserID)
		if err != nil {
			return err
		}
		res, err = startSession(ctx, uc.Deps, u, s.FamilyID, c)
		return err
	})
	if err != nil {
		return SessionResult{}, err
	}
	if reused { // committed the revocation; now report failure
		return SessionResult{}, sessionExpired()
	}
	return res, nil
}

// Logout revokes the session family of the presented refresh token (SRS-AUTH-006).
type Logout struct{ *Deps }

// Execute is idempotent: an unknown or missing token is not an error.
func (uc Logout) Execute(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	s, err := uc.Sessions.ByTokenHash(ctx, domain.HashToken(token))
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return uc.Sessions.RevokeFamily(ctx, s.FamilyID, uc.Clock.Now())
}

// GetMe returns the authenticated user.
type GetMe struct{ *Deps }

// Execute loads the user; a deleted or unknown user is unauthenticated.
func (uc GetMe) Execute(ctx context.Context, userID ids.ID) (domain.User, error) {
	u, err := uc.Users.ByID(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		return domain.User{}, apperr.Unauthenticated("")
	}
	return u, err
}
