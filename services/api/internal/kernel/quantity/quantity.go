// Package quantity is an exact decimal quantity with up to 3 decimals, stored as
// milli-units (ADR-0004). Example: 0.5 kg = 500.
package quantity

import (
	"errors"
	"strconv"
	"strings"
)

// Q is a quantity in milli-units (1 = 0.001).
type Q int64

const (
	// One is a quantity of exactly 1.
	One Q = 1000
	// Max is the largest accepted quantity (1,000,000), SRS-TRX-004.
	Max Q = 1_000_000 * 1000
)

var (
	ErrFormat      = errors.New("quantity: invalid format")
	ErrTooManyDecs = errors.New("quantity: more than 3 decimals")
	ErrNotPositive = errors.New("quantity: must be greater than 0")
	ErrTooLarge    = errors.New("quantity: must be at most 1000000")
)

// Parse reads a decimal string such as "1", "0.5" or "0.125" (dot as decimal separator,
// as in the API contract).
func Parse(s string) (Q, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ErrFormat
	}
	intPart, fracPart, hasDot := strings.Cut(s, ".")
	if intPart == "" || !digits(intPart) || (hasDot && (fracPart == "" || !digits(fracPart))) {
		return 0, ErrFormat
	}
	if len(fracPart) > 3 {
		return 0, ErrTooManyDecs
	}
	if len(intPart) > 7 {
		return 0, ErrTooLarge
	}
	ip, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil {
		return 0, ErrFormat
	}
	frac := int64(0)
	if fracPart != "" {
		f, _ := strconv.ParseInt((fracPart + "000")[:3], 10, 64)
		frac = f
	}
	q := Q(ip*1000 + frac)
	if q <= 0 {
		return 0, ErrNotPositive
	}
	if q > Max {
		return 0, ErrTooLarge
	}
	return q, nil
}

// MilliUnits returns the raw milli-unit value.
func (q Q) MilliUnits() int64 { return int64(q) }

// String returns the canonical decimal form without trailing zeros ("0.5", "1", "0.125").
func (q Q) String() string {
	ip, frac := int64(q)/1000, int64(q)%1000
	if frac == 0 {
		return strconv.FormatInt(ip, 10)
	}
	f := strings.TrimRight(strconv.FormatInt(1000+frac, 10)[1:], "0")
	return strconv.FormatInt(ip, 10) + "." + f
}

func digits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
