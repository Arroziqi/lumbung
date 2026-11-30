// Package domain is the budget engine (docs/04-domain/budget-engine.md): segments,
// distribution and the allocation operations. Pure: actual spending comes in as a
// function, "today" as a date; no I/O, no clock, no floats.
package domain

import (
	"sort"

	"lumbung/services/api/internal/kernel/money"
)

// Distribute splits allocatable over segments by their day counts (BR-009, budget
// engine §3): floor shares, then one more rupiah to the segments with the largest
// remainders, ties broken by the earlier segment. Σ result = allocatable; when
// allocatable ≤ 0 every target is 0. days must be 1..7 per segment.
func Distribute(allocatable money.IDR, days []int) []money.IDR {
	out := make([]money.IDR, len(days))
	if len(days) == 0 || allocatable <= 0 {
		return out
	}
	total := int64(0)
	for _, d := range days {
		total += int64(d)
	}
	a := int64(allocatable)
	rem := make([]int64, len(days))
	var sum int64
	for i, d := range days {
		out[i] = money.IDR(a * int64(d) / total) // ≤ 10^12 × 7: fits int64
		rem[i] = a * int64(d) % total
		sum += int64(out[i])
	}
	order := make([]int, len(days))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(x, y int) bool { return rem[order[x]] > rem[order[y]] }) // stable keeps the earlier segment first on ties
	for i := int64(0); i < a-sum; i++ {
		out[order[i]]++
	}
	return out
}
