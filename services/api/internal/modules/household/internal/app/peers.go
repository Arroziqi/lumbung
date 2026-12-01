package app

import (
	"context"

	"lumbung/services/api/internal/kernel/ids"
)

// SharesHousehold answers whether two users are active members of a common household.
// Identity uses it to decide who may see a profile photo (SRS-PRF-004, ADR-0023).
type SharesHousehold struct{ *Deps }

// Execute is true for the same user, or when both have an active membership in one
// household.
func (uc SharesHousehold) Execute(ctx context.Context, a, b ids.ID) (bool, error) {
	if a == b {
		return true, nil
	}
	return uc.Households.ShareHousehold(ctx, a, b)
}
