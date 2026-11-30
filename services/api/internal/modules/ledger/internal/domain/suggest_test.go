package domain

import (
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
)

// SRS-TRX-014, AC-009-5.
func TestSuggest(t *testing.T) {
	t.Parallel()
	dapur, makan := ids.New(), ids.New()
	// Newest first.
	rows := []ItemUse{
		{"Teh", makan, 10000},
		{"telur", dapur, 28000},
		{"Teh  celup", dapur, 15000},
		{"TELUR", dapur, 28000},
		{"Pertalite", makan, 50000},
		{"Telur", makan, 30000},
		{"Teh", makan, 10000},
		{"Teh", makan, 12000},
		{"Kentang", dapur, 20000},
	}
	got := Suggest(rows, "te", 5)
	names := []string{}
	for _, s := range got {
		names = append(names, s.Name)
	}
	// Prefix matches first (by frequency, then recency); "Pertalite" contains "te" but does
	// not start with it, so it follows. "Kentang" does not contain "te".
	want := []string{"Teh", "telur", "Teh celup", "Pertalite"}
	if len(names) != len(want) {
		t.Fatalf("names = %v; want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("names = %v; want %v", names, want)
		}
	}
	telur := got[1]
	if telur.TimesUsed != 3 || telur.CategoryID != dapur || len(telur.LineTotals) != 2 || telur.LineTotals[0] != 28000 || telur.LineTotals[1] != 30000 {
		t.Fatalf("telur = %+v (most frequent category and Rp28.000 first)", telur)
	}
	teh := got[0]
	if teh.TimesUsed != 3 || teh.LineTotals[0] != 10000 || teh.LineTotals[1] != 12000 {
		t.Fatalf("teh = %+v", teh)
	}
	if len(Suggest(rows, "", 2)) != 2 || Suggest(rows, "", 10)[0].Name != "Teh" {
		t.Fatal("empty q: most frequent overall, limited")
	}
	if len(Suggest(rows, "xyz", 5)) != 0 || len(Suggest(nil, "te", 5)) != 0 {
		t.Fatal("no match")
	}
	// Ties in category count: the most recent wins.
	tie := Suggest([]ItemUse{{"Susu", makan, 1}, {"Susu", dapur, 1}}, "susu", 5)
	if tie[0].CategoryID != makan {
		t.Fatal("category tie → most recent")
	}
}

func TestCommonLineTotalsAndWindow(t *testing.T) {
	t.Parallel()
	c := ids.New()
	rows := []ItemUse{{"a", c, 5000}, {"b", c, 10000}, {"c", c, 10000}, {"d", c, 20000}, {"e", c, 5000}, {"f", c, 7000}}
	got := CommonLineTotals(rows)
	if len(got) != 3 || got[0] != 5000 || got[1] != 10000 || got[2] != 20000 {
		t.Fatalf("common = %v", got)
	}
	if len(CommonLineTotals(nil)) != 0 {
		t.Fatal("empty")
	}
	if got := SuggestionSince(calendar.NewDate(2026, time.November, 30)); got.String() != "2026-06-03" {
		t.Fatalf("since = %s", got)
	}
	_ = money.IDR(0)
}
