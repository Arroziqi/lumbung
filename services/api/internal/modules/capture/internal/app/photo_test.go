package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
	"lumbung/services/api/internal/modules/capture/internal/domain/photo"
)

type fakeOCR struct {
	text  string
	err   error
	calls int
	name  string
}

func (f *fakeOCR) Read(_ context.Context, _ []byte, name string) (string, error) {
	f.calls++
	f.name = name
	return f.text, f.err
}

var pngBytes = []byte("\x89PNG\r\n\x1a\n....")

func photoUC(o OCR) ParsePhoto {
	return ParsePhoto{Entry: ParseEntry{History: &fakeHistory{}, Clock: clockAt(time.Date(2026, time.December, 17, 3, 0, 0, 0, time.UTC))}, OCR: o}
}

func photoErr(err error) string {
	var ae *apperr.Error
	if !errors.As(err, &ae) {
		return ""
	}
	if len(ae.Fields) > 0 {
		return ae.Fields[0].Field + ":" + ae.Fields[0].Code
	}
	return ae.Code
}

func TestParsePhoto_AC_050_1(t *testing.T) {
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	a := actor.Actor{UserID: ids.New(), HouseholdID: ids.New(), Timezone: jkt}
	o := &fakeOCR{text: "Pembayaran Berhasil\nRp100.000\nSPBUPERTAMINA34.123\nTanggal\n17 Des 2026,14:03\nTotal Bayar\nRp100.000"}
	r, err := photoUC(o).Execute(context.Background(), a, pngBytes, "qris.png", "bensin")
	if err != nil {
		t.Fatal(err)
	}
	if r.Kind != photo.KindPayment || r.Text != "bensin 100000 2026-12-17" || r.OCRText != o.text || o.name != "qris.png" {
		t.Fatalf("%+v", r)
	}
	if len(r.Drafts) != 1 || r.Drafts[0].Total != 100000 || r.Drafts[0].Items[0].Name != "bensin" || r.Drafts[0].Description != "SPBUPERTAMINA34.123" {
		t.Fatalf("drafts %+v", r.Drafts)
	}
}

func TestParsePhoto_NothingRead_AC_050_4(t *testing.T) {
	r, err := photoUC(&fakeOCR{text: "foto kucing"}).Execute(context.Background(), actor.Actor{}, pngBytes, "x.png", "bensin")
	if err != nil || r.Kind != photo.KindUnknown || r.Text != "" || len(r.Drafts) != 0 || r.OCRText != "foto kucing" {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestParsePhoto_Errors_SRS_PHO_001_004(t *testing.T) {
	big := append(append([]byte{}, pngBytes...), make([]byte, photo.MaxImageBytes)...)
	cases := []struct {
		name    string
		ocr     OCR
		image   []byte
		caption string
		want    string
	}{
		{"no image", &fakeOCR{}, nil, "", "image:required"},
		{"too large", &fakeOCR{}, big, "", "image:too_large"},
		{"gif", &fakeOCR{}, []byte("GIF89a...."), "", "image:unsupported"},
		{"caption too long", &fakeOCR{}, pngBytes, strings.Repeat("é", 501), "caption:too_long"},
		{"ocr off", nil, pngBytes, "", "ocr_unavailable"},
		{"ocr failing", &fakeOCR{err: fmt.Errorf("dial: %w", ErrOCRUnavailable)}, pngBytes, "", "ocr_unavailable"},
		{"undecodable", &fakeOCR{err: ErrImageUnreadable}, pngBytes, "", "image:unreadable"},
	}
	for _, c := range cases {
		_, err := photoUC(c.ocr).Execute(context.Background(), actor.Actor{}, c.image, "a.png", c.caption)
		if got := photoErr(err); got != c.want {
			t.Errorf("%s: %q (%v); want %q", c.name, got, err, c.want)
		}
	}
	// validation happens before OCR is called
	o := &fakeOCR{}
	_, _ = photoUC(o).Execute(context.Background(), actor.Actor{}, []byte("nope"), "a.txt", "")
	if o.calls != 0 {
		t.Fatal("OCR called for an invalid image")
	}
	var ae *apperr.Error
	_, err := photoUC(nil).Execute(context.Background(), actor.Actor{}, pngBytes, "a.png", "")
	if !errors.As(err, &ae) || ae.Kind != apperr.KindUnavailable {
		t.Fatalf("kind %v", err)
	}
}

func TestFitText_SRS_PRS_004(t *testing.T) {
	line := strings.Repeat("a", 99) + "\n"
	got := fitText(strings.Repeat(line, 200))
	if n := len([]rune(got)); n > parser.MaxTextLen || n < parser.MaxTextLen-100 || strings.HasSuffix(got, "\n") {
		t.Fatalf("len %d", n)
	}
	if fitText("teh 5k") != "teh 5k" {
		t.Fatal("short text changed")
	}
}
