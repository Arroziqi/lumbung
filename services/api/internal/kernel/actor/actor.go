// Package actor describes who performs a household-scoped request. It is resolved once
// per request by the membership middleware and passed to use cases.
package actor

import (
	"time"

	"lumbung/services/api/internal/kernel/ids"
)

// Role is a household role.
type Role string

const (
	RoleOwner  Role = "owner"
	RoleMember Role = "member"
)

// Actor is the authenticated user acting within one household.
type Actor struct {
	UserID      ids.ID
	HouseholdID ids.ID
	Role        Role
	Timezone    *time.Location
}

// IsOwner reports whether the actor is an owner of the household.
func (a Actor) IsOwner() bool { return a.Role == RoleOwner }
