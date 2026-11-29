package actor

import "testing"

func TestActor_IsOwner(t *testing.T) {
	t.Parallel()
	if !(Actor{Role: RoleOwner}).IsOwner() {
		t.Error("owner must be owner")
	}
	if (Actor{Role: RoleMember}).IsOwner() {
		t.Error("member must not be owner")
	}
}
