// Package fakeocr is the OCR used in test mode (APP_ENV=test, OCR_FAKE=true; ADR-0035):
// it answers from the fixtures in fixtures/, keyed by the upload's file name without its
// extension (qris-bensin.png → fixtures/qris-bensin.txt). An unknown name reads nothing;
// the name "unreadable" is an undecodable image and "offline" a service that is down.
package fakeocr

import (
	"context"
	"embed"
	"fmt"
	"path"
	"strings"

	"lumbung/services/api/internal/modules/capture/internal/app"
)

//go:embed fixtures/*.txt
var fixtures embed.FS

// Reader is the fake OCR.
type Reader struct{}

// Read returns the fixture text for name.
func (Reader) Read(_ context.Context, _ []byte, name string) (string, error) {
	key := strings.TrimSuffix(path.Base(strings.ReplaceAll(name, "\\", "/")), path.Ext(name))
	switch key {
	case "unreadable":
		return "", app.ErrImageUnreadable
	case "offline":
		return "", fmt.Errorf("%w: fake offline", app.ErrOCRUnavailable)
	}
	b, err := fixtures.ReadFile("fixtures/" + key + ".txt")
	if err != nil {
		return "", nil
	}
	return strings.TrimRight(string(b), "\n"), nil
}
