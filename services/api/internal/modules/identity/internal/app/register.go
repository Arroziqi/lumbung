package app

import (
	"context"
	"errors"
	"time"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity/internal/domain"
)

// RegisterCmd is a registration request (SRS-AUTH-001..003).
type RegisterCmd struct {
	Email, Password, FullName string
	Client                    Client
}

// Register creates a user and logs them in (US-001).
type Register struct{ *Deps }

// Execute validates, hashes the password, creates the user and starts a session.
func (uc Register) Execute(ctx context.Context, cmd RegisterCmd) (SessionResult, error) {
	if ok, retry := uc.Limiter.Allow("register:ip:"+ipKey(cmd.Client.IP), 5, time.Hour); !ok {
		return SessionResult{}, apperr.RateLimitedFor(retry)
	}
	email, e1 := domain.NormalizeEmail("email", cmd.Email)
	name, e3 := domain.NormalizeFullName("full_name", cmd.FullName)
	if err := domain.Collect(e1, domain.ValidatePassword("password", cmd.Password), e3); err != nil {
		return SessionResult{}, err
	}
	hash, err := uc.Hasher.Hash(cmd.Password)
	if err != nil {
		return SessionResult{}, apperr.Internal(err)
	}
	u := domain.User{ID: ids.New(), Email: email, PasswordHash: hash, FullName: name, Locale: "id-ID"}
	var res SessionResult
	err = uc.UoW.Do(ctx, func(ctx context.Context) error {
		if err := uc.Users.Create(ctx, u, uc.Clock.Now()); err != nil {
			return err
		}
		var err error
		res, err = startSession(ctx, uc.Deps, u, ids.New(), cmd.Client)
		return err
	})
	if errors.Is(err, ErrEmailTaken) {
		return SessionResult{}, apperr.Conflict("email_taken", "email already registered")
	}
	return res, err
}
