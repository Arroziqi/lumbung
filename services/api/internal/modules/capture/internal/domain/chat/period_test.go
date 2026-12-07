package chat

import (
	"testing"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
)

func span(from, to string) calendar.Period {
	a, _ := calendar.ParseDate(from)
	b, _ := calendar.ParseDate(to)
	return calendar.Period{Start: a, End: b}
}

// SRS-PER-005, BR-032 rule 2: answers name the budget period by its range.
func TestPeriodLabels_SRSPER005(t *testing.T) {
	for _, tt := range []struct {
		p    calendar.Period
		want string
	}{
		{span("2026-12-01", "2026-12-31"), "Desember 2026"},
		{span("2026-11-25", "2026-12-24"), "25 Nov – 24 Des 2026"},
		{span("2026-12-25", "2027-01-24"), "25 Des 2026 – 24 Jan 2027"},
		{span("2027-01-01", "2027-01-24"), "1–24 Jan 2027"},
	} {
		if got := PeriodLabel(tt.p); got != tt.want {
			t.Errorf("PeriodLabel(%v) = %q; want %q", tt.p, got, tt.want)
		}
	}
	p := span("2026-11-25", "2026-12-24")
	budget := money.IDR(3_000_000)
	if got := MonthAnswer(p, &budget, 1_200_000); got != "25 Nov – 24 Des 2026: terpakai Rp1.200.000 dari anggaran Rp3.000.000, sisa Rp1.800.000." {
		t.Errorf("month answer %q", got)
	}
	if got := MonthAnswer(p, nil, 5); got != "25 Nov – 24 Des 2026: terpakai Rp5. Anggaran periode ini belum diatur." {
		t.Errorf("no budget %q", got)
	}
	if got := CategoriesAnswer(p, nil); got != "Belum ada pengeluaran periode ini." {
		t.Errorf("no categories %q", got)
	}
	if got := CategoriesAnswer(p, []NamedAmount{{Name: "Makan", Amount: 10}}); got != "Kategori terbesar 25 Nov – 24 Des 2026:\n1. Makan Rp10" {
		t.Errorf("categories %q", got)
	}
	w := WeekFigures{Start: span("2026-12-21", "2026-12-27").Start, End: span("2026-12-21", "2026-12-27").End, Actual: 7, Month: p}
	if got := WeekAnswer(w); got != "Minggu ini (21 Des – 27 Des): terpakai Rp7. Anggaran periode ini belum diatur." {
		t.Errorf("week %q", got)
	}
	for q, want := range map[string]string{"sisa periode ini": AskMonth, "periode ini habis berapa?": AskMonth, "kategori periode ini": AskCategories} {
		if got, ok := ParseQuestion(q); !ok || got != want {
			t.Errorf("%q → %q; want %q", q, got, want)
		}
	}
}
