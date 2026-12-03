package domain

import (
	"sort"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
)

// History snapshot for the entry parser (SRS-PRS-009, MVP 2). Pure: the repository
// supplies the item rows of the window newest first.

// HistoryRow is one past item.
type HistoryRow struct {
	Name       string
	Unit       string
	UnitPrice  money.IDR
	CategoryID ids.ID
	Date       calendar.Date
}

// PricePoint is the unit price of the last purchase of an item in one unit (BR-031).
type PricePoint struct {
	Unit      string
	UnitPrice money.IDR
	Date      calendar.Date
}

// ItemHistory is what the household's past purchases say about one item name.
type ItemHistory struct {
	Key        string // SuggestionKey(name)
	Name       string // the most recent spelling
	CategoryID ids.ID // the most frequent category (ties: the most recent)
	Unit       string // the most frequent unit (ties: the most recent)
	LastPrices []PricePoint
}

// BuildHistory groups rows by item name (ignoring case and repeated spaces). The result
// is sorted by key so the snapshot is deterministic.
func BuildHistory(rows []HistoryRow) []ItemHistory {
	type acc struct {
		h        ItemHistory
		catCount map[ids.ID]int
		catFirst map[ids.ID]int
		unitCnt  map[string]int
		unitFst  map[string]int
	}
	by := map[string]*acc{}
	for i, r := range rows {
		k := SuggestionKey(r.Name)
		a := by[k]
		if a == nil {
			a = &acc{h: ItemHistory{Key: k, Name: r.Name}, catCount: map[ids.ID]int{}, catFirst: map[ids.ID]int{}, unitCnt: map[string]int{}, unitFst: map[string]int{}}
			by[k] = a
		}
		a.catCount[r.CategoryID]++
		if _, ok := a.catFirst[r.CategoryID]; !ok {
			a.catFirst[r.CategoryID] = i
		}
		a.unitCnt[r.Unit]++
		if _, ok := a.unitFst[r.Unit]; !ok {
			a.unitFst[r.Unit] = i
			a.h.LastPrices = append(a.h.LastPrices, PricePoint{Unit: r.Unit, UnitPrice: r.UnitPrice, Date: r.Date})
		}
	}
	out := make([]ItemHistory, 0, len(by))
	for _, a := range by {
		bestCat, bestN, bestAt := ids.ID{}, -1, 0
		for c, n := range a.catCount {
			if n > bestN || (n == bestN && a.catFirst[c] < bestAt) {
				bestCat, bestN, bestAt = c, n, a.catFirst[c]
			}
		}
		bestUnit, un, ua := "", -1, 0
		for u, n := range a.unitCnt {
			if n > un || (n == un && a.unitFst[u] < ua) {
				bestUnit, un, ua = u, n, a.unitFst[u]
			}
		}
		a.h.CategoryID, a.h.Unit = bestCat, bestUnit
		out = append(out, a.h)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// PriceChangeOf compares a unit price with the previous purchase (BR-031 rule 2). It
// returns false when there is no change.
func PriceChangeOf(unitPrice, previous money.IDR) (money.IDR, bool) {
	d := unitPrice - previous
	return d, d != 0
}
