package parser

import (
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
)

// SRS-IMP-009: a date cell holds exactly one date (BR-018).
func TestDateOf_SRSIMP009(t *testing.T) {
	ref := calendar.NewDate(2026, time.December, 2)
	for cell, want := range map[string]string{
		"30/11/2026":            "2026-11-30",
		" 2026-11-29 ":          "2026-11-29",
		"30 Nov":                "2026-11-30",
		"kemarin":               "2026-12-01",
		"30/11/2026 30/11/2026": "2026-11-30",
		"30/11/2026 01/12/2026": "",
		"belum tahu":            "",
		"":                      "",
	} {
		d, ok := DateOf(cell, ref)
		if (want == "") == ok || (ok && d.String() != want) {
			t.Errorf("DateOf(%q) = %v %v, want %q", cell, d, ok, want)
		}
	}
}

// BR-022 rules 2–4 through the exported mapping proposal used by the import.
func TestProposeMapping_BR022(t *testing.T) {
	m, h, g := ProposeMapping([][]string{{"Laporan belanja"}, {"Tgl", "Barang", "Harga"}, {"30/11", "teh", "5000"}})
	if h != 1 || g || m[0] != ColDate || m[1] != ColName || m[2] != ColUnitPrice {
		t.Fatalf("header: %v %d %v", m, h, g)
	}
	if _, h, g := ProposeMapping(nil); h != -1 || !g {
		t.Fatalf("empty: %d %v", h, g)
	}
}
