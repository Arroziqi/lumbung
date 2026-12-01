package domain

import (
	"testing"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
)

func errCode(err error) string {
	if err == nil {
		return ""
	}
	e, _ := apperr.As(err)
	return e.Code
}

func TestParseRole(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{"owner": "", "member": "", "": "required", "admin": "invalid_format", "Owner": "invalid_format"} {
		if _, err := ParseRole("role", in); code(err) != want {
			t.Errorf("ParseRole(%q) = %q; want %q", in, code(err), want)
		}
	}
}

// SRS-HH-004, SRS-HH-005, BR-013, AC-007-2, AC-007-3.
func TestCheckRoleChange(t *testing.T) {
	t.Parallel()
	me, other := ids.New(), ids.New()
	owner := actor.Actor{UserID: me, Role: actor.RoleOwner}
	member := actor.Actor{UserID: me, Role: actor.RoleMember}
	tests := []struct {
		name   string
		a      actor.Actor
		target Member
		role   actor.Role
		owners int
		want   string
	}{
		{"promote member (AC-007-2)", owner, Member{UserID: other, Role: actor.RoleMember}, actor.RoleOwner, 1, ""},
		{"demote other owner", owner, Member{UserID: other, Role: actor.RoleOwner}, actor.RoleMember, 2, ""},
		{"demote self as only owner (AC-007-3)", owner, Member{UserID: me, Role: actor.RoleOwner}, actor.RoleMember, 1, "last_owner"},
		{"demote self with another owner", owner, Member{UserID: me, Role: actor.RoleOwner}, actor.RoleMember, 2, ""},
		{"same role is fine", owner, Member{UserID: me, Role: actor.RoleOwner}, actor.RoleOwner, 1, ""},
		{"member cannot change roles", member, Member{UserID: other, Role: actor.RoleMember}, actor.RoleOwner, 1, "forbidden"},
		{"member cannot promote self", member, Member{UserID: me, Role: actor.RoleMember}, actor.RoleOwner, 1, "forbidden"},
	}
	for _, tt := range tests {
		if got := errCode(CheckRoleChange(tt.a, tt.target, tt.role, tt.owners)); got != tt.want {
			t.Errorf("%s: %q; want %q", tt.name, got, tt.want)
		}
	}
}

// SRS-HH-005, BR-013, AC-007-3, AC-007-4, AC-008-2.
func TestCheckRemoval(t *testing.T) {
	t.Parallel()
	me, other := ids.New(), ids.New()
	owner := actor.Actor{UserID: me, Role: actor.RoleOwner}
	member := actor.Actor{UserID: me, Role: actor.RoleMember}
	tests := []struct {
		name   string
		a      actor.Actor
		target Member
		owners int
		want   string
	}{
		{"owner removes member (AC-007-4)", owner, Member{UserID: other, Role: actor.RoleMember}, 1, ""},
		{"owner removes another owner", owner, Member{UserID: other, Role: actor.RoleOwner}, 2, ""},
		{"only owner leaves (AC-007-3)", owner, Member{UserID: me, Role: actor.RoleOwner}, 1, "last_owner"},
		{"owner leaves with another owner", owner, Member{UserID: me, Role: actor.RoleOwner}, 2, ""},
		{"member leaves (AC-008-2)", member, Member{UserID: me, Role: actor.RoleMember}, 1, ""},
		{"member removes someone else", member, Member{UserID: other, Role: actor.RoleMember}, 1, "forbidden"},
	}
	for _, tt := range tests {
		if got := errCode(CheckRemoval(tt.a, tt.target, tt.owners)); got != tt.want {
			t.Errorf("%s: %q; want %q", tt.name, got, tt.want)
		}
	}
}
