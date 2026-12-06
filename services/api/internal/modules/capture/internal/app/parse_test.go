package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
)

type fakeHistory struct {
	since calendar.Date
	err   error
	dup   *parser.DuplicateRef
	asked []string
}

func (f *fakeHistory) Duplicate(_ context.Context, _ ids.ID, _ calendar.Date, _ money.IDR, names []string) (*parser.DuplicateRef, error) {
	f.asked = names
	return f.dup, nil
}

func (f *fakeHistory) Snapshot(_ context.Context, _, _ ids.ID, since calendar.Date) (parser.History, error) {
	f.since = since
	return parser.History{}, f.err
}

type clockAt time.Time

func (c clockAt) Now() time.Time { return time.Time(c) }

func TestParseEntry_SRS_PRS_004_AndWindow(t *testing.T) {
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	a := actor.Actor{UserID: ids.New(), HouseholdID: ids.New(), Timezone: jkt}
	h := &fakeHistory{}
	// 2026-12-01 18:00 UTC is already 2 Dec in Jakarta
	uc := ParseEntry{History: h, Clock: clockAt(time.Date(2026, time.December, 1, 18, 0, 0, 0, time.UTC))}
	ds, err := uc.Execute(context.Background(), a, "teh 10k")
	if err != nil || len(ds) != 1 || ds[0].Date.String() != "2026-12-02" {
		t.Fatalf("drafts %+v err %v", ds, err)
	}
	if h.since.String() != "2026-06-05" { // today − 180 days
		t.Fatalf("since %s", h.since)
	}
	blank := strings.Join([]string{" ", "\n", "\t"}, "")
	cases := []struct{ text, code string }{{"", "required"}, {blank, "required"}, {strings.Repeat("é", 8001), "too_long"}}
	for _, c := range cases {
		text, code := c.text, c.code
		_, err := uc.Execute(context.Background(), a, text)
		var ae *apperr.Error
		if !errors.As(err, &ae) || len(ae.Fields) != 1 || ae.Fields[0].Code != code {
			t.Errorf("%q: %v; want %s", text[:min(len(text), 5)], err, code)
		}
	}
	if _, err := uc.Execute(context.Background(), a, strings.Repeat("é", 8000)); err != nil {
		t.Errorf("8000 characters: %v", err)
	}
	h.err = errors.New("db down")
	if _, err := uc.Execute(context.Background(), a, "teh 10k"); err == nil {
		t.Error("history error not returned")
	}
}

// BR-021 possible_duplicate (AC-026-9): a warning pointing to the same expense that day;
// nothing is blocked.
func TestParseEntry_PossibleDuplicate_BR021(t *testing.T) {
	a := actor.Actor{UserID: ids.New(), HouseholdID: ids.New()}
	h := &fakeHistory{}
	uc := ParseEntry{History: h, Clock: clockAt(time.Date(2026, time.December, 2, 5, 0, 0, 0, time.UTC))}
	ds, err := uc.Execute(context.Background(), a, "teh 10k")
	if err != nil || len(ds[0].Warnings) != 0 || strings.Join(h.asked, ",") != "teh" {
		t.Fatalf("no duplicate: %+v %v asked %v", ds, err, h.asked)
	}
	h.dup = &parser.DuplicateRef{ID: ids.New(), Title: "Teh", Total: 10000}
	ds, _ = uc.Execute(context.Background(), a, "teh 10k")
	if w := ds[0].Warnings; len(w) != 1 || w[0].Code != parser.WarningPossibleDuplicate || w[0].Duplicate.Title != "Teh" {
		t.Fatalf("duplicate: %+v", ds[0])
	}
	h.asked = nil
	if ds, _ := uc.Execute(context.Background(), a, "gula"); len(ds[0].Warnings) != 0 || h.asked != nil {
		t.Fatalf("no total: no lookup %+v", ds[0])
	}
}

func (f *fakeHistory) Income(context.Context, ids.ID, ids.ID) (parser.IncomeHistory, error) {
	return parser.IncomeHistory{}, nil
}
