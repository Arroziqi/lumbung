package photo

import "bytes"

// MaxImageBytes is the largest accepted image (SRS-PHO-001): the request body limit;
// the web shrinks photos first (SRS-PHO-005).
const MaxImageBytes = 1 << 20

// ImageType returns the image's media type from its first bytes: image/jpeg, image/png
// or image/webp; ok is false for anything else (SRS-PHO-001).
func ImageType(b []byte) (string, bool) {
	switch {
	case len(b) >= 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF:
		return "image/jpeg", true
	case len(b) >= 8 && bytes.Equal(b[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}):
		return "image/png", true
	case len(b) >= 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return "image/webp", true
	}
	return "", false
}
