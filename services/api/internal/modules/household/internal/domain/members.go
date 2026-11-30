package domain

import (
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
)

// Member is an active membership of a household.
type Member struct {
	ID          ids.ID
	HouseholdID ids.ID
	UserID      ids.ID
	Role        actor.Role
	JoinedAt    time.Time
}

// ParseRole accepts the two roles of SRS-HH-004.
func ParseRole(field, s string) (actor.Role, *apperr.FieldError) {
	switch r := actor.Role(s); r {
	case actor.RoleOwner, actor.RoleMember:
		return r, nil
	case "":
		return "", &apperr.FieldError{Field: field, Code: "required"}
	default:
		return "", &apperr.FieldError{Field: field, Code: "invalid_format"}
	}
}

func lastOwner() error {
	return apperr.Conflict("last_owner", "the household must keep at least one owner")
}

// CheckRoleChange applies SRS §4 (owners only) and BR-013 to changing target's role.
// owners is the number of active owners, read under lock.
func CheckRoleChange(a actor.Actor, target Member, role actor.Role, owners int) error {
	if !CanManage(a) {
		return apperr.Forbidden()
	}
	if target.Role == actor.RoleOwner && role != actor.RoleOwner && owners <= 1 {
		return lastOwner()
	}
	return nil
}

// CheckRemoval applies SRS-HH-005: owners remove anyone, everyone may leave (remove
// their own membership), and no removal may leave zero owners (BR-013).
func CheckRemoval(a actor.Actor, target Member, owners int) error {
	if target.UserID != a.UserID && !CanManage(a) {
		return apperr.Forbidden()
	}
	if target.Role == actor.RoleOwner && owners <= 1 {
		return lastOwner()
	}
	return nil
}
