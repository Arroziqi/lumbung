package chat

import (
	"fmt"
	"strconv"
	"strings"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
)

// RecordedItem is one stored item as the reply lists it.
type RecordedItem struct {
	Name      string
	Qty       string // decimal, "0.5"
	Unit      string
	Basis     string // parser.BasisUnit or parser.BasisTotal
	UnitPrice money.IDR
	Subtotal  money.IDR
	// Previous and Change describe a price change (BR-031); Change is 0 when none.
	Previous money.IDR
	Change   money.IDR
}

// NamedAmount is an item name with an amount (notes).
type NamedAmount struct {
	Name   string
	Amount money.IDR
}

// Recorded is a recorded transaction with the notes of its draft (SRS-CHT-003, S-20).
type Recorded struct {
	Items            []RecordedItem
	Total            money.IDR
	Category         string
	Date             calendar.Date
	LastUsedCategory bool          // BR-019 rule 3
	ReadAsThousands  []NamedAmount // BR-014, D2-13
	Discounts        []NamedAmount // BR-020
	Stated           *money.IDR    // a stated total that differs (SRS-DRF-005)
	// Duplicate is an expense of the same day that looks the same (BR-021).
	Duplicate *NamedAmount
}

func itemLine(it RecordedItem) string {
	one := it.Qty == "1" && (it.Unit == "" || it.Unit == "pcs")
	switch {
	case one:
		return fmt.Sprintf("%s %s", it.Name, Rp(it.Subtotal))
	case it.Basis == parser.BasisUnit:
		return fmt.Sprintf("%s %s %s × %s = %s", it.Name, Qty(it.Qty), it.Unit, Rp(it.UnitPrice), Rp(it.Subtotal))
	default:
		return fmt.Sprintf("%s %s %s %s", it.Name, Qty(it.Qty), it.Unit, Rp(it.Subtotal))
	}
}

// RecordedText is the "Tercatat" reply (S-20 Recorded, with notes, price changes and
// read-as-thousands lines).
func RecordedText(r Recorded) string { return transactionText("✅ Tercatat", r) }

// CorrectedText is the reply after a correction (S-20 Corrected, BR-025).
func CorrectedText(r Recorded) string { return transactionText("✏️ Diubah", r) }

func transactionText(head string, r Recorded) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · %d item · %s", head, len(r.Items), Rp(r.Total))
	for _, it := range r.Items {
		b.WriteString("\n" + itemLine(it))
	}
	fmt.Fprintf(&b, "\n%s · %s", r.Category, Date(r.Date))
	for _, it := range r.Items {
		switch {
		case it.Change > 0:
			fmt.Fprintf(&b, "\n📈 %s naik %s (%s → %s)", it.Name, Rp(it.Change), Rp(it.Previous), Rp(it.UnitPrice))
		case it.Change < 0:
			fmt.Fprintf(&b, "\n📉 %s turun %s (%s → %s)", it.Name, Rp(-it.Change), Rp(it.Previous), Rp(it.UnitPrice))
		}
	}
	for _, n := range r.ReadAsThousands {
		fmt.Fprintf(&b, "\nℹ️ %s dibaca %s", n.Name, Rp(n.Amount))
	}
	for _, n := range r.Discounts {
		v := n.Amount
		if v < 0 {
			v = -v
		}
		fmt.Fprintf(&b, "\nℹ️ diskon %s untuk %s", Rp(v), n.Name)
	}
	if r.Stated != nil {
		diff := *r.Stated - r.Total
		if diff < 0 {
			diff = -diff
		}
		fmt.Fprintf(&b, "\n⚠️ total tertulis %s, tercatat %s (selisih %s)", Rp(*r.Stated), Rp(r.Total), Rp(diff))
	}
	if r.Duplicate != nil {
		fmt.Fprintf(&b, "\n⚠️ Mungkin dobel dengan %s %s di tanggal yang sama — tekan Batalkan kalau dobel", r.Duplicate.Name, Rp(r.Duplicate.Amount))
	}
	if r.LastUsedCategory {
		b.WriteString("\nℹ️ kategori terakhir dipakai — balas kategori … untuk mengubah")
	}
	return b.String()
}

