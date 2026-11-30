package domain

import (
	"sort"
	"strings"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
)

// Entry suggestions (SRS-TRX-014, AC-009-5). Pure ranking over the items of the last
// 180 days; the repository supplies the rows newest first.
const (
	SuggestionWindowDays = 180
	DefaultSuggestions   = 5
	MaxSuggestions       = 10
	maxLineTotals        = 3
)

// SuggestionSince is the first day of the window: today − 180 days.
func SuggestionSince(today calendar.Date) calendar.Date { return today.AddDays(-SuggestionWindowDays) }

// ItemUse is one past item. Rows come newest first; their order is the recency.
type ItemUse struct {
	Name       string
	CategoryID ids.ID
	Subtotal   money.IDR
}

// Suggestion is one item name with its usual category and prices.
type Suggestion struct {
	Name       string // the most recent spelling
	TimesUsed  int
	CategoryID ids.ID // the most frequent category (ties: the most recent)
	LineTotals []money.IDR
}

// SuggestionKey groups spellings of one item: lower case, single spaces.
func SuggestionKey(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}

type counter struct {
	order []string
	count map[string]int
	first map[string]int // index of the most recent use
}

func newCounter() *counter { return &counter{count: map[string]int{}, first: map[string]int{}} }

func (c *counter) add(k string, i int) {
	if _, ok := c.count[k]; !ok {
		c.order = append(c.order, k)
		c.first[k] = i
	}
	c.count[k]++
}

// top returns up to n keys by count, ties broken by the most recent use.
func (c *counter) top(n int) []string {
	keys := append([]string(nil), c.order...)
	sort.SliceStable(keys, func(a, b int) bool {
		if c.count[keys[a]] != c.count[keys[b]] {
			return c.count[keys[a]] > c.count[keys[b]]
		}
		return c.first[keys[a]] < c.first[keys[b]]
	})
	if len(keys) > n {
		keys = keys[:n]
	}
	return keys
}

func amountKey(a money.IDR) string { return a.String() }

func topAmounts(c *counter) []money.IDR {
	out := []money.IDR{}
	for _, k := range c.top(maxLineTotals) {
		var v money.IDR
		for _, ch := range k {
			v = v*10 + money.IDR(ch-'0')
		}
		out = append(out, v)
	}
	return out
}

// Suggest ranks item names matching q (case-insensitive substring; empty q matches all):
// prefix matches first, then frequency, then recency (SRS-TRX-014). limit is 1–10.
func Suggest(rows []ItemUse, q string, limit int) []Suggestion {
	q = SuggestionKey(q)
	type agg struct {
		name    string
		times   int
		last    int
		cats    *counter
		amounts *counter
		catIDs  map[string]ids.ID
	}
	byKey := map[string]*agg{}
	var keys []string
	for i, r := range rows {
		k := SuggestionKey(r.Name)
		if k == "" || (q != "" && !strings.Contains(k, q)) {
			continue
		}
		a, ok := byKey[k]
		if !ok {
			a = &agg{name: strings.Join(strings.Fields(r.Name), " "), last: i, cats: newCounter(), amounts: newCounter(), catIDs: map[string]ids.ID{}}
			byKey[k] = a
			keys = append(keys, k)
		}
		a.times++
		ck := r.CategoryID.String()
		a.cats.add(ck, i)
		a.catIDs[ck] = r.CategoryID
		a.amounts.add(amountKey(r.Subtotal), i)
	}
	sort.SliceStable(keys, func(i, j int) bool {
		a, b := byKey[keys[i]], byKey[keys[j]]
		if q != "" {
			pa, pb := strings.HasPrefix(keys[i], q), strings.HasPrefix(keys[j], q)
			if pa != pb {
				return pa
			}
		}
		if a.times != b.times {
			return a.times > b.times
		}
		return a.last < b.last
	})
	if len(keys) > limit {
		keys = keys[:limit]
	}
	out := make([]Suggestion, 0, len(keys))
	for _, k := range keys {
		a := byKey[k]
		out = append(out, Suggestion{Name: a.name, TimesUsed: a.times, CategoryID: a.catIDs[a.cats.top(1)[0]], LineTotals: topAmounts(a.amounts)})
	}
	return out
}

// CommonLineTotals is the household's three most frequent line totals, for a new item.
func CommonLineTotals(rows []ItemUse) []money.IDR {
	c := newCounter()
	for i, r := range rows {
		c.add(amountKey(r.Subtotal), i)
	}
	return topAmounts(c)
}
