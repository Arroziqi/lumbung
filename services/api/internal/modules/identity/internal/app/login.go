package app

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity/internal/domain"
)

// LoginCmd is a login request.
type LoginCmd struct {
	Email, Password string
	Client          Client
}

// Login verifies credentials and starts a session (US-002, SRS-AUTH-004, 007).
type Login struct{ *Deps }

var (
	dummyOnce sync.Once
	dummyHash string
)

func invalidCredentials() error {
	return apperr.Unauthenticated("invalid_credentials")
}

// Execute returns the same generic error for an unknown email and a wrong password.
func (uc Login) Execute(ctx context.Context, cmd LoginCmd) (SessionResult, error) {
	email := strings.TrimSpace(cmd.Email)
	if err := domain.Collect(requiredField("email", email), requiredField("password", cmd.Password)); err != nil {
		return SessionResult{}, err
	}
	key := "login:" + strings.ToLower(email) + ":" + ipKey(cmd.Client.IP)
	if ok, retry := uc.Limiter.Allow(key, 5, time.Minute); !ok {
		return SessionResult{}, apperr.RateLimitedFor(retry)
	}
	u, err := uc.Users.ByEmail(ctx, email)
	if errors.Is(err, ErrNotFound) {
		// Spend the same hashing time as a real check so timing does not reveal accounts.
		dummyOnce.Do(func() { dummyHash, _ = uc.Hasher.Hash("not-a-real-password") })
		_, _ = uc.Hasher.Verify(dummyHash, cmd.Password)
		return SessionResult{}, invalidCredentials()
	}
	if err != nil {
		return SessionResult{}, apperr.Internal(err)
	}
	ok, err := uc.Hasher.Verify(u.PasswordHash, cmd.Password)
	if err != nil {
		return SessionResult{}, apperr.Internal(err)
	}
	if !ok {
		return SessionResult{}, invalidCredentials()
	}
	var res SessionResult
	err = uc.UoW.Do(ctx, func(ctx context.Context) error {
		var err error
		res, err = startSession(ctx, uc.Deps, u, ids.New(), cmd.Client)
		return err
	})
	return res, err
}

func requiredField(field, v string) *apperr.FieldError {
	if v == "" {
		return &apperr.FieldError{Field: field, Code: "required"}
	}
	return nil
}