// Summary names a recorded transaction in one line for the "Dibatalkan" reply: up to
// three items, then "+N", then the total when there are several items.
func Summary(r Recorded) string {
	if len(r.Items) == 1 {
		return fmt.Sprintf("%s %s", r.Items[0].Name, Rp(r.Total))
	}
	names := make([]string, 0, 3)
	for i, it := range r.Items {
		if i == 3 {
			break
		}
		names = append(names, it.Name)
	}
	s := strings.Join(names, ", ")
	if len(r.Items) > 3 {
		s += " +" + strconv.Itoa(len(r.Items)-3)
	}
	return s + " · " + Rp(r.Total)
}

// Problem is one blocking issue as the bot asks about it, with its quick-fix choices
// (button labels, in the order of the issue's choices).
type Problem struct {
	Text    string
	Choices []string
}

// itemName names item i of d for an issue line.
func itemName(d parser.Draft, i int) string {
	if i < 0 || i >= len(d.Items) {
		return ""
	}
	if n := d.Items[i].Name; n != "" {
		return n
	}
	if d.Items[i].HasPrice {
		return Rp(d.Items[i].Price)
	}
	return "barang ke-" + strconv.Itoa(i+1)
}

// Describe turns a blocking issue into the question the bot asks (BR-021 in plain
// Indonesian, SRS-CHT-004). categories are the choices offered for a category issue
// without choices of its own, as (ID, name) pairs; name gives a category's name by ID.
func Describe(d parser.Draft, is parser.Issue, name func(id string) string, categories [][2]string) Problem {
	it := itemName(d, is.Item)
	switch is.Code {
	case parser.IssueMissingAmount:
		return Problem{Text: fmt.Sprintf("%s: harganya berapa? Balas mis. harga %s 15k", it, it)}
	case parser.IssueMissingName:
		return Problem{Text: fmt.Sprintf("%s: untuk barang apa? Kirim ulang dengan nama barangnya", it)}
	case parser.IssueAmbiguousAmount:
		p := Problem{Text: fmt.Sprintf("%s: harganya yang mana?", it)}
		for _, c := range is.Choices {
			v, _ := strconv.ParseInt(c, 10, 64)
			p.Choices = append(p.Choices, Rp(money.IDR(v)))
		}
		return p
	case parser.IssueAmbiguousUnit:
		return Problem{Text: fmt.Sprintf("%s %s: satuannya apa?", it, Qty(d.Items[is.Item].Qty.String())), Choices: is.Choices}
	case parser.IssueAmbiguousDiscount:
		return Problem{Text: fmt.Sprintf("diskon %s untuk barang yang mana? Kirim ulang dengan diskon tepat di bawah barangnya", Rp(abs(is.Amount)))}
	case parser.IssueFutureDate:
		return Problem{Text: "tanggalnya belum lewat. Balas mis. tanggal kemarin"}
	case parser.IssueAmbiguousDate:
		p := Problem{Text: "tanggalnya yang mana?"}
		for _, c := range is.Choices {
			if day, err := calendar.ParseDate(c); err == nil {
				p.Choices = append(p.Choices, Date(day))
			}
		}
		return p
	case parser.IssueUnknownCategory, parser.IssueMissingCategory:
		p := Problem{Text: "kategorinya apa? Pilih atau balas kategori …"}
		if is.Code == parser.IssueUnknownCategory {
			p.Text = fmt.Sprintf("kategori \"%s\" tidak ada atau lebih dari satu. Pilih atau balas kategori …", is.Text)
		}
		if len(is.Choices) > 0 {
			for _, c := range is.Choices {
				p.Choices = append(p.Choices, name(c))
			}
			return p
		}
		for _, c := range categories {
			p.Choices = append(p.Choices, c[1])
		}
		return p
	case parser.IssueOutOfRange:
		if is.Field == "date" {
			return Problem{Text: "tanggalnya terlalu lama. Balas mis. tanggal kemarin"}
		}
		return Problem{Text: fmt.Sprintf("%s: jumlahnya di luar batas (maks. Rp1.000.000.000 per barang)", it)}
	case parser.IssueUnparsedLine:
		return Problem{Text: fmt.Sprintf("baris \"%s\" tidak terbaca. Kirim ulang tanpa baris itu", is.Text)}
	case parser.IssueTooManyItems:
		return Problem{Text: "lebih dari 100 barang. Kirim dalam beberapa pesan"}
	case parser.IssueColumnsGuessed:
		return Problem{Text: "kolom tabel ditebak. Kirim ulang dengan baris judul, mis. Barang, Qty, Harga"}
	}
	return Problem{Text: "ada yang perlu dicek. Kirim ulang pesannya"}
}

