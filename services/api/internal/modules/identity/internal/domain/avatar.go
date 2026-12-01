package domain

import (
	"crypto/sha256"
	"encoding/hex"
)

const (
	// AvatarSide is the only accepted width and height of a profile photo (SRS-PRF-003).
	AvatarSide = 256
	// AvatarMaxBytes is the largest accepted upload and stored photo (SRS-PRF-003,
	// database check ck_user_avatars_size).
	AvatarMaxBytes = 200 * 1024
)

// AvatarETag is the short content hash stored with a photo: the first 16 hex characters
// of its SHA-256 (ADR-0023).
func AvatarETag(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])[:16]
}

// AvatarURL is the photo's URL with a cache-busting version, or nil without a photo
// (ADR-0016: `/api/v1/users/{id}/avatar?v=<etag>`).
func (u User) AvatarURL() *string {
	if u.AvatarETag == "" {
		return nil
	}
	s := "/api/v1/users/" + u.ID.String() + "/avatar?v=" + u.AvatarETag
	return &s
}
