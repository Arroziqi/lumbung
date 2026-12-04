package chat

import (
	"strconv"
	"strings"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
)

// Formats of SRS-CHT-013: money `Rp24.000`, dates `2 Des 2026`, quantities `0,5`.

var monthShort = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

// Rp formats an amount: Rp24.000, -Rp2.000.
func Rp(v money.IDR) string {
	n := v.Int64()
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	return sign + "Rp" + b.String()
}

// Date formats a date: 2 Des 2026.
func Date(d calendar.Date) string {
	t := d.Time()
	return strconv.Itoa(t.Day()) + " " + monthShort[t.Month()-1] + " " + strconv.Itoa(t.Year())
}

// Qty formats a decimal quantity ("0.5") with a decimal comma ("0,5").
func Qty(q string) string { return strings.ReplaceAll(q, ".", ",") }