// NeedsFix is the question for a draft with blocking issues (S-20 "Needs a fix").
func NeedsFix(problems []Problem) string {
	var b strings.Builder
	b.WriteString("Hampir selesai, ada yang perlu dicek:")
	for _, p := range problems {
		b.WriteString("\n• " + p.Text)
	}
	b.WriteString("\nBalas dengan perbaikannya, atau tekan Buang.")
	return b.String()
}

func abs(v money.IDR) money.IDR {
	if v < 0 {
		return -v
	}
	return v
}

// NotChanged answers a correction that would leave a blocking issue (AC-031-10): nothing
// changes, and the problems are listed with their choices.
func NotChanged(problems []Problem) string {
	var b strings.Builder
	b.WriteString("Belum diubah:")
	for _, p := range problems {
		b.WriteString("\n• " + p.Text)
		if len(p.Choices) > 0 {
			b.WriteString(" Pilihan: " + strings.Join(p.Choices, ", "))
		}
	}
	return b.String()
}

// IncomeRecorded is a recorded income as the reply shows it (BR-036, S-20).
type IncomeRecorded struct {
	Amount   money.IDR
	Category string
	Date     calendar.Date
	// Bare is the bare number read as thousands (BR-014, D2-13); 0 = none.
	Bare     money.IDR
	LastUsed bool // BR-036 rule 1: the member's last used income category
}

func incomeText(head string, r IncomeRecorded) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · %s · %s · %s", head, Rp(r.Amount), r.Category, Date(r.Date))
	if r.Bare != 0 {
		fmt.Fprintf(&b, "\nℹ️ %d dibaca %s", r.Bare.Int64(), Rp(r.Amount))
	}
	if r.LastUsed {
		b.WriteString("\nℹ️ kategori terakhir dipakai — balas kategori … untuk mengubah")
	}
	return b.String()
}

// IncomeRecordedText is the "Pemasukan tercatat" reply (AC-039-1, AC-039-5).
func IncomeRecordedText(r IncomeRecorded) string { return incomeText("✅ Pemasukan tercatat", r) }

// IncomeCorrectedText is the reply after an income correction (BR-036 rule 3).
func IncomeCorrectedText(r IncomeRecorded) string { return incomeText("✏️ Pemasukan diubah", r) }

// IncomeSummary names an income in one line for the "Dibatalkan" reply.
func IncomeSummary(r IncomeRecorded) string {
	return fmt.Sprintf("pemasukan %s · %s", Rp(r.Amount), r.Category)
}

// IncomeQuestion asks whether income words are income (BR-036 rule 2, AC-039-2).
func IncomeQuestion(text string) string { return "Ini pemasukan? " + text }

// IncomeUnknownCategory answers a #tag matching no active income category.
func IncomeUnknownCategory(tag string, names []string) string {
	s := fmt.Sprintf("Kategori pemasukan \"%s\" tidak ada.", tag)
	if len(names) > 0 {
		s += " Pilihan: " + strings.Join(names, ", ") + ". Kirim ulang mis. +5jt #" + strings.ToLower(strings.Fields(names[0])[0]) + "."
	}
	return s
}
