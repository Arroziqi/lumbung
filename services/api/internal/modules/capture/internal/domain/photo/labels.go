package photo

import (
	"regexp"
	"strings"
)

var reNonWord = regexp.MustCompile(`[^\p{L}\p{N}]+`)

// wordsOf returns the lower-case words of s.
func wordsOf(s string) []string {
	return strings.Fields(reNonWord.ReplaceAllString(strings.ToLower(s), " "))
}

// Labels of BR-039 rule 2, as word lists; the longest is matched first.
var (
	totalLabels = [][]string{
		{"total", "bayar"}, {"total", "pembayaran"}, {"total", "transfer"}, {"jumlah", "transfer"},
		{"total", "transaksi"}, {"nominal", "transfer"}, {"nominal"}, {"total"}, {"jumlah"}, {"amount"},
	}
	payeeLabels = [][]string{
		{"nama", "merchant"}, {"nama", "toko"}, {"nama", "penerima"}, {"rekening", "tujuan"}, {"penerima"},
		{"tujuan"}, {"kepada"}, {"ke"}, {"merchant"}, {"toko"},
	}
	feeLabels = [][]string{
		{"biaya", "admin"}, {"biaya", "transaksi"}, {"biaya", "layanan"}, {"biaya"}, {"admin"}, {"saldo"},
		{"cashback"}, {"diskon"}, {"potongan"}, {"poin"}, {"kembali"}, {"kembalian"}, {"fee"},
	}
	otherLabels = [][]string{
		{"tanggal", "transaksi"}, {"waktu", "transaksi"}, {"no", "referensi"}, {"nomor", "referensi"},
		{"no", "ref"}, {"id", "transaksi"}, {"kode", "transaksi"}, {"metode", "pembayaran"},
		{"sumber", "dana"}, {"tanggal"}, {"waktu"}, {"jam"}, {"bank"}, {"berita"}, {"catatan"},
		{"keterangan"}, {"metode"}, {"referensi"}, {"status"}, {"dari"}, {"pengirim"},
	}
	// statusWords mark a status or title row, never a payee (rule 6).
	statusWords = map[string]bool{
		"berhasil": true, "sukses": true, "success": true, "successful": true, "transaksi": true,
		"pembayaran": true, "transfer": true, "detail": true, "bukti": true, "selesai": true, "lunas": true,
		"payment": true, "receipt": true, "struk": true,
	}
	// receiptFooters are receipt rows that are not items (BR-020's footers, kept short).
	receiptFooters = map[string]bool{
		"total": true, "subtotal": true, "sub": true, "grand": true, "tunai": true, "cash": true,
		"kembali": true, "kembalian": true, "ppn": true, "dpp": true, "pajak": true, "debit": true,
		"kredit": true, "qris": true, "bayar": true, "diskon": true, "disc": true, "hemat": true,
		"jumlah": true, "harga": true, "item": true, "qty": true, "non": true, "anda": true,
	}
)

// labelIn returns the label of set that the row starts with, and the rest of the row.
func labelIn(row string, set [][]string) (label string, rest string, ok bool) {
	w := wordsOf(row)
	for _, l := range set {
		if len(w) < len(l) {
			continue
		}
		match := true
		for i := range l {
			if w[i] != l[i] {
				match = false
				break
			}
		}
		if match {
			return strings.Join(l, " "), restAfter(row, len(l)), true
		}
	}
	return "", "", false
}

// restAfter drops the first n words of row (punctuation between them included).
func restAfter(row string, n int) string {
	s := row
	for range n {
		loc := reWord.FindStringIndex(s)
		if loc == nil {
			return ""
		}
		s = s[loc[1]:]
	}
	return strings.TrimSpace(strings.TrimLeft(s, " :;-=.,"))
}

var reWord = regexp.MustCompile(`[\p{L}\p{N}]+`)

// anyLabel returns the label of any kind the row starts with.
func anyLabel(row string) (string, string, bool) {
	for _, set := range [][][]string{totalLabels, payeeLabels, feeLabels, otherLabels} {
		if l, rest, ok := labelIn(row, set); ok {
			return l, rest, true
		}
	}
	return "", "", false
}

// labelOnly reports a row that is exactly one label.
func labelOnly(row string) bool {
	_, rest, ok := anyLabel(row)
	return ok && rest == ""
}

// isFee reports a row about a fee, balance, cashback, discount, points or change.
func isFee(row string) bool {
	_, _, ok := labelIn(row, feeLabels)
	if ok {
		return true
	}
	for _, w := range wordsOf(row) {
		for _, l := range feeLabels {
			if len(l) == 1 && w == l[0] {
				return true
			}
		}
	}
	return false
}

// isStatus reports a status or title row (`Pembayaran Berhasil`).
func isStatus(row string) bool {
	for _, w := range wordsOf(row) {
		if statusWords[w] {
			return true
		}
	}
	return false
}
