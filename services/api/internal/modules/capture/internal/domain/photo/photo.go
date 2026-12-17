// Package photo reads the text of a photo (a shop receipt or a transfer, QRIS or
// e-wallet proof) into entry text for the parser (SRS MVP 3 BR-039, ADR-0035).
//
// Every step is a small pure function in its own file, so each context is tested and
// changed on its own:
//
//	image.go    image type by content (SRS-PHO-001)
//	amount.go   photo amounts (rule 1)
//	rows.go     joining label and value lines (rule 2)
//	labels.go   the label, status and fee words the other steps share
//	kind.go     receipt, payment or unknown (rule 3)
//	payment.go  the payment amount and the payee (rules 4 and 6)
//	date.go     the date (rule 5)
//	caption.go  the member's caption (rule 7)
//	receipt.go  receipt rows for the parser (rule 8b)
//	compose.go  the text for the parser (rule 8)
//
// The package never sees the image itself; OCR is an adapter (ADR-0035).
package photo

// Kind is what a photo shows (BR-039 rule 3).
type Kind string

const (
	KindPayment Kind = "payment" // a transfer, QRIS or e-wallet proof
	KindReceipt Kind = "receipt" // a shop receipt with item rows
	KindUnknown Kind = "unknown" // no amount found
)
