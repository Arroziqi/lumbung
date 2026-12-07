package chat

import (
	"fmt"
	"regexp"
	"strings"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
)

// Question kinds (BR-026).
const (
	AskWeek       = "week"       // sisa minggu ini, target minggu ini, minggu ini habis berapa
	AskToday      = "today"      // hari ini habis berapa, pengeluaran hari ini
	AskMonth      = "month"      // bulan ini habis berapa, sisa anggaran bulan ini
	AskCategories = "categories" // kategori bulan ini, paling boros apa
	AskRecent     = "recent"     // transaksi terakhir, catatan terakhir
	AskIncome     = "income"     // sisa uang, pemasukan bulan ini (SRS-CHT-015)
	AskUnknown    = "unknown"    // any other text ending in "?"
)

var rePunct = regexp.MustCompile(`[^\p{L}\p{N}\s]+`)

// ParseQuestion recognizes a question by keywords, ignoring case and punctuation
// (BR-026). Text with a written amount is entry text, never a question (`bakso 15k hari
// ini`). Anything else ending in "?" is an unknown question.
func ParseQuestion(text string) (string, bool) {
	t := strings.TrimSpace(text)
	if t == "" || strings.Contains(t, "\n") || hasAmount(t) {
		return "", false
	}
	w := " " + strings.Join(strings.Fields(strings.ToLower(rePunct.ReplaceAllString(t, " "))), " ") + " "
	has := func(xs ...string) bool {
		for _, x := range xs {
			if strings.Contains(w, " "+x+" ") {
				return true
			}
		}
		return false
	}
	switch {
	case has("transaksi terakhir", "catatan terakhir"):
		return AskRecent, true
	case has("sisa uang", "uang sisa", "rasio tabungan") || has("pemasukan") && has("bulan ini", "periode ini"):
		return AskIncome, true
	case has("kategori bulan ini", "kategori periode ini", "paling boros"):
		return AskCategories, true
	case has("minggu ini") && has("sisa", "target", "habis", "pengeluaran", "terpakai", "berapa", "budget", "anggaran"):
		return AskWeek, true
	case has("hari ini") && has("habis", "pengeluaran", "terpakai", "berapa", "keluar"):
		return AskToday, true
	case has("bulan ini", "periode ini") && has("sisa", "habis", "pengeluaran", "terpakai", "berapa", "budget", "anggaran"):
		return AskMonth, true
	case strings.HasSuffix(t, "?"):
		return AskUnknown, true
	}
	return "", false
}

var monthName = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// MonthName is "Desember".
func MonthName(p calendar.Period) string { return monthName[p.Start.Month()-1] }

// PeriodLabel names a budget period (BR-032 rule 2, SRS-PER-005): the month name for a
// calendar month ("Desember 2026"), otherwise its range ("25 Nov – 24 Des 2026",
// "25 Des 2026 – 24 Jan 2027").
func PeriodLabel(p calendar.Period) string {
	if p.IsMonth() {
		return fmt.Sprintf("%s %d", MonthName(p), p.Start.Year())
	}
	if p.Start.Year() != p.End.Year() {
		return fmt.Sprintf("%s %d – %s %d", dayMonth(p.Start), p.Start.Year(), dayMonth(p.End), p.End.Year())
	}
	return periodRange(p.Start, p.End) + fmt.Sprintf(" %d", p.End.Year())
}

// budgetOf is what the "Anggaran … belum diatur" line names: the month for a calendar
// month, else "periode ini".
func budgetOf(p calendar.Period) string {
	if p.IsMonth() {
		return MonthName(p)
	}
	return "periode ini"
}

// spanWord is "bulan ini" for a calendar month and "periode ini" otherwise.
func spanWord(p calendar.Period) string {
	if p.IsMonth() {
		return "bulan ini"
	}
	return "periode ini"
}

func dayMonth(d calendar.Date) string {
	t := d.Time()
	return fmt.Sprintf("%d %s", t.Day(), monthShort[t.Month()-1])
}

// WeekFigures are the current week's figures for an answer.
type WeekFigures struct {
	Start, End calendar.Date
	Target     *money.IDR
	Actual     money.IDR
	Remaining  *money.IDR
	Over       bool
	Month      calendar.Period // the budget period whose budget is missing, when Target is nil
}

