package photo

import (
	"strings"

	"lumbung/services/api/internal/kernel/money"
)

// PaymentAmount finds the amount paid (BR-039 rule 4): the first row labelled as a
// total with an amount above 0; else the first amount above 0 in a row that is not about
// a fee, balance, cashback, discount, points or change.
func PaymentAmount(rows []string) (money.IDR, bool) {
	for _, r := range rows {
		if _, rest, ok := labelIn(r, totalLabels); ok {
			if v, ok := firstPositive(rest); ok {
				return v, true
			}
		}
	}
	for _, r := range rows {
		if isFee(r) {
			continue
		}
		if v, ok := firstPositive(r); ok {
			return v, true
		}
	}
	return 0, false
}

func firstPositive(s string) (money.IDR, bool) {
	for _, f := range amountsIn(s) {
		if f.value > 0 {
			return f.value, true
		}
	}
	return 0, false
}

// maxPayee caps the payee's length.
const maxPayee = 100

// Payee finds who was paid (BR-039 rule 6): the value of the first row labelled
// Penerima, Tujuan, Ke, Kepada, Merchant, Nama Merchant, Nama Toko or Toko; else the first
// row after the amount row with letters, no Rp amount and no date that is not a status
// or label row. "" when none.
func Payee(rows []string) string {
	for _, r := range rows {
		if _, rest, ok := labelIn(r, payeeLabels); ok && hasLetter(rest) {
			return clip(rest)
		}
	}
	seen := false
	for _, r := range rows {
		if !seen {
			seen = hasRpAmount(r) || (len(amountsIn(r)) > 0 && !isFee(r))
			continue
		}
		if !hasLetter(r) || hasRpAmount(r) || isStatus(r) {
			continue
		}
		if _, _, ok := anyLabel(r); ok {
			continue
		}
		if _, ok := dateIn(strings.ToLower(r)); ok {
			continue
		}
		return clip(r)
	}
	return ""
}

func clip(s string) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > maxPayee {
		s = strings.TrimSpace(string(r[:maxPayee]))
	}
	return s
}

// Transfer reports a transfer proof (`Transfer Berhasil`), for the default name.
func Transfer(rows []string) bool {
	for _, r := range rows {
		for _, w := range wordsOf(r) {
			if w == "transfer" {
				return true
			}
		}
	}
	return false
}
