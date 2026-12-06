package chat

import (
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
)

func TestParseQuestion_Income_SRSCHT015(t *testing.T) {
	for _, q := range []string{"sisa uang", "Sisa uang?", "pemasukan bulan ini", "berapa pemasukan periode ini?", "sisa uang bulan ini"} {
		if got, ok := ParseQuestion(q); !ok || got != AskIncome {
			t.Errorf("%q → %q", q, got)
		}
	}
	if got, _ := ParseQuestion("sisa anggaran bulan ini"); got != AskMonth {
		t.Errorf("month question became %q", got)
	}
}

func TestSavingsAnswer_US041(t *testing.T) {
	from, to := calendar.NewDate(2026, time.December, 1), calendar.NewDate(2026, time.December, 31)
	rate := int64(740)
	s := Savings{From: from, To: to, Income: 7_500_000, Spending: 1_950_000, Net: 5_550_000, RateTenths: &rate}
	if got := SavingsAnswer(s); got != "Periode 1–31 Des: pemasukan Rp7.500.000, pengeluaran Rp1.950.000, sisa Rp5.550.000 (74,0%)" {
		t.Errorf("AC-041-2 %q", got)
	}
	if got := SavingsAnswer(Savings{From: from, To: to, Spending: 1_950_000, Net: -1_950_000}); got != "Periode 1–31 Des: belum ada pemasukan, pengeluaran Rp1.950.000, sisa —" {
		t.Errorf("AC-041-3 %q", got)
	}
	neg := int64(-327)
	if got := SavingsAnswer(Savings{From: calendar.NewDate(2026, time.November, 25), To: to.AddDays(-7), Income: 1, Net: -1, RateTenths: &neg}); got != "Periode 25 Nov – 24 Des: pemasukan Rp1, pengeluaran Rp0, sisa -Rp1 (-32,7%)" {
		t.Errorf("range %q", got)
	}
}

func TestIncomeTexts_BR036(t *testing.T) {
	d := calendar.NewDate(2026, time.December, 9)
	if got := IncomeRecordedText(IncomeRecorded{Amount: 5_000_000, Category: "Gaji", Date: d}); got != "✅ Pemasukan tercatat · Rp5.000.000 · Gaji · 9 Des 2026" {
		t.Errorf("AC-039-1 %q", got)
	}
	if got := IncomeRecordedText(IncomeRecorded{Amount: 500_000, Category: "Lainnya", Date: d, Bare: 500}); got != "✅ Pemasukan tercatat · Rp500.000 · Lainnya · 9 Des 2026\nℹ️ 500 dibaca Rp500.000" {
		t.Errorf("AC-039-5 %q", got)
	}
	if got := IncomeQuestion("gaji Rp5.000.000"); got != "Ini pemasukan? gaji Rp5.000.000" {
		t.Errorf("AC-039-2 %q", got)
	}
}
