package ledger_test

import (
	"context"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/platform/contracttest"
)

type incomeCat struct {
	ID, Name, Kind string
	IsDefault      bool `json:"is_default"`
}

// US-038, SRS-INC-001..004 (M12.1) through HTTP and PostgreSQL: income categories, record
// on the web, edit and delete with MVP 1 rules, and income never in any spending figure.
func TestLedger_Income(t *testing.T) {
	w := newWorld(t)
	e := w.e
	ctx := context.Background()
	base := "/households/" + w.hid

	// SRS-INC-002: Gaji, Usaha, Lainnya; expense lists stay as they were
	inc := decode[struct{ Data []incomeCat }](t, e.do("GET", base+"/categories?kind=income", w.memberTok, nil)).Data
	if len(inc) != 3 || inc[0].Name != "Gaji" || inc[0].Kind != "income" || !inc[0].IsDefault || inc[2].Name != "Lainnya" {
		t.Fatalf("income categories %+v", inc)
	}
	exp := decode[struct{ Data []incomeCat }](t, e.do("GET", base+"/categories", w.memberTok, nil)).Data
	if len(exp) != 9 || exp[0].Kind != "expense" {
		t.Fatalf("expense categories %+v", exp)
	}
	all := decode[struct{ Data []incomeCat }](t, e.do("GET", base+"/categories?kind=all", w.memberTok, nil)).Data
	if len(all) != 12 {
		t.Fatalf("all categories %d", len(all))
	}
	status(t, e.do("GET", base+"/categories?kind=x", w.memberTok, nil), 422, "validation_failed")
	// AC-038-4, AC-038-5: the owner adds one; "Lainnya" may exist in both kinds
	rec := e.do("POST", base+"/categories", w.ownerTok, map[string]any{"name": "Sewa kos", "kind": "income"})
	status(t, rec, 201, "")
	sewa := decode[incomeCat](t, rec)
	if sewa.Kind != "income" {
		t.Fatalf("created %+v", sewa)
	}
	status(t, e.do("POST", base+"/categories", w.memberTok, map[string]any{"name": "Bonus", "kind": "income"}), 403, "forbidden")
	status(t, e.do("POST", base+"/categories", w.ownerTok, map[string]any{"name": "gaji", "kind": "income"}), 409, "category_name_taken")

	gaji, expenseCat := inc[0].ID, exp[0].ID
	body := func(cat string, amount int64) map[string]any {
		return map[string]any{"category_id": cat, "transaction_date": today(), "amount": amount, "description": "Gaji"}
	}
	// SRS MVP 3 §4 rows
	for _, tt := range []struct {
		who, tok string
		want     int
		code     string
	}{
		{"member records income", w.memberTok, 201, ""},
		{"owner records income", w.ownerTok, 201, ""},
		{"non-member records income", w.xTok, 404, "not_found"},
		{"anonymous records income", "", 401, "unauthenticated"},
	} {
		rec := e.do("POST", base+"/incomes", tt.tok, body(gaji, 5_000_000))
		status(t, rec, tt.want, tt.code)
		contracttest.Row(t, "POST", base+"/incomes", tt.who, rec.Code)
	}
	// AC-038-1: income with "+" semantics in the API: type income, no items, created by Budi
	rec = e.do("POST", base+"/incomes", w.memberTok, body(gaji, 7_500_000))
	status(t, rec, 201, "")
	type tx struct {
		ID          string
		Type        string
		TotalAmount int64 `json:"total_amount"`
		Items       []any
		Version     int
		Category    struct{ ID string }
		CreatedBy   struct {
			FullName string `json:"full_name"`
		} `json:"created_by"`
	}
	budi := decode[tx](t, rec)
	if budi.Type != "income" || budi.TotalAmount != 7_500_000 || len(budi.Items) != 0 || budi.CreatedBy.FullName != "Budi" || budi.Category.ID != gaji {
		t.Fatalf("income %+v", budi)
	}
	// kinds do not mix: an expense category for income, an income category for an expense
	status(t, e.do("POST", base+"/incomes", w.memberTok, body(expenseCat, 1000)), 422, "validation_failed")
	status(t, e.do("POST", base+"/transactions", w.memberTok, quick(gaji, today())), 422, "validation_failed")
	status(t, e.do("POST", base+"/incomes", w.memberTok, body(gaji, 0)), 422, "validation_failed")

	// one expense so spending is not empty
	status(t, e.do("POST", base+"/transactions", w.memberTok, quick(expenseCat, today())), 201, "")

	// AC-038-2, SRS-INC-004: income never in spending
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	day := calendar.Today(time.Now(), jkt)
	hid, _ := ids.Parse(w.hid)
	sp := e.led.Spending()
	if a, err := sp.Actual(ctx, hid, day.AddDays(-31), day); err != nil || a != 10000 {
		t.Fatalf("actual %v %v", a, err)
	}
	if byDay, _ := sp.ActualByDay(ctx, hid, day, day); len(byDay) != 1 || byDay[0].Amount != 10000 {
		t.Fatalf("by day %+v", byDay)
	}
	if byCat, _ := sp.ActualByCategory(ctx, hid, day, day); len(byCat) != 1 || byCat[0].Category.ID.String() != expenseCat {
		t.Fatalf("by category %+v", byCat)
	}
	if recent, _ := e.led.Transactions().Recent(ctx, hid, day, 20); len(recent) != 1 {
		t.Fatalf("recent lists income: %+v", recent)
	}
	if top, _ := sp.TopItems(ctx, hid, day, day, 10); len(top) != 1 || top[0].Name != "Teh" {
		t.Fatalf("top items %+v", top)
	}
	e.mu.Lock()
	events := len(e.recorded)
	e.mu.Unlock()
	if events != 1 { // only the expense; income publishes no spending event
		t.Fatalf("TransactionRecorded events %d, want 1", events)
	}

	// listTransactions: both by default, type filter, totals are spending only
	type list struct {
		Data    []tx
		Summary struct {
			TotalAmount  int64 `json:"total_amount"`
			IncomeAmount int64 `json:"income_amount"`
			Days         []struct {
				TotalAmount int64 `json:"total_amount"`
				Count       int
			}
		}
	}
	l := decode[list](t, e.do("GET", base+"/transactions", w.memberTok, nil))
	if len(l.Data) != 4 || l.Summary.TotalAmount != 10000 || l.Summary.IncomeAmount != 17_500_000 || l.Summary.Days[0].TotalAmount != 10000 || l.Summary.Days[0].Count != 4 {
		t.Fatalf("list %+v", l.Summary)
	}
	if l := decode[list](t, e.do("GET", base+"/transactions?type=income", w.memberTok, nil)); len(l.Data) != 3 || l.Summary.TotalAmount != 0 {
		t.Fatalf("income filter %+v", l)
	}
	if l := decode[list](t, e.do("GET", base+"/transactions?type=expense", w.memberTok, nil)); len(l.Data) != 1 || l.Summary.IncomeAmount != 0 {
		t.Fatalf("expense filter %+v", l)
	}
	status(t, e.do("GET", base+"/transactions?type=gift", w.memberTok, nil), 422, "validation_failed")

	// SRS-INC-003: edit and delete with MVP 1 rules; amount for income, never items
	path := base + "/transactions/" + budi.ID
	rec = e.do("PATCH", path, w.memberTok, map[string]any{"version": 1, "amount": 8_000_000, "category_id": sewa.ID})
	status(t, rec, 200, "")
	if v := decode[tx](t, rec); v.TotalAmount != 8_000_000 || v.Version != 2 || v.Category.ID != sewa.ID {
		t.Fatalf("updated %+v", v)
	}
	status(t, e.do("PATCH", path, w.memberTok, map[string]any{"version": 2, "items": []any{map[string]any{"name": "x", "quantity": "1", "line_total": 1}}}), 422, "validation_failed")
	status(t, e.do("PATCH", path, w.memberTok, map[string]any{"version": 2, "category_id": expenseCat}), 422, "validation_failed")
	expenseID := decode[list](t, e.do("GET", base+"/transactions?type=expense", w.memberTok, nil)).Data[0].ID
	status(t, e.do("PATCH", base+"/transactions/"+expenseID, w.memberTok, map[string]any{"version": 1, "amount": 5}), 422, "validation_failed")
	// AC-038-3: the owner deletes Budi's income; Budi cannot delete the owner's
	ownerIncome := decode[list](t, e.do("GET", base+"/transactions?type=income", w.ownerTok, nil)).Data
	var ownersID string
	for _, x := range ownerIncome {
		if x.CreatedBy.FullName == "Ani Lestari" {
			ownersID = x.ID
		}
	}
	status(t, e.do("DELETE", base+"/transactions/"+ownersID, w.memberTok, nil), 403, "forbidden")
	status(t, e.do("DELETE", path, w.ownerTok, nil), 204, "")
	if l := decode[list](t, e.do("GET", base+"/transactions?type=income", w.memberTok, nil)); len(l.Data) != 2 {
		t.Fatalf("after delete %d", len(l.Data))
	}
}
