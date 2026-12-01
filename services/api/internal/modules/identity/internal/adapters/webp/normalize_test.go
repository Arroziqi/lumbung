package webp

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math/rand"
	"testing"

	"github.com/HugoSmits86/nativewebp"
	xwebp "golang.org/x/image/webp"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/modules/identity/internal/domain"
)

func encode(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := nativewebp.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func solid(w, h int, c color.Color) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			m.Set(x, y, c)
		}
	}
	return m
}

func chunk(id string, data []byte) []byte {
	out := append([]byte(id), make([]byte, 4)...)
	binary.LittleEndian.PutUint32(out[4:], uint32(len(data)))
	out = append(out, data...)
	if len(data)%2 == 1 {
		out = append(out, 0)
	}
	return out
}

// withEXIF wraps a simple lossless WebP into an extended (VP8X) file with an EXIF chunk,
// like a phone photo that carries GPS data.
func withEXIF(t *testing.T, simple []byte, exif []byte) []byte {
	t.Helper()
	vp8l := simple[12:] // RIFF header (12 bytes), then the VP8L chunk
	flags := make([]byte, 10)
	flags[0] = 0x08                 // EXIF present
	flags[4], flags[7] = 0xFF, 0xFF // canvas 256×256: (w−1, h−1) as 24-bit values
	body := append([]byte("WEBP"), chunk("VP8X", flags)...)
	body = append(body, vp8l...)
	body = append(body, chunk("EXIF", exif)...)
	out := append([]byte("RIFF"), make([]byte, 4)...)
	binary.LittleEndian.PutUint32(out[4:], uint32(len(body)))
	return append(out, body...)
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	e, ok := apperr.As(err)
	if !ok || len(e.Fields) != 1 || e.Fields[0].Field != "body" || e.Fields[0].Code != code {
		t.Fatalf("err = %v; want body %s", err, code)
	}
}

// SRS-PRF-003: only WebP of exactly 256×256 is accepted.
func TestNormalize_Rejects(t *testing.T) {
	var p bytes.Buffer
	_ = png.Encode(&p, solid(256, 256, color.Black))
	for name, in := range map[string][]byte{"png": p.Bytes(), "garbage": []byte("RIFF....WEBPxxxx"), "empty": nil} {
		_, err := Normalizer{}.Normalize(in)
		t.Run(name, func(t *testing.T) { wantCode(t, err, "invalid_format") })
	}
	for _, size := range [][2]int{{255, 256}, {256, 512}, {1024, 768}} {
		_, err := Normalizer{}.Normalize(encode(t, solid(size[0], size[1], color.Black)))
		wantCode(t, err, "out_of_range")
	}
}

// SRS-PRF-003, ADR-0023: metadata is removed and transparency becomes white.
func TestNormalize_StripsMetadataAndAlpha(t *testing.T) {
	in := withEXIF(t, encode(t, solid(256, 256, color.NRGBA{R: 200, A: 0})), []byte("GPS -6.2,106.8"))
	if _, err := xwebp.Decode(bytes.NewReader(in)); err != nil {
		t.Fatalf("test input is not a valid WebP: %v", err)
	}
	out, err := Normalizer{}.Normalize(in)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out, []byte("EXIF")) || bytes.Contains(out, []byte("GPS")) || bytes.Contains(out, []byte("VP8X")) {
		t.Fatal("output still carries metadata")
	}
	img, err := xwebp.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 256 || b.Dy() != 256 {
		t.Fatalf("bounds = %v", b)
	}
	if r, g, b, a := img.At(10, 10).RGBA(); r>>8 != 255 || g>>8 != 255 || b>>8 != 255 || a>>8 != 255 {
		t.Fatalf("transparent pixel = %d,%d,%d,%d; want opaque white", r>>8, g>>8, b>>8, a>>8)
	}
}

// ADR-0023: the worst case (uniform noise) still fits the 200 KB column check.
func TestNormalize_WorstCaseFitsLimit(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	m := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	for i := range m.Pix {
		m.Pix[i] = byte(r.Intn(256))
	}
	out, err := Normalizer{}.Normalize(encode(t, m))
	if err != nil {
		t.Fatal(err)
	}
	if len(out) > domain.AvatarMaxBytes {
		t.Fatalf("worst case = %d bytes; limit %d", len(out), domain.AvatarMaxBytes)
	}
}
