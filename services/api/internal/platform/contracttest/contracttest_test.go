package contracttest

import (
	"net/http/httptest"
	"strings"
	"testing"
)

type recordingT struct {
	testing.TB
	failed bool
}

func (r *recordingT) Errorf(string, ...any) { r.failed = true }
func (r *recordingT) Fatalf(string, ...any) { r.failed = true }
func (r *recordingT) Helper()               {}

func TestCheck_RejectsResponseThatBreaksTheContract(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/me", nil)
	rec := httptest.NewRecorder()
	rec.Header().Set("Content-Type", "application/json")
	rec.WriteHeader(200)
	_, _ = rec.WriteString(`{"id":"not-a-uuid","email":"a@b.co"}`) // missing full_name, locale
	r := &recordingT{TB: t}
	if op := Check(r, req, nil, rec); op != "getMe" || !r.failed {
		t.Fatalf("op = %q, failed = %v; want getMe and a failure", op, r.failed)
	}

	ok := httptest.NewRecorder()
	ok.Header().Set("Content-Type", "application/json")
	ok.WriteHeader(200)
	_, _ = ok.WriteString(`{"id":"0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b","email":"a@b.co","full_name":"Ani","locale":"id-ID","avatar_url":null}`)
	r2 := &recordingT{TB: t}
	Check(r2, req, nil, ok)
	if r2.failed || !Covered("getMe") {
		t.Fatal("a valid response must pass and be recorded")
	}
	if !strings.Contains(req.URL.Path, "/me") {
		t.Fatal("request must not be modified")
	}
}
