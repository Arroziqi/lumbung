package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"lumbung/services/api/internal/kernel/calendar"
)

// SRS-PRS-009: the snapshot groups names ignoring case, keeps the most frequent category
// and unit (ties: the most recent) and the last price per unit (BR-031).
func TestBuildHistory_SRS_PRS_009(t *testing.T) {
	dapur, makan := uuid.New(), uuid.New()
	d := func(day int) calendar.Date { return calendar.NewDate(2026, time.November, day) }
	rows := []HistoryRow{ // newest first
		{Name: "Le Mineral", Unit: "pcs", UnitPrice: 26000, CategoryID: makan, Date: d(28)},
		{Name: "le mineral", Unit: "botol", UnitPrice: 30000, CategoryID: dapur, Date: d(20)},
		{Name: "LE MINERAL", Unit: "pcs", UnitPrice: 25000, CategoryID: dapur, Date: d(12)},
		{Name: "Teh", Unit: "pcs", UnitPrice: 10000, CategoryID: makan, Date: d(10)},
	}
	h := BuildHistory(rows)
	if len(h) != 2 || h[0].Key != "le mineral" || h[1].Key != "teh" {
		t.Fatalf("keys: %+v", h)
	}
	lm := h[0]
	if lm.Name != "Le Mineral" || lm.CategoryID != dapur || lm.Unit != "pcs" {
		t.Fatalf("le mineral: %+v", lm)
	}
	if len(lm.LastPrices) != 2 || lm.LastPrices[0] != (PricePoint{Unit: "pcs", UnitPrice: 26000, Date: d(28)}) || lm.LastPrices[1].UnitPrice != 30000 {
		t.Fatalf("last prices: %+v", lm.LastPrices)
	}
	if ch, ok := PriceChangeOf(26000, 25000); !ok || ch != 1000 {
		t.Fatal("price change")
	}
	if _, ok := PriceChangeOf(25000, 25000); ok {
		t.Fatal("no change expected")
	}
}
