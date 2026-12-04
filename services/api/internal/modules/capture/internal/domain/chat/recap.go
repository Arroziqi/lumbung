package chat

import (
	"fmt"
	"strings"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
)

// Recap is a week's recap figures (BR-027), from reporting (SRS-RCP-005).
type Recap struct {
	Start, End calendar.Date
	Actual     money.IDR
	Target     *money.IDR // nil: not tracked
	Over       bool
	Categories []NamedAmount
	NextTarget *money.IDR
	// PriceRises are up to 3 items whose price rose most in the week (SRS-PRC-005).
	PriceRises []NamedAmount
}

// RecapText is the weekly recap message (S-20 Weekly recap, AC-036-1, AC-036-7).
func RecapText(r Recap) string {
	var b strings.Builder
	fmt.Fprintf(&b, "📊 Rekap %s – %s", dayMonth(r.Start), dayMonth(r.End))
	switch {
	case r.Target == nil:
		fmt.Fprintf(&b, "\nTerpakai %s · target tidak dilacak (anggaran belum diatur)", Rp(r.Actual))
	case r.Over:
		fmt.Fprintf(&b, "\nTerpakai %s dari target %s (lebih %s) · Di atas target", Rp(r.Actual), Rp(*r.Target), Rp(r.Actual-*r.Target))
	default:
		fmt.Fprintf(&b, "\nTerpakai %s dari target %s (sisa %s) · Sesuai target", Rp(r.Actual), Rp(*r.Target), Rp(*r.Target-r.Actual))
	}
	if len(r.Categories) > 0 {
		parts := make([]string, 0, len(r.Categories))
		for _, c := range r.Categories {
			parts = append(parts, c.Name+" "+Rp(c.Amount))
		}
		b.WriteString("\nTerbanyak: " + strings.Join(parts, ", "))
	} else {
		b.WriteString("\nBelum ada pengeluaran minggu itu.")
	}
	if len(r.PriceRises) > 0 {
		parts := make([]string, 0, len(r.PriceRises))
		for _, p := range r.PriceRises {
			parts = append(parts, p.Name+" +"+Rp(p.Amount))
		}
		b.WriteString("\nHarga naik: " + strings.Join(parts, ", "))
	}
	if r.NextTarget != nil {
		fmt.Fprintf(&b, "\nTarget minggu ini: %s", Rp(*r.NextTarget))
	} else {
		b.WriteString("\nTarget minggu ini: tidak dilacak")
	}
	return b.String()
}

// Recap switch replies (SRS-RCP-004).
const (
	RecapOn     = "Rekap mingguan nyala: setiap Senin pukul 07.00. Kirim /rekap mati untuk mematikan."
	RecapOff    = "Rekap mingguan dimatikan. Kirim /rekap nyala untuk menyalakan lagi."
	RecapStatus = "Rekap mingguan: kirim /rekap nyala atau /rekap mati."
)
