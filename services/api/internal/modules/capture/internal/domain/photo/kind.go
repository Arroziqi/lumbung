package photo

// KindOf tells a receipt from a payment proof (BR-039 rule 3). A proof (transfer, QRIS
// or e-wallet words) that is not a cash register receipt is a payment: one entry for its
// total, whatever other numbers it shows. Otherwise a receipt has at least two item
// rows, and anything else with an amount is a payment.
func KindOf(rows []string) Kind {
	_, hasAmount := PaymentAmount(rows)
	switch {
	case Proof(rows) && !CashReceipt(rows):
	case ItemRows(rows) >= 2:
		return KindReceipt
	}
	if hasAmount {
		return KindPayment
	}
	return KindUnknown
}

// ItemRows counts the rows that look like receipt items: letters, then a price at the
// end; not a label, receipt footer, fee or status row.
func ItemRows(rows []string) int {
	n := 0
	for _, r := range rows {
		if isItemRow(r) {
			n++
		}
	}
	return n
}

func isItemRow(row string) bool {
	if _, ok := endAmount(row); !ok || !hasLetter(row) {
		return false
	}
	if _, _, ok := anyLabel(row); ok {
		return false
	}
	if w := wordsOf(row); len(w) > 0 && receiptFooters[w[0]] {
		return false
	}
	return !isFee(row) && !isStatus(row)
}