// WeekAnswer answers week questions (AC-035-1, AC-035-8).
func WeekAnswer(w WeekFigures) string {
	head := fmt.Sprintf("Minggu ini (%s – %s): ", dayMonth(w.Start), dayMonth(w.End))
	if w.Target == nil {
		return head + fmt.Sprintf("terpakai %s. Anggaran %s belum diatur.", Rp(w.Actual), budgetOf(w.Month))
	}
	if w.Over {
		return head + fmt.Sprintf("target %s, terpakai %s, lebih %s · Di atas target", Rp(*w.Target), Rp(w.Actual), Rp(w.Actual-*w.Target))
	}
	rem := money.IDR(0)
	if w.Remaining != nil {
		rem = *w.Remaining
	}
	return head + fmt.Sprintf("target %s, terpakai %s, sisa %s · Sesuai rencana", Rp(*w.Target), Rp(w.Actual), Rp(rem))
}

// TodayAnswer answers today's spending (AC-035-2).
func TodayAnswer(v money.IDR) string { return "Hari ini: " + Rp(v) }

// MonthAnswer answers the budget period's figures (AC-035-3, SRS-PER-005).
func MonthAnswer(p calendar.Period, budget *money.IDR, actual money.IDR) string {
	head := fmt.Sprintf("%s: terpakai %s", PeriodLabel(p), Rp(actual))
	if budget == nil {
		return head + fmt.Sprintf(". Anggaran %s belum diatur.", budgetOf(p))
	}
	rem := *budget - actual
	if rem < 0 {
		return head + fmt.Sprintf(" dari anggaran %s, lebih %s.", Rp(*budget), Rp(-rem))
	}
	return head + fmt.Sprintf(" dari anggaran %s, sisa %s.", Rp(*budget), Rp(rem))
}

// CategoriesAnswer lists the budget period's top categories (AC-035-4, SRS-PER-005).
func CategoriesAnswer(p calendar.Period, rows []NamedAmount) string {
	if len(rows) == 0 {
		return "Belum ada pengeluaran " + spanWord(p) + "."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Kategori terbesar %s:", PeriodLabel(p))
	for i, r := range rows {
		fmt.Fprintf(&b, "\n%d. %s %s", i+1, r.Name, Rp(r.Amount))
	}
	return b.String()
}

// RecentRow is one transaction of the recent answer.
type RecentRow struct {
	Date  calendar.Date
	Title string
	Total money.IDR
	By    string
}

// RecentAnswer lists the latest transactions with who recorded them (AC-035-5).
func RecentAnswer(rows []RecentRow) string {
	if len(rows) == 0 {
		return "Belum ada transaksi."
	}
	var b strings.Builder
	b.WriteString("Transaksi terakhir:")
	for _, r := range rows {
		fmt.Fprintf(&b, "\n• %s · %s · %s · %s", dayMonth(r.Date), r.Title, Rp(r.Total), r.By)
	}
	return b.String()
}

// UnknownQuestion answers a question the bot cannot answer (AC-035-7, S-20).
const UnknownQuestion = "Belum bisa jawab itu. Coba: sisa minggu ini, hari ini habis berapa, teh 10k. Ketik /bantuan untuk contoh lain."

// Savings are a period's income figures for the `sisa uang` answer (SRS-INC-006).
type Savings struct {
	From, To         calendar.Date
	Income, Spending money.IDR
	Net              money.IDR
	RateTenths       *int64 // nil when there is no income
}

// periodRange is "1–31 Des" (same month) or "25 Nov – 24 Des".
func periodRange(from, to calendar.Date) string {
	if from.Time().Month() == to.Time().Month() && from.Time().Year() == to.Time().Year() {
		return fmt.Sprintf("%d–%s", from.Time().Day(), dayMonth(to))
	}
	return dayMonth(from) + " – " + dayMonth(to)
}

// Percent formats tenths of a percent: 740 → "74,0%".
func Percent(tenths int64) string {
	sign := ""
	if tenths < 0 {
		sign, tenths = "-", -tenths
	}
	return fmt.Sprintf("%s%d,%d%%", sign, tenths/10, tenths%10)
}

// SavingsAnswer answers `sisa uang` / `pemasukan bulan ini` (AC-041-2, AC-041-3).
func SavingsAnswer(s Savings) string {
	head := "Periode " + periodRange(s.From, s.To) + ": "
	if s.Income == 0 || s.RateTenths == nil {
		return head + fmt.Sprintf("belum ada pemasukan, pengeluaran %s, sisa —", Rp(s.Spending))
	}
	return head + fmt.Sprintf("pemasukan %s, pengeluaran %s, sisa %s (%s)", Rp(s.Income), Rp(s.Spending), Rp(s.Net), Percent(*s.RateTenths))
}
