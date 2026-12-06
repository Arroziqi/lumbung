package bootstrap

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"lumbung/services/api/internal/platform/config"
	"lumbung/services/api/internal/platform/database/dbtest"
)

// NFR-01 (PRD §5, testing strategy §8): for a household with 10k transactions, the
// dashboard answers within p95 ≤ 300 ms and recording a transaction within p95 ≤ 200 ms,
// server side (the request goes straight to the handler, so no network is measured).
//
// Runs only with PERF=1 (`make perf`). PERF_FACTOR multiplies both limits: CI uses 2
// because shared runners vary; the strict limits are checked locally (M5.3).
const (
	perfTransactions = 10_000
	perfSamples      = 200
	perfWarmup       = 20
	dashboardP95     = 300 * time.Millisecond
	recordP95        = 200 * time.Millisecond
)

func TestPerf_NFR01(t *testing.T) {
	if os.Getenv("PERF") != "1" {
		t.Skip("set PERF=1 (make perf) to run the NFR-01 performance check")
	}
	factor := 1.0
	if f, err := strconv.ParseFloat(os.Getenv("PERF_FACTOR"), 64); err == nil && f > 0 {
		factor = f
	}
	pool := dbtest.New(t)
	app, err := New(t.Context(), config.Config{
		Env: config.EnvTest, HTTPAddr: "127.0.0.1:0", DatabaseURL: pool.Config().ConnString(),
		LogLevel: "error", ShutdownTimeout: 5 * time.Second, RequestTimeout: 10 * time.Second,
		MigrateOnStart: true,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	h := app.server.Handler
	call := func(method, path, token string, body any) *httptest.ResponseRecorder {
		var raw []byte
		if body != nil {
			raw, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, "/api/v1"+path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	must := func(rec *httptest.ResponseRecorder, want int, v any) {
		t.Helper()
		if rec.Code != want {
			t.Fatalf("status %d; want %d: %s", rec.Code, want, rec.Body.String())
		}
		if v != nil {
			if err := json.Unmarshal(rec.Body.Bytes(), v); err != nil {
				t.Fatal(err)
			}
		}
	}

	// A household as the app creates it: owner, default categories, this month's budget.
	var reg struct {
		User        struct{ ID string }
		AccessToken string `json:"access_token"`
	}
	must(call("POST", "/auth/register", "", map[string]string{"email": "perf@mail.test", "password": "rahasia123", "full_name": "Uji Performa"}), 201, &reg)
	tok := reg.AccessToken
	var hh struct{ ID string }
	must(call("POST", "/households", tok, map[string]string{"name": "Rumah Uji"}), 201, &hh)
	var cats struct{ Data []struct{ ID string } }
	must(call("GET", "/households/"+hh.ID+"/categories", tok, nil), 200, &cats)
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	today := time.Now().In(jkt)
	must(call("PUT", "/households/"+hh.ID+"/budgets/"+today.Format("2006-01"), tok, map[string]any{"amount": 6_000_000}), 201, nil)

	catIDs := make([]string, len(cats.Data))
	for i, c := range cats.Data {
		catIDs[i] = c.ID
	}
	seedTransactions(t, app, hh.ID, reg.User.ID, today, catIDs)

	// The dashboard really reads the seeded rows: this month's spending equals the database.
	var monthTotal int64
	if err := app.Pool.QueryRow(t.Context(), `SELECT coalesce(sum(total_amount), 0) FROM ledger.transactions
		WHERE household_id = $1 AND deleted_at IS NULL AND transaction_date >= date_trunc('month', $2::date) AND transaction_date <= $2::date`,
		hh.ID, today.Format(time.DateOnly)).Scan(&monthTotal); err != nil {
		t.Fatal(err)
	}
	var dash struct {
		Month struct {
			ActualAmount int64 `json:"actual_amount"`
		}
	}
	must(call("GET", "/households/"+hh.ID+"/dashboard", tok, nil), 200, &dash)
	if monthTotal == 0 || dash.Month.ActualAmount != monthTotal {
		t.Fatalf("dashboard month actual %d; database %d", dash.Month.ActualAmount, monthTotal)
	}
	var count int
	_ = app.Pool.QueryRow(t.Context(), `SELECT count(*) FROM ledger.transactions WHERE household_id = $1`, hh.ID).Scan(&count)
	if count != perfTransactions {
		t.Fatalf("household has %d transactions; want %d", count, perfTransactions)
	}

	measure := func(name string, limit time.Duration, req func(i int) *httptest.ResponseRecorder, want int) {
		t.Helper()
		for i := range perfWarmup {
			must(req(-1-i), want, nil)
		}
		d := make([]time.Duration, perfSamples)
		for i := range d {
			t0 := time.Now()
			rec := req(i)
			d[i] = time.Since(t0)
			must(rec, want, nil)
		}
		slices.Sort(d)
		p50, p95, max := d[len(d)/2], d[len(d)*95/100-1], d[len(d)-1]
		allowed := time.Duration(float64(limit) * factor)
		line := fmt.Sprintf("NFR-01 %s: p50 %v, p95 %v, max %v (limit p95 %v", name,
			p50.Round(100*time.Microsecond), p95.Round(100*time.Microsecond), max.Round(100*time.Microsecond), limit)
		if factor != 1 {
			line += fmt.Sprintf(" × %.1f = %v", factor, allowed)
		}
		t.Log(line + ")")
		if p95 > allowed {
			t.Errorf("%s p95 %v exceeds %v", name, p95, allowed)
		}
	}
	measure("dashboard", dashboardP95, func(int) *httptest.ResponseRecorder {
		return call("GET", "/households/"+hh.ID+"/dashboard", tok, nil)
	}, 200)
	// Not an NFR-01 operation: the monthly report with "Harga berubah bulan ini" (BR-031
	// rule 5 over every item) is held to the dashboard's limit so it cannot regress unseen.
	measure("monthly report", dashboardP95, func(int) *httptest.ResponseRecorder {
		return call("GET", "/households/"+hh.ID+"/reports/monthly?period="+today.Format("2006-01"), tok, nil)
	}, 200)
	measure("record transaction", recordP95, func(i int) *httptest.ResponseRecorder {
		return call("POST", "/households/"+hh.ID+"/transactions", tok, map[string]any{
			"category_id": catIDs[0], "transaction_date": today.Format(time.DateOnly),
			"items": []any{
				map[string]any{"name": "Teh", "quantity": "2", "unit_price": 5000},
				map[string]any{"name": fmt.Sprint("Barang ", i), "quantity": "1", "line_total": 12000},
			},
		})
	}, 201)
}

// seedTransactions adds 10k live transactions over the last 365 days (one to three items
// each) in one statement. Amounts are integers; totals equal the items (checked by the
// trigger).
func seedTransactions(t *testing.T, app *App, householdID, userID string, today time.Time, catIDs []string) {
	t.Helper()
	start := time.Now()
	if _, err := app.Pool.Exec(t.Context(), `
		WITH s AS (
			SELECT gen_random_uuid() AS id, g, 1 + g % 3 AS n, (5000 + (g * 7919) % 200000)::bigint AS amt
			FROM generate_series(1, $5::int) AS g
		), tx AS (
			INSERT INTO ledger.transactions (id, household_id, category_id, transaction_date, total_amount, item_count, created_by, updated_by)
			SELECT id, $1, ($4::uuid[])[1 + g % cardinality($4::uuid[])], $3::date - (g % 365), amt * n, n, $2, $2 FROM s
			RETURNING id
		)
		INSERT INTO ledger.transaction_items (id, transaction_id, household_id, position, name, quantity, price_basis, unit_price, subtotal)
		SELECT gen_random_uuid(), s.id, $1, p, (ARRAY['Beras','Telur','Teh','Ayam','Sabun','Bensin','Gula','Minyak','Sayur','Pulsa'])[1 + (g + p) % 10],
		       1, 'total', s.amt, s.amt
		FROM s CROSS JOIN LATERAL generate_series(1, s.n) AS p`,
		householdID, userID, today.Format(time.DateOnly), catIDs, perfTransactions); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, err := app.Pool.Exec(t.Context(), `ANALYZE ledger.transactions; ANALYZE ledger.transaction_items`); err != nil {
		t.Fatal(err)
	}
	t.Logf("seeded %d transactions in %v", perfTransactions, time.Since(start).Round(time.Millisecond))
}
