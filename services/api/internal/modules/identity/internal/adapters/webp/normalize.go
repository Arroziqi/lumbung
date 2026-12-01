// Package webp checks uploaded profile photos and re-encodes them as lossless WebP
// without metadata (SRS-PRF-003, ADR-0023). Pure Go: works with CGO disabled.
package webp

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"

	"github.com/HugoSmits86/nativewebp"
	xwebp "golang.org/x/image/webp"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/modules/identity/internal/domain"
)

// Normalizer implements app.ImageNormalizer.
type Normalizer struct{}

func invalid(code string) error {
	return apperr.Validation(apperr.FieldError{Field: "body", Code: code})
}

// Normalize accepts only a WebP image of exactly 256×256 pixels. It flattens the image
// onto opaque white (so the lossless output stays below the size limit) and encodes it
// again, which drops EXIF, ICC and XMP chunks.
func (Normalizer) Normalize(b []byte) ([]byte, error) {
	cfg, err := xwebp.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return nil, invalid("invalid_format")
	}
	if cfg.Width != domain.AvatarSide || cfg.Height != domain.AvatarSide {
		return nil, invalid("out_of_range")
	}
	src, err := xwebp.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, invalid("invalid_format")
	}
	dst := image.NewNRGBA(image.Rect(0, 0, domain.AvatarSide, domain.AvatarSide))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Over)
	var out bytes.Buffer
	if err := nativewebp.Encode(&out, dst, nil); err != nil {
		return nil, apperr.Internal(err)
	}
	return out.Bytes(), nil
}
