package ocr

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"lumbung/services/api/internal/modules/capture/internal/app"
)

var png = []byte("\x89PNG\r\n\x1a\nimage-bytes")

// The ocr-struk contract (its docs/ocr-spec.md §4.2) as the client relies on it.
func TestClient_Contract(t *testing.T) {
	var gotName, gotType, gotPath string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		f, h, err := r.FormFile("file")
		if err != nil {
			t.Errorf("form: %v", err)
			return
		}
		gotName, gotType = h.Filename, h.Header.Get("Content-Type")
		gotBody, _ = io.ReadAll(f)
		_, _ = w.Write([]byte(`{"text":"TOTAL Rp 100.000\nBERHASIL","lines":[{"text":"TOTAL Rp 100.000","score":0.99}],"processing_ms":215}`))
	}))
	defer srv.Close()
	text, err := New(srv.URL+"/").Read(context.Background(), png, `C:\fotos\bukti qris.jpeg`)
	if err != nil || text != "TOTAL Rp 100.000\nBERHASIL" {
		t.Fatalf("%q %v", text, err)
	}
	if gotPath != "/api/v1/ocr" || gotName != "bukti qris.png" || gotType != "image/png" || string(gotBody) != string(png) {
		t.Fatalf("path %q name %q type %q body %q", gotPath, gotName, gotType, gotBody)
	}
}

func TestClient_Errors_SRS_PHO_004(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{"unsupported", 400, `{"detail":"Unsupported or empty image file."}`, app.ErrImageUnreadable},
		{"undecodable", 422, `{"detail":"Unable to decode image content."}`, app.ErrImageUnreadable},
		{"too large", 413, `{"detail":"File size exceeds maximum allowed limit."}`, app.ErrOCRUnavailable},
		{"engine failed", 500, `{"detail":"OCR processing failed."}`, app.ErrOCRUnavailable},
		{"not json", 200, `<html>`, app.ErrOCRUnavailable},
		{"no text field", 200, `{"lines":[]}`, app.ErrOCRUnavailable},
	}
	for _, c := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(c.status)
			_, _ = w.Write([]byte(c.body))
		}))
		_, err := New(srv.URL).Read(context.Background(), png, "a.png")
		srv.Close()
		if !errors.Is(err, c.want) {
			t.Errorf("%s: %v; want %v", c.name, err, c.want)
		}
	}
	// empty text is a valid answer (nothing read)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"text":"","lines":[],"processing_ms":140}`))
	}))
	defer srv.Close()
	if text, err := New(srv.URL).Read(context.Background(), png, "a.png"); err != nil || text != "" {
		t.Fatalf("%q %v", text, err)
	}
}

func TestClient_DownAndTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	url := srv.URL
	srv.Close()
	if _, err := New(url).Read(context.Background(), png, "a.png"); !errors.Is(err, app.ErrOCRUnavailable) {
		t.Fatalf("down: %v", err)
	}
	slow := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(300 * time.Millisecond):
		}
	}))
	defer slow.Close()
	c := New(slow.URL)
	c.http.Timeout = 50 * time.Millisecond
	if _, err := c.Read(context.Background(), png, "a.png"); !errors.Is(err, app.ErrOCRUnavailable) {
		t.Fatalf("timeout: %v", err)
	}
}
