package password

import (
	"strings"
	"testing"
)

// AC-001-4: Argon2id hash with the documented parameters, never plaintext.
func TestArgon2id_HashAndVerify(t *testing.T) {
	t.Parallel()
	h := Argon2id{P: Default}
	enc, err := h.Hash("rahasia123")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(enc, "$argon2id$v=19$m=65536,t=3,p=2$") || strings.Contains(enc, "rahasia123") {
		t.Fatalf("encoded = %q", enc)
	}
	if ok, err := h.Verify(enc, "rahasia123"); !ok || err != nil {
		t.Fatalf("verify correct = %v, %v", ok, err)
	}
	if ok, _ := h.Verify(enc, "rahasia124"); ok {
		t.Fatal("wrong password must not verify")
	}
	other, _ := h.Hash("rahasia123")
	if other == enc {
		t.Fatal("salt must differ per hash")
	}
}

func TestArgon2id_VerifyMalformed(t *testing.T) {
	t.Parallel()
	for _, enc := range []string{"", "plain", "$argon2i$v=19$m=1,t=1,p=1$c2FsdA$a2V5", "$argon2id$v=18$m=1,t=1,p=1$c2FsdA$a2V5", "$argon2id$v=19$m=x$c2FsdA$a2V5", "$argon2id$v=19$m=1,t=1,p=1$!!$a2V5"} {
		if ok, err := (Argon2id{}).Verify(enc, "x"); ok || err == nil {
			t.Errorf("Verify(%q) = %v, %v; want error", enc, ok, err)
		}
	}
}
