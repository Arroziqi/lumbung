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
	case has("kategori bulan ini", "paling boros"):
		return AskCategories, true
	case has("minggu ini") && has("sisa", "target", "habis", "pengeluaran", "terpakai", "berapa", "budget", "anggaran"):
		return AskWeek, true
	case has("hari ini") && has("habis", "pengeluaran", "terpakai", "berapa", "keluar"):
		return AskToday, true
	case has("bulan ini") && has("sisa", "habis", "pengeluaran", "terpakai", "berapa", "budget", "anggaran"):
		return AskMonth, true
	case strings.HasSuffix(t, "?"):
		return AskUnknown, true
	}
	return "", false
}

var monthName = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// MonthName is "Desember".
func MonthName(p calendar.Period) string { return monthName[p.Month-1] }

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
	Month      calendar.Period // the month whose budget is missing, when Target is nil
}

// WeekAnswer answers week questions (AC-035-1, AC-035-8).
func WeekAnswer(w WeekFigures) string {
	head := fmt.Sprintf("Minggu ini (%s – %s): ", dayMonth(w.Start), dayMonth(w.End))
	if w.Target == nil {
		return head + fmt.Sprintf("terpakai %s. Anggaran %s belum diatur.", Rp(w.Actual), MonthName(w.Month))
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

// MonthAnswer answers the month's figures (AC-035-3).
func MonthAnswer(p calendar.Period, budget *money.IDR, actual money.IDR) string {
	head := fmt.Sprintf("%s %d: terpakai %s", MonthName(p), p.Year, Rp(actual))
	if budget == nil {
		return head + fmt.Sprintf(". Anggaran %s belum diatur.", MonthName(p))
	}
	rem := *budget - actual
	if rem < 0 {
		return head + fmt.Sprintf(" dari anggaran %s, lebih %s.", Rp(*budget), Rp(-rem))
	}
	return head + fmt.Sprintf(" dari anggaran %s, sisa %s.", Rp(*budget), Rp(rem))
}

// CategoriesAnswer lists the month's top categories (AC-035-4).
func CategoriesAnswer(p calendar.Period, rows []NamedAmount) string {
	if len(rows) == 0 {
		return "Belum ada pengeluaran bulan ini."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Kategori terbesar %s %d:", MonthName(p), p.Year)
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
