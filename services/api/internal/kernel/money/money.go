// Package money represents amounts as integer Indonesian rupiah (ADR-0004).
// Floating point MUST NOT be used for money anywhere in the codebase.
package money

import (
	"strconv"

	"lumbung/services/api/internal/kernel/quantity"
)

// IDR is an amount in whole rupiah.
type IDR int64

const (
	// MaxPrice is the largest unit price or line total (SRS-TRX-004).
	MaxPrice IDR = 1_000_000_000
	// MaxSubtotal is the largest item subtotal (SRS-TRX-004, OQ-14). With at most 100
	// items a transaction total stays ≤ 100 000 000 000, so every stored amount fits a
	// JavaScript number exactly (ADR-0004).
	MaxSubtotal IDR = 1_000_000_000
	// MaxBudget is the largest monthly budget (SRS-BUD-002).
	MaxBudget IDR = 1_000_000_000_000
)

// Int64 returns the raw value.
func (a IDR) Int64() int64 { return int64(a) }

// String returns the plain integer, e.g. "24000". Formatting for people is a UI concern.
func (a IDR) String() string { return strconv.FormatInt(int64(a), 10) }

// Sum adds amounts.
func Sum(amounts ...IDR) IDR {
	var s IDR
	for _, a := range amounts {
		s += a
	}
	return s
}

// MulQty returns round_half_up(q × price) for non-negative price (BR-002, unit basis).
// Limits on q (≤ 1e9 milli) and price (≤ 1e9) keep the product within int64.
func MulQty(price IDR, q quantity.Q) IDR {
	return IDR((q.MilliUnits()*int64(price) + 500) / 1000)
}

// DivQty returns round_half_up(total ÷ q) for non-negative total and q > 0
// (BR-002, total basis: informational unit price).
func DivQty(total IDR, q quantity.Q) IDR {
	qm := q.MilliUnits()
	return IDR((int64(total)*1000*2 + qm) / (2 * qm))
}
