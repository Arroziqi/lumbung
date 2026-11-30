package identity

// Public contract: interfaces and DTOs other modules may depend on (ADR-0006).
// Use kernel types (ids, money, calendar) and plain DTOs, never domain entities.

import (
	"context"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity/internal/app"
)

// UserSummary is the public view of a user: what other members of a household may see.
type UserSummary struct {
	ID       ids.ID
	Email    string
	FullName string
	// AvatarURL is `/api/v1/users/{id}/avatar?v=<etag>`, nil without a photo (ADR-0016;
	// always nil until profile photos are implemented).
	AvatarURL *string
}

// UserDirectory looks up users by ID. Unknown IDs are absent from the result.
type UserDirectory interface {
	GetUsers(ctx context.Context, userIDs []ids.ID) (map[ids.ID]UserSummary, error)
}

type directory struct{ uc app.LookupUsers }

func (d directory) GetUsers(ctx context.Context, userIDs []ids.ID) (map[ids.ID]UserSummary, error) {
	found, err := d.uc.Execute(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[ids.ID]UserSummary, len(found))
	for id, u := range found {
		out[id] = UserSummary{ID: u.ID, Email: u.Email, FullName: u.FullName}
	}
	return out, nil
}
