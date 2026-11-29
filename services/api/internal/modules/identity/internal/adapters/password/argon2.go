// Package password hashes passwords with Argon2id in the PHC string format, so the
// parameters travel with each hash and can be raised later (cross-cutting concerns §1).
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Params are Argon2id cost parameters.
type Params struct {
	MemoryKiB   uint32
	Iterations  uint32
	Parallelism uint8
	SaltLen     int
	KeyLen      uint32
}

// Default is memory 64 MiB, iterations 3, parallelism 2, salt 16 B, key 32 B.
var Default = Params{MemoryKiB: 64 * 1024, Iterations: 3, Parallelism: 2, SaltLen: 16, KeyLen: 32}

// Argon2id implements app.Hasher.
type Argon2id struct{ P Params }

var b64 = base64.RawStdEncoding

// Hash returns $argon2id$v=19$m=<kib>,t=<iter>,p=<par>$<salt>$<key>.
func (a Argon2id) Hash(pw string) (string, error) {
	salt := make([]byte, a.P.SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(pw), salt, a.P.Iterations, a.P.MemoryKiB, a.P.Parallelism, a.P.KeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, a.P.MemoryKiB, a.P.Iterations, a.P.Parallelism, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

var errFormat = errors.New("password: malformed hash")

// Verify recomputes the hash with the parameters stored in encoded.
func (Argon2id) Verify(encoded, pw string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errFormat
	}
	var v int
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[2], "v=%d", &v); err != nil || v != argon2.Version {
		return false, errFormat
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false, errFormat
	}
	salt, err1 := b64.DecodeString(parts[4])
	key, err2 := b64.DecodeString(parts[5])
	if err1 != nil || err2 != nil || len(key) == 0 {
		return false, errFormat
	}
	got := argon2.IDKey([]byte(pw), salt, t, m, p, uint32(len(key))) //nolint:gosec // len(key) is a decoded 32-byte key
	return subtle.ConstantTimeCompare(got, key) == 1, nil
}
