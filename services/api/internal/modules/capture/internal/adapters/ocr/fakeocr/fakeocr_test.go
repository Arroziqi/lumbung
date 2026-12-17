package fakeocr

import (
	"context"
	"errors"
	"strings"
	"testing"

	"lumbung/services/api/internal/modules/capture/internal/app"
)

func TestReader(t *testing.T) {
	r := Reader{}
	if text, err := r.Read(context.Background(), nil, "e2e/qris-bensin.png"); err != nil || !strings.HasPrefix(text, "Pembayaran Berhasil\nRp100.000") || strings.HasSuffix(text, "\n") {
		t.Fatalf("%q %v", text, err)
	}
	if text, err := r.Read(context.Background(), nil, "kucing.jpg"); err != nil || text != "" {
		t.Fatalf("unknown: %q %v", text, err)
	}
	if _, err := r.Read(context.Background(), nil, "unreadable.png"); !errors.Is(err, app.ErrImageUnreadable) {
		t.Fatal(err)
	}
	if _, err := r.Read(context.Background(), nil, "offline.png"); !errors.Is(err, app.ErrOCRUnavailable) {
		t.Fatal(err)
	}
}
