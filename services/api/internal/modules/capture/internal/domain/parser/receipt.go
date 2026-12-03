package parser

import (
	"regexp"
	"strings"

	"lumbung/services/api/internal/kernel/money"
)

// Footer and header phrases of BR-020, longest first so "total belanja" wins over
// "total".
var footerPhrases = [][]string{
	{"total", "belanja"}, {"grand", "total"}, {"total", "item"}, {"total", "disc"}, {"sub", "total"},
	{"jumlah", "barang"}, {"non", "tunai"}, {"terima", "kasih"}, {"harga", "jual"}, {"anda", "hemat"},
	{"subtotal"}, {"total"}, {"jumlah"}, {"tunai"}, {"cash"}, {"kembali"}, {"kembalian"}, {"ppn"}, {"dpp"},
	{"pajak"}, {"debit"}, {"kredit"}, {"qris"}, {"bayar"}, {"item"}, {"qty"}, {"tgl"},
}

// receiptPhrases make a text a receipt (receipt mode): every footer phrase except the
// plain totals a household also writes under its own lists (BR-020).
var plainTotals = map[string]bool{"total": true, "jumlah": true, "bayar": true}

var reWordSplit = regexp.MustCompile(`[^\p{L}\p{N}]+`)

func words(s string) []string {
	return strings.Fields(reWordSplit.ReplaceAllString(strings.ToLower(s), " "))
}

// footerOf returns the footer phrase a line starts with, or "".
func footerOf(line string) string {
	w := words(line)
	for _, ph := range footerPhrases {
		if len(w) < len(ph) {
			continue
		}
		match := true
		for i := range ph {
			if w[i] != ph[i] {
				match = false
				break
			}
		}
		if !match {
			continue
		}
		key := strings.Join(ph, " ")
		// "total" and "jumlah" alone must be followed by the amount (or nothing), not by
		// another word: "Total Disc." is caught above, "totalan 5k" never matches.
		if (key == "total" || key == "jumlah" || key == "item" || key == "qty") && len(w) > len(ph) && hasLetter(w[len(ph)]) && !hasDigit(w[len(ph)]) {
			if key == "item" || key == "qty" {
				return key
			}
			continue
		}
		return key
	}
	return ""
}

// statedRank orders stated-total candidates (BR-020): lower wins; 0 = never.
func statedRank(footer string) int {
	switch footer {
	case "total belanja":
		return 1
	case "grand total":
		return 2
	case "total", "bayar":
		return 3
	case "jumlah":
		return 4
	case "subtotal", "sub total":
		return 5
	}
	return 0
}

// isPriceBreak reports a footer after which a discount is receipt-level (BR-020).
func isPriceBreak(footer string) bool {
	return footer == "harga jual" || footer == "subtotal" || footer == "sub total" || footer == "total item"
}

var reDiscount = regexp.MustCompile(`(?i)^(diskon|disc|hemat|potongan|promo|voucher)\b`)

// lastAmount returns the last token of the line read as money (full or bare), raw.
func lastAmount(line string) (money.IDR, bool) {
	toks := strings.Fields(strings.NewReplacer(":", " ", "=", " ").Replace(line))
	for i := len(toks) - 1; i >= 0; i-- {
		t := strings.Trim(toks[i], "*")
		if a := amountOf(t); a.ok || a.bare {
			return a.value, true
		}
	}
	return 0, false
}

var rePaid = regexp.MustCompile(`(?i)^(?:dibayar|bayar)\s*:?\s*(\S+)$|^(\S+)\s+(?:dibayar|bayar)$`)

// paidAmount reads "79k dibayar" / "bayar 79k" as the stated total (BR-020).
func paidAmount(line string, receipt bool) (money.IDR, bool) {
	m := rePaid.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return 0, false
	}
	tok := m[1] + m[2]
	a := amountOf(tok)
	switch {
	case a.ok:
		return a.value, true
	case a.bare && receipt:
		return a.value, true
	case a.bare:
		return a.value * 1000, true
	}
	return 0, false
}

var (
	reQtyLineX = regexp.MustCompile(`(?i)^x\s*(\d+)\s+(\S+)$`)
	reQtyLineN = regexp.MustCompile(`(?i)^(\d+)\s*x\s*(\S+)$`)
)

// qtyLine reads a receipt quantity line "x3 2.900" / "3 x 2.900" (BR-020).
func qtyLine(line string) (q int64, price money.IDR, ok bool) {
	t := strings.TrimSpace(line)
	m := reQtyLineX.FindStringSubmatch(t)
	if m == nil {
		m = reQtyLineN.FindStringSubmatch(t)
	}
	if m == nil {
		return 0, 0, false
	}
	a := amountOf(m[2])
	if !a.ok && !a.bare {
		return 0, 0, false
	}
	return int64(atoi(m[1])), a.value, atoi(m[1]) > 0
}

// isTextReceipt reports receipt mode: a footer other than a plain total, or a
// date-time stamp (BR-020).
func isTextReceipt(lines []string) bool {
	for _, l := range lines {
		if f := footerOf(l); f != "" && !plainTotals[f] {
			return true
		}
		for _, d := range findDates(asciiLower(l), dummyRef) {
			if d.withTime {
				return true
			}
		}
	}
	return false
}
