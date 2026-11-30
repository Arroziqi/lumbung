package app

import (
	"context"

	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/identity/internal/domain"
)

// LookupUsers serves the identity Directory contract: names and emails of users other
// modules hold IDs of (e.g. household members, US-007 AC-007-1).
type LookupUsers struct{ *Deps }

// Execute returns the known users among userIDs, keyed by ID.
func (uc LookupUsers) Execute(ctx context.Context, userIDs []ids.ID) (map[ids.ID]domain.User, error) {
	out := make(map[ids.ID]domain.User, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	list, err := uc.Users.Summaries(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	for _, u := range list {
		out[u.ID] = u
	}
	return out, nil
}
