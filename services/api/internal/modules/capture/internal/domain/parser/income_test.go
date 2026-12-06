package parser

import (
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
)

func incomeHistory() (IncomeHistory, ids.ID, ids.ID, ids.ID) {
	gaji, usaha, lain := ids.New(), ids.New(), ids.New()
	return IncomeHistory{Categories: []Category{{ID: gaji, Name: "Gaji"}, {ID: usaha, Name: "Usaha"}, {ID: lain, Name: "Lainnya"}}}, gaji, usaha, lain
}

func TestParseIncome_BR036(t *testing.T) {
	ref := calendar.NewDate(2026, time.December, 9)
	h, gaji, usaha, lain := incomeHistory()
	cases := []struct {
		text     string
		amount   money.IDR
		cat      ids.ID
		thousand bool
		date     calendar.Date
		desc     string
		lastUsed bool
	}{
		{"+5jt gaji", 5_000_000, gaji, false, ref, "gaji", false},               // AC-039-1
		{"+ 5jt gaji", 5_000_000, gaji, false, ref, "gaji", false},              // `+` then a space
		{"+500 arisan", 500_000, lain, true, ref, "arisan", false},              // AC-039-5
		{"+1,5jt jualan #usaha", 1_500_000, usaha, false, ref, "jualan", false}, // #tag
		{"+rp 250.000 kemarin", 250_000, lain, false, ref.AddDays(-1), "", false},
		{"+2 juta bonus kategori usaha", 2_000_000, usaha, false, ref, "bonus", false},
	}
	for _, c := range cases {
		in, ok := ParseIncome(c.text, ref, h)
		if !ok {
			t.Fatalf("%q: not income", c.text)
		}
		if in.Amount != c.amount || in.CategoryID == nil || *in.CategoryID != c.cat || in.ReadAsThousands != c.thousand ||
			!in.Date.Equal(c.date) || in.Description != c.desc || in.LastUsed != c.lastUsed || in.Blocking() {
			t.Errorf("%q: got %+v", c.text, in)
		}
	}
	for _, text := range []string{"teh 10k", "+", "+ gaji", "5jt +gaji", "+5jt\nteh 10k", "+-2000"} {
		if _, ok := ParseIncome(text, ref, h); ok {
			t.Errorf("%q: read as income", text)
		}
	}
}

func TestParseIncome_CategoryFallbacks(t *testing.T) {
	ref := calendar.NewDate(2026, time.December, 9)
	h, _, usaha, lain := incomeHistory()
	h.LastCategory = &usaha
	in, _ := ParseIncome("+300k titipan", ref, h)
	if *in.CategoryID != usaha || !in.LastUsed {
		t.Errorf("last used: %+v", in)
	}
	h.Categories[1].Archived = true // the last used one archived → Lainnya
	in, _ = ParseIncome("+300k titipan", ref, h)
	if *in.CategoryID != lain || in.LastUsed {
		t.Errorf("default: %+v", in)
	}
	in, _ = ParseIncome("+300k #sewa", ref, h)
	if in.CategoryID != nil || in.Tag != "sewa" || !in.Blocking() {
		t.Errorf("unknown tag: %+v", in)
	}
	in, _ = ParseIncome("+300k besok", ref, h)
	if !in.FutureDate || !in.Blocking() {
		t.Errorf("future: %+v", in)
	}
}

func TestLooksLikeIncome_BR036Rule2(t *testing.T) {
	yes := []string{"gaji 5jt", "Pemasukan 2.000.000", "transfer masuk 300k", "bonus 1jt", "THR 4jt"}
	no := []string{"+5jt gaji", "gaji", "teh 10k", "bonusan 10k", "beli bonus? "}
	for _, s := range yes {
		if !LooksLikeIncome(s) {
			t.Errorf("%q: want income question", s)
		}
	}
	for _, s := range no {
		if LooksLikeIncome(s) {
			t.Errorf("%q: no income question expected", s)
		}
	}
	ref := calendar.NewDate(2026, time.December, 9)
	h, gaji, _, _ := incomeHistory()
	in, ok := ParseIncomeWords("gaji 5jt", ref, h)
	if !ok || in.Amount != 5_000_000 || *in.CategoryID != gaji {
		t.Errorf("words: %+v", in)
	}
}
