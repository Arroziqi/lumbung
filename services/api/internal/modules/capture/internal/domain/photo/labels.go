package photo

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var reNonWord = regexp.MustCompile(`[^\p{L}\p{N}]+`)

// wordsOf returns the lower-case words of s.
func wordsOf(s string) []string {
	return strings.Fields(reNonWord.ReplaceAllString(strings.ToLower(s), " "))
}

// Labels of BR-039 rule 2, as word lists; the longest is matched first.
var (
	totalLabels = [][]string{
		{"jumlah", "total"}, {"nominal", "transaksi"}, {"total", "bayar"}, {"total", "pembayaran"}, {"total", "transfer"}, {"jumlah", "transfer"},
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
		{"tanggal", "transaksi"}, {"waktu", "transaksi"}, {"metode", "transaksi"}, {"nama", "acquirer"}, {"no", "transaksi"}, {"nomor", "transaksi"},
		{"jenis", "transaksi"}, {"kode", "merchant"}, {"lokasi", "merchant"}, {"terminal", "id"},
		{"nmid"}, {"lokasi"}, {"kode"}, {"id"}, {"no", "referensi"}, {"nomor", "referensi"},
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
// OCR often loses the spaces of a label (`JumlahTotal`, `No.Referensi`), so the label's
// letters are matched ignoring spaces and punctuation; the label must then end at a word
// boundary (`Ke` is not the start of `Kecap`) or before a glued upper-case value
// (`JumlahTotalRp`, `KeWARUNG`) for a label of several words.
func labelIn(row string, set [][]string) (label string, rest string, ok bool) {
	for _, l := range set {
		if end, ok := matchLabel(row, l); ok {
			return strings.Join(l, " "), strings.TrimSpace(strings.TrimLeft(row[end:], " :;-=.,")), true
		}
	}
	return "", "", false
}

// matchLabel returns the byte offset in row just after the label l.
func matchLabel(row string, l []string) (int, bool) {
	want := []rune(strings.Join(l, ""))
	i, k := 0, 0
	for k < len(want) {
		if i >= len(row) {
			return 0, false
		}
		r, size := utf8.DecodeRuneInString(row[i:])
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if unicode.ToLower(r) != want[k] {
				return 0, false
			}
			k++
		case k == 0:
			return 0, false // a label starts the row
		}
		i += size
	}
	if i < len(row) {
		next, _ := utf8.DecodeRuneInString(row[i:])
		if unicode.IsLetter(next) && (len(l) == 1 || !unicode.IsUpper(next)) {
			return 0, false
		}
	}
	return i, true
}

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

// proofMarks are found in a transfer, QRIS or e-wallet proof, matched in the text
// without spaces (OCR loses them): BR-039 rule 3.
var proofMarks = []string{
	"berhasil", "sukses", "success", "transfer", "qris", "merchant", "referensi", "rekening",
	"penerima", "sumberdana", "nmid", "idtransaksi", "notransaksi", "buktibayar", "buktipembayaran",
	"seabank", "gopay", "shopeepay", "ovo", "linkaja", "jago", "livin", "brimo", "mybca", "bcamobile",
	"jenius", "flip", "dana",
}

// receiptMarks are found on a shop's cash register receipt (BR-039 rule 3): words of
// at least four letters are matched without spaces, short ones as whole words.
var (
	receiptMarks      = []string{"tunai", "kembali", "subtotal", "kasir", "npwp", "hargajual", "andahemat", "totalitem", "jumlahbarang"}
	receiptShortWords = map[string]bool{"ppn": true, "dpp": true, "qty": true}
)

func compact(rows []string) string {
	return reNonWord.ReplaceAllString(strings.ToLower(strings.Join(rows, " ")), "")
}

// Proof reports a transfer, QRIS or e-wallet proof.
func Proof(rows []string) bool {
	c := compact(rows)
	for _, m := range proofMarks {
		if strings.Contains(c, m) {
			return true
		}
	}
	return false
}

// CashReceipt reports a shop's cash register receipt.
func CashReceipt(rows []string) bool {
	c := compact(rows)
	for _, m := range receiptMarks {
		if strings.Contains(c, m) {
			return true
		}
	}
	for _, r := range rows {
		for _, w := range wordsOf(r) {
			if receiptShortWords[w] {
				return true
			}
		}
	}
	return false
}
