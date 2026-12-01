package app

import (
	"context"
	"errors"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity/internal/domain"
)

// UpdateProfileCmd changes the caller's own profile (SRS-PRF-001). Email is not editable
// in MVP 1.
type UpdateProfileCmd struct {
	UserID   ids.ID
	FullName string
}

// UpdateProfile serves updateMe (US-023, SRS-PRF-001).
type UpdateProfile struct{ *Deps }

// Execute validates the name (2–150 characters after collapsing spaces) and stores it.
// A deleted or unknown user is unauthenticated, as in GetMe.
func (uc UpdateProfile) Execute(ctx context.Context, cmd UpdateProfileCmd) (domain.User, error) {
	name, ferr := domain.NormalizeFullName("full_name", cmd.FullName)
	if err := domain.Collect(ferr); err != nil {
		return domain.User{}, err
	}
	var out domain.User
	err := uc.UoW.Do(ctx, func(ctx context.Context) error {
		if err := uc.Users.SetFullName(ctx, cmd.UserID, name, uc.Clock.Now()); err != nil {
			return err
		}
		u, err := uc.Users.ByID(ctx, cmd.UserID)
		out = u
		return err
	})
	if errors.Is(err, ErrNotFound) {
		return domain.User{}, apperr.Unauthenticated("")
	}
	return out, err
}
