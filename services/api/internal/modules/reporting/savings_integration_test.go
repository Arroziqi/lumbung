package reporting_test

import (
	"testing"
)

type savings struct {
	Income   int64    `json:"income_amount"`
	Spending int64    `json:"spending_amount"`
	Net      int64    `json:"net_amount"`
	Rate     *float64 `json:"savings_rate_percent"`
}

func (w world) savings(t *testing.T, token, query string) savings {
	t.Helper()
	rec := w.e.req("GET", "/households/"+w.hid+"/dashboard"+query, token, nil, true)
	status(t, rec, 200, "")
	return decode[struct{ Savings savings }](t, rec).Savings
}

// US-041 AC-041-1, AC-041-3 (SRS-INC-006): income, spending, net and savings rate of
// the period to as_of; income never counts as spending (SRS-INC-004).
func TestDashboard_Savings_US041(t *testing.T) {
	w := newWorld(t)
	w.e.clock.day("2026-12-09")
	inc := decode[struct{ Data []struct{ ID, Name string } }](t, w.e.req("GET", "/households/"+w.hid+"/categories?kind=income", w.owner, nil, false)).Data
	cat := map[string]string{}
	for _, c := range inc {
		cat[c.Name] = c.ID
	}
	income := func(date string, amount int64) string {
		t.Helper()
		rec := w.e.req("POST", "/households/"+w.hid+"/incomes", w.member, map[string]any{"category_id": cat["Gaji"], "transaction_date": date, "amount": amount}, false)
		status(t, rec, 201, "")
		return decode[struct{ ID string }](t, rec).ID
	}
	w.spend(t, "Makan & Minum", "2026-12-02", "beras", 1_200_000, "")
	w.spend(t, "Makan & Minum", "2026-12-08", "minyak", 750_000, "")
	w.spend(t, "Makan & Minum", "2026-11-30", "teh", 99_000, "") // another period

	// AC-041-3: no income this period → rate null (the web shows sisa "—")
	s := w.savings(t, w.member, "")
	if s.Income != 0 || s.Spending != 1_950_000 || s.Net != -1_950_000 || s.Rate != nil {
		t.Fatalf("no income %+v", s)
	}

	// AC-041-1: Rp7.500.000 in, Rp1.950.000 out → sisa Rp5.550.000, 74,0%
	income("2026-12-01", 5_000_000)
	income("2026-12-05", 2_500_000)
	income("2026-11-28", 9_000_000) // November: not this period
	s = w.savings(t, w.owner, "")
	if s.Income != 7_500_000 || s.Spending != 1_950_000 || s.Net != 5_550_000 || s.Rate == nil || *s.Rate != 74.0 {
		t.Fatalf("AC-041-1 %+v", s)
	}
	if d := w.dashboard(t, w.member, ""); d.Month.ActualAmount != 1_950_000 {
		t.Fatalf("income counted as spending: %d", d.Month.ActualAmount)
	}

	// as of an earlier date: only what is dated up to it
	s = w.savings(t, w.member, "?date=2026-12-03")
	if s.Income != 5_000_000 || s.Spending != 1_200_000 || s.Net != 3_800_000 || s.Rate == nil || *s.Rate != 76.0 {
		t.Fatalf("as of 3 Dec %+v", s)
	}

	// spending above income: a negative net and rate
	w.spend(t, "Makan & Minum", "2026-12-09", "kulkas", 8_000_000, "")
	s = w.savings(t, w.member, "")
	if s.Net != -2_450_000 || s.Rate == nil || *s.Rate != -32.7 {
		t.Fatalf("negative %+v", s)
	}
}
