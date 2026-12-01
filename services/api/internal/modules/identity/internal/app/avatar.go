package app

import (
	"context"
	"errors"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity/internal/domain"
)

// PutAvatar stores the caller's profile photo after re-encoding it (SRS-PRF-003).
type PutAvatar struct{ *Deps }

// Execute normalizes the image and replaces any previous photo. It returns the user
// with the new avatar URL.
func (uc PutAvatar) Execute(ctx context.Context, userID ids.ID, body []byte) (domain.User, error) {
	if len(body) > domain.AvatarMaxBytes {
		return domain.User{}, apperr.Validation(apperr.FieldError{Field: "body", Code: "too_long"})
	}
	img, err := uc.Images.Normalize(body)
	if err != nil {
		return domain.User{}, err
	}
	if len(img) > domain.AvatarMaxBytes {
		// Not reachable for an opaque 256×256 image (ADR-0023); never store an oversized row.
		return domain.User{}, apperr.Validation(apperr.FieldError{Field: "body", Code: "too_long"})
	}
	var out domain.User
	err = uc.UoW.Do(ctx, func(ctx context.Context) error {
		u, err := uc.Users.ByID(ctx, userID)
		if err != nil {
			return err
		}
		etag := domain.AvatarETag(img)
		if err := uc.Avatars.Put(ctx, userID, img, etag, uc.Clock.Now()); err != nil {
			return err
		}
		u.AvatarETag = etag
		out = u
		return nil
	})
	if errors.Is(err, ErrNotFound) {
		return domain.User{}, apperr.Unauthenticated("")
	}
	return out, err
}

// DeleteAvatar removes the caller's photo; initials are shown instead (AC-023-4).
// Removing a photo that does not exist succeeds.
type DeleteAvatar struct{ *Deps }

// Execute deletes the photo row.
func (uc DeleteAvatar) Execute(ctx context.Context, userID ids.ID) error {
	return uc.UoW.Do(ctx, func(ctx context.Context) error { return uc.Avatars.Delete(ctx, userID) })
}

// GetAvatar returns a user's photo to that user or to a member of a household they
// share; anyone else, and a user without a photo, gets not_found (SRS-PRF-004, AC-023-5).
type GetAvatar struct{ *Deps }

// Execute checks access, then loads the photo.
func (uc GetAvatar) Execute(ctx context.Context, callerID, userID ids.ID) (Avatar, error) {
	if callerID != userID {
		ok, err := uc.Peers.ShareHousehold(ctx, callerID, userID)
		if err != nil {
			return Avatar{}, err
		}
		if !ok {
			return Avatar{}, apperr.NotFound()
		}
	}
	a, err := uc.Avatars.Get(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		return Avatar{}, apperr.NotFound()
	}
	return a, err
}
