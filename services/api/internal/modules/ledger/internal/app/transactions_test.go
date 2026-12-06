package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
)

type txs struct {
	rows      []domain.Transaction
	deleted   map[ids.ID]bool
	lastRange [2]calendar.Date
	lastLimit int
	changes   []RangePriceChange
	dup       *Summary
	dupNames  []string
}

func (s *txs) Insert(_ context.Context, t domain.Transaction) error {
	s.rows = append(s.rows, t)
	return nil
}
func (s *txs) live(hid ids.ID) []domain.Transaction {
	var out []domain.Transaction
	for _, t := range s.rows {
		if t.HouseholdID == hid && !s.deleted[t.ID] {
			out = append(out, t)
		}
	}
	return out
}
func (s *txs) List(_ context.Context, hid ids.ID, _ domain.Filter) ([]domain.Transaction, error) {
	return s.live(hid), nil
}
func (s *txs) Totals(_ context.Context, hid ids.ID, _ domain.Filter) (int, money.IDR, money.IDR, error) {
	var sum, income money.IDR
	for _, t := range s.live(hid) {
		if t.IsIncome() {
			income += t.Total
		} else {
			sum += t.Total
		}
	}
	return len(s.live(hid)), sum, income, nil
}
func (s *txs) DayTotals(context.Context, ids.ID, domain.Filter, []calendar.Date) ([]GroupTotal, error) {
	return []GroupTotal{{Key: "2026-11-30", Count: 1, Total: 1}}, nil
}
func (s *txs) MonthTotals(context.Context, ids.ID, domain.Filter, []string) ([]GroupTotal, error) {
	return []GroupTotal{{Key: "2026-11", Count: 1, Total: 1}}, nil
}
func (s *txs) Get(_ context.Context, hid, id ids.ID) (domain.Transaction, error) {
	for _, t := range s.live(hid) {
		if t.ID == id {
			return t, nil
		}
	}
	return domain.Transaction{}, ErrNotFound
}
func (s *txs) ForUpdate(ctx context.Context, hid, id ids.ID) (domain.Transaction, error) {
	return s.Get(ctx, hid, id)
}
func (s *txs) Update(_ context.Context, t domain.Transaction, expected int, _ bool) (bool, error) {
	for i, x := range s.rows {
		if x.ID == t.ID {
			if x.Version != expected {
				return false, nil
			}
			s.rows[i] = t
			return true, nil
		}
	}
	return false, nil
}
func (s *txs) ItemUses(_ context.Context, hid ids.ID, since calendar.Date) ([]domain.ItemUse, error) {
	var out []domain.ItemUse
	live := s.live(hid)
	for i := len(live) - 1; i >= 0; i-- { // newest first
		if live[i].Date.Before(since) {
			continue
		}
		for _, it := range live[i].Items {
			out = append(out, domain.ItemUse{Name: it.Name, CategoryID: live[i].CategoryID, Subtotal: it.Subtotal})
		}
	}
	return out, nil
}
func (s *txs) SpendingByDay(_ context.Context, hid ids.ID, from, to calendar.Date) ([]DaySpending, error) {
	sum := map[string]money.IDR{}
	var days []calendar.Date
	for _, t := range s.live(hid) {
		if t.Date.Before(from) || t.Date.After(to) {
			continue
		}
		if _, ok := sum[t.Date.String()]; !ok {
			days = append(days, t.Date)
		}
		sum[t.Date.String()] += t.Total
	}
	out := make([]DaySpending, 0, len(days))
	for _, d := range days {
		out = append(out, DaySpending{Date: d, Amount: sum[d.String()]})
	}
	return out, nil
}
func (s *txs) SpendingByCategory(_ context.Context, hid ids.ID, from, to calendar.Date) ([]CategorySpending, error) {
	s.lastRange = [2]calendar.Date{from, to}
	return []CategorySpending{{Category: CategoryRef{ID: hid, Name: "Makan"}, Amount: 1}}, nil
}
func (s *txs) Recent(_ context.Context, _ ids.ID, upTo calendar.Date, limit int) ([]Summary, error) {
	s.lastRange, s.lastLimit = [2]calendar.Date{upTo, upTo}, limit
	return nil, nil
}
func (s *txs) FindDuplicate(_ context.Context, _ ids.ID, day calendar.Date, total money.IDR, names []string) (Summary, error) {
	s.dupNames = names
	if s.dup == nil {
		return Summary{}, ErrNotFound
	}
	return *s.dup, nil
}

func (s *txs) PriceChanges(_ context.Context, _ ids.ID, from, to calendar.Date) ([]RangePriceChange, error) {
	s.lastRange = [2]calendar.Date{from, to}
	return s.changes, nil
}

func (s *txs) TopItems(_ context.Context, _ ids.ID, from, to calendar.Date, limit int) ([]ItemSpending, error) {
	s.lastRange, s.lastLimit = [2]calendar.Date{from, to}, limit
	return []ItemSpending{{Name: "Telur", Amount: 28_000, Times: 1}}, nil
}

// History, LastCategory and PreviousPrices mirror the SQL of the postgres adapter in memory.
func (s *txs) History(_ context.Context, hid ids.ID, since calendar.Date) ([]domain.HistoryRow, error) {
	var out []domain.HistoryRow
	live := s.live(hid)
	for i := len(live) - 1; i >= 0; i-- {
		t := live[i]
		if t.Date.Before(since) {
			continue
		}
		for _, it := range t.Items {
			out = append(out, domain.HistoryRow{Name: it.Name, Unit: it.Unit, UnitPrice: it.UnitPrice, CategoryID: t.CategoryID, Date: t.Date})
		}
	}
	return out, nil
}
func (s *txs) LastCategory(_ context.Context, hid, user ids.ID) (*ids.ID, error) {
	live := s.live(hid)
	for i := len(live) - 1; i >= 0; i-- {
		if live[i].CreatedBy == user {
			id := live[i].CategoryID
			return &id, nil
		}
	}
	return nil, nil
}
func (s *txs) LastIncomeCategory(_ context.Context, hid, user ids.ID) (*ids.ID, error) {
	live := s.live(hid)
	for i := len(live) - 1; i >= 0; i-- {
		if live[i].CreatedBy == user && live[i].IsIncome() {
			id := live[i].CategoryID
			return &id, nil
		}
	}
	return nil, nil
}
func (s *txs) IncomeTotal(_ context.Context, hid ids.ID, from, to calendar.Date) (money.IDR, error) {
	var sum money.IDR
	for _, t := range s.live(hid) {
		if t.IsIncome() && !t.Date.Before(from) && !t.Date.After(to) {
			sum += t.Total
		}
	}
	return sum, nil
}
func (s *txs) PreviousPrices(_ context.Context, hid ids.ID, itemIDs []ids.ID) (map[ids.ID]domain.PricePoint, error) {
	out := map[ids.ID]domain.PricePoint{}
	live := s.live(hid)
	for _, id := range itemIDs {
		var cur domain.Item
		var curTx domain.Transaction
		for _, t := range live {
			for _, it := range t.Items {
				if it.ID == id {
					cur, curTx = it, t
				}
			}
		}
		for _, t := range live { // insertion order = recording order
			if t.ID == curTx.ID || t.Date.After(curTx.Date) || (t.Date.Equal(curTx.Date) && !t.CreatedAt.Before(curTx.CreatedAt)) {
				continue
			}
			for _, it := range t.Items {
				if strings.EqualFold(it.Name, cur.Name) && strings.EqualFold(it.Unit, cur.Unit) {
					if p, ok := out[id]; !ok || !t.Date.Before(p.Date) {
						out[id] = domain.PricePoint{UnitPrice: it.UnitPrice, Date: t.Date}
					}
				}
			}
		}
	}
	return out, nil
}
func (s *txs) SoftDelete(_ context.Context, _, id, _ ids.ID, _ time.Time) error {
	s.deleted[id] = true
	return nil
}

type dir map[ids.ID]UserInfo

func (d dir) Users(_ context.Context, userIDs []ids.ID) (map[ids.ID]UserInfo, error) {
	out := map[ids.ID]UserInfo{}
	for _, id := range userIDs {
		out[id] = d[id]
	}
	return out, nil
}

type pub struct {
	recorded []Recorded
	changed  []Changed
	deleted  []Recorded
}

func (p *pub) TransactionChanged(_ context.Context, e Changed) error {
	p.changed = append(p.changed, e)
	return nil
}
func (p *pub) TransactionDeleted(_ context.Context, e Recorded) error {
	p.deleted = append(p.deleted, e)
	return nil
}

func (p *pub) TransactionRecorded(_ context.Context, e Recorded) error {
	p.recorded = append(p.recorded, e)
	return nil
}

func i64(v int64) *int64 { return &v }

func recordSetup(t *testing.T) (*Deps, *txs, *pub, actor.Actor, domain.Category) {
	t.Helper()
	d, s, owner, _ := setup()
	tx, p := &txs{deleted: map[ids.ID]bool{}}, &pub{}
	d.Transactions, d.Events, d.Users = tx, p, dir{owner.UserID: {FullName: "Ani Lestari"}}
	owner.Timezone, _ = time.LoadLocation("Asia/Jakarta")
	if err := (SeedDefaults{d}).Execute(context.Background(), owner.HouseholdID); err != nil {
		t.Fatal(err)
	}
	var makan domain.Category
	for _, c := range s.rows {
		if c.Name == "Makan & Minum" {
			makan = c
		}
	}
	return d, tx, p, owner, makan
}

// US-009 AC-009-1: "Teh", 10k, Makan & Minum → one item, total 10000, dated today.
func TestRecordTransaction_Quick(t *testing.T) {
	t.Parallel()
	d, tx, p, owner, makan := recordSetup(t)
	// 2026-11-30 03:00 UTC is 10:00 in Jakarta.
	v, err := RecordTransaction{d}.Execute(context.Background(), owner, RecordCmd{
		CategoryID: makan.ID.String(), Header: domain.HeaderInput{Date: "2026-11-30"},
		Items: []domain.ItemInput{{Name: "Teh", Quantity: "1", LineTotal: i64(10000)}},
	})
	if err != nil || v.Total != 10000 || len(v.Items) != 1 || v.Items[0].Unit != "pcs" || v.Category.Name != "Makan & Minum" || v.CreatedBy.FullName != "Ani Lestari" || !v.CanModify || v.Version != 1 {
		t.Fatalf("view = %+v, %v", v, err)
	}
	if len(tx.rows) != 1 || tx.rows[0].HouseholdID != owner.HouseholdID || tx.rows[0].CreatedBy != owner.UserID || tx.rows[0].Items[0].ID == (ids.ID{}) {
		t.Fatalf("stored = %+v", tx.rows)
	}
	if len(p.recorded) != 1 || p.recorded[0].Total != 10000 || p.recorded[0].Date.String() != "2026-11-30" {
		t.Fatalf("event = %+v", p.recorded)
	}
}

// AC-009-3 (date in the household timezone), AC-010-3, SRS-CAT-004, BR-001.
func TestRecordTransaction_Rules(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d, tx, _, owner, makan := recordSetup(t)
	item := []domain.ItemInput{{Name: "Teh", Quantity: "1", LineTotal: i64(10000)}}
	cases := []struct {
		name string
		cmd  RecordCmd
		code string
	}{
		{"tomorrow in Jakarta", RecordCmd{CategoryID: makan.ID.String(), Header: domain.HeaderInput{Date: "2026-12-01"}, Items: item}, "validation_failed"},
		{"no items", RecordCmd{CategoryID: makan.ID.String(), Header: domain.HeaderInput{Date: "2026-11-30"}}, "validation_failed"},
		{"no category", RecordCmd{Header: domain.HeaderInput{Date: "2026-11-30"}, Items: item}, "validation_failed"},
		{"bad category id", RecordCmd{CategoryID: "x", Header: domain.HeaderInput{Date: "2026-11-30"}, Items: item}, "validation_failed"},
		{"unknown category", RecordCmd{CategoryID: ids.New().String(), Header: domain.HeaderInput{Date: "2026-11-30"}, Items: item}, "validation_failed"},
	}
	for _, c := range cases {
		if _, err := (RecordTransaction{d}).Execute(ctx, owner, c.cmd); codeOf(err) != c.code {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	if err := (ArchiveCategory{d}).Execute(ctx, owner, makan.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := (RecordTransaction{d}).Execute(ctx, owner, RecordCmd{CategoryID: makan.ID.String(), Header: domain.HeaderInput{Date: "2026-11-30"}, Items: item}); codeOf(err) != "category_archived" {
		t.Fatalf("archived: %v", err)
	}
	// A member records too (SRS §4: create transaction ✓ for members).
	member := owner
	member.UserID, member.Role = ids.New(), actor.RoleMember
	var other domain.Category
	all, _ := ListCategories{d}.Execute(ctx, owner, false, domain.KindExpense)
	other = all[0]
	if _, err := (RecordTransaction{d}).Execute(ctx, member, RecordCmd{CategoryID: other.ID.String(), Header: domain.HeaderInput{Date: "2026-11-29"}, Items: item}); err != nil {
		t.Fatalf("member records: %v", err)
	}
	if len(tx.rows) != 1 {
		t.Fatalf("stored %d; only the member's valid one", len(tx.rows))
	}
}

func ip(v int) *int { return &v }

// US-011 (AC-011-1..3), US-012 (AC-012-1, 012-3), SRS-TRX-007..010, SRS-CAT-004.
func TestEditAndDelete(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d, tx, p, owner, makan := recordSetup(t)
	member := owner
	member.UserID, member.Role = ids.New(), actor.RoleMember
	other := member
	other.UserID = ids.New()
	d.Users = dir{owner.UserID: {FullName: "Ani"}, member.UserID: {FullName: "Budi"}, other.UserID: {FullName: "Cici"}}
	mine, err := RecordTransaction{d}.Execute(ctx, member, RecordCmd{CategoryID: makan.ID.String(), Header: domain.HeaderInput{Date: "2026-11-29"},
		Items: []domain.ItemInput{{Name: "Teh", Quantity: "1", LineTotal: i64(10000)}}})
	if err != nil {
		t.Fatal(err)
	}

	got, err := GetTransaction{d}.Execute(ctx, other, mine.ID)
	if err != nil || got.CanModify || got.CreatedBy.FullName != "Budi" {
		t.Fatalf("other member sees %+v, %v", got, err)
	}
	if _, err := (UpdateTransaction{d}).Execute(ctx, other, mine.ID, UpdateCmd{Version: ip(1), Date: sp("2026-11-28")}); codeOf(err) != "forbidden" {
		t.Fatalf("other member edits: %v (AC-011-3)", err)
	}
	if err := (DeleteTransaction{d}).Execute(ctx, other, mine.ID); codeOf(err) != "forbidden" {
		t.Fatalf("other member deletes: %v (AC-012-3)", err)
	}
	if _, err := (UpdateTransaction{d}).Execute(ctx, member, mine.ID, UpdateCmd{}); codeOf(err) != "validation_failed" {
		t.Fatalf("no version: %v", err)
	}

	// AC-011-1: change the price; total recalculated, version moves, event carries old/new.
	up, err := UpdateTransaction{d}.Execute(ctx, member, mine.ID, UpdateCmd{Version: ip(1), ItemsSet: true,
		Items: []domain.ItemInput{{Name: "Teh", Quantity: "2", UnitPrice: i64(6000)}}, DescriptionSet: true, Description: sp(" Teh sore ")})
	if err != nil || up.Total != 12000 || up.Version != 2 || *up.Description != "Teh sore" || len(p.changed) != 1 || p.changed[0].OldTotal != 10000 || p.changed[0].NewTotal != 12000 {
		t.Fatalf("update = %+v, %v, events %+v", up, err, p.changed)
	}
	// AC-011-2: a stale version.
	if _, err := (UpdateTransaction{d}).Execute(ctx, owner, mine.ID, UpdateCmd{Version: ip(1), Date: sp("2026-11-28")}); codeOf(err) != "version_conflict" {
		t.Fatalf("stale: %v", err)
	}
	// An owner may edit anyone's; keeping an archived category is fine, moving to one is not.
	if err := (ArchiveCategory{d}).Execute(ctx, owner, makan.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := (UpdateTransaction{d}).Execute(ctx, owner, mine.ID, UpdateCmd{Version: ip(2), Date: sp("2026-11-28"), CategoryID: sp(makan.ID.String())}); err != nil {
		t.Fatalf("keep archived category: %v", err)
	}
	other2, _ := CreateCategory{d}.Execute(ctx, owner, CategoryInput{Name: sp("Arisan")})
	_ = ArchiveCategory{d}.Execute(ctx, owner, other2.ID)
	if _, err := (UpdateTransaction{d}).Execute(ctx, owner, mine.ID, UpdateCmd{Version: ip(3), CategoryID: sp(other2.ID.String())}); codeOf(err) != "category_archived" {
		t.Fatalf("move to archived: %v", err)
	}
	if _, err := (UpdateTransaction{d}).Execute(ctx, owner, mine.ID, UpdateCmd{Version: ip(3), Date: sp("2026-12-01")}); codeOf(err) != "validation_failed" {
		t.Fatalf("future date: %v", err)
	}

	page, err := ListTransactions{d}.Execute(ctx, other, domain.FilterInput{})
	if err != nil || page.TotalItems != 1 || page.Total != 12000 || len(page.Items) != 1 || len(page.Days) != 1 || len(page.Months) != 1 {
		t.Fatalf("page = %+v, %v", page, err)
	}

	// AC-012-1: the owner deletes it; it is gone everywhere, the event carries the amount.
	if err := (DeleteTransaction{d}).Execute(ctx, owner, mine.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := (GetTransaction{d}).Execute(ctx, member, mine.ID); codeOf(err) != "not_found" {
		t.Fatalf("after delete: %v", err)
	}
	if err := (DeleteTransaction{d}).Execute(ctx, owner, mine.ID); codeOf(err) != "not_found" {
		t.Fatalf("delete twice: %v", err)
	}
	if len(p.deleted) != 1 || p.deleted[0].Total != 12000 || !tx.deleted[mine.ID] {
		t.Fatalf("deleted events %+v", p.deleted)
	}
	if page, _ := (ListTransactions{d}).Execute(ctx, owner, domain.FilterInput{}); page.TotalItems != 0 || len(page.Items) != 0 {
		t.Fatalf("list after delete = %+v", page)
	}
	if _, err := (ListTransactions{d}).Execute(ctx, owner, domain.FilterInput{Page: "0"}); codeOf(err) != "validation_failed" {
		t.Fatalf("bad filter: %v", err)
	}
}

// SRS-TRX-014, AC-009-5: ranking, the 180-day window, archived categories hidden.
func TestListSuggestions(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d, _, _, owner, makan := recordSetup(t)
	all, _ := ListCategories{d}.Execute(ctx, owner, false, domain.KindExpense)
	dapur := all[1]
	rec := func(cat domain.Category, date, name string, amount int64) {
		t.Helper()
		if _, err := (RecordTransaction{d}).Execute(ctx, owner, RecordCmd{CategoryID: cat.ID.String(), Header: domain.HeaderInput{Date: date},
			Items: []domain.ItemInput{{Name: name, Quantity: "1", LineTotal: i64(amount)}}}); err != nil {
			t.Fatal(err)
		}
	}
	rec(dapur, "2026-11-20", "Telur", 28000)
	rec(dapur, "2026-11-25", "Telur", 28000)
	rec(makan, "2026-11-26", "Teh", 10000)
	rec(makan, "2026-05-01", "Teh basi", 1) // outside the 180-day window
	got, err := ListSuggestions{d}.Execute(ctx, owner, "te", "")
	if err != nil || len(got.Items) != 2 || got.Items[0].Name != "Telur" || got.Items[0].Category == nil || got.Items[0].Category.Name != "Belanja Dapur" || got.Items[0].LineTotals[0] != 28000 {
		t.Fatalf("suggestions = %+v, %v", got, err)
	}
	if len(got.CommonLineTotals) != 2 || got.CommonLineTotals[0] != 28000 {
		t.Fatalf("common = %v", got.CommonLineTotals)
	}
	if err := (ArchiveCategory{d}).Execute(ctx, owner, makan.ID); err != nil {
		t.Fatal(err)
	}
	got, _ = ListSuggestions{d}.Execute(ctx, owner, "teh", "1")
	if len(got.Items) != 1 || got.Items[0].Category != nil {
		t.Fatalf("archived category must be null: %+v", got.Items)
	}
	for _, bad := range []string{"0", "11", "x"} {
		if _, err := (ListSuggestions{d}).Execute(ctx, owner, "", bad); codeOf(err) != "validation_failed" {
			t.Errorf("limit %q: %v", bad, err)
		}
	}
}

// BR-004: actual spending excludes deleted transactions and dates outside the range.
func TestSpending(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d, _, _, owner, makan := recordSetup(t)
	for _, date := range []string{"2026-11-28", "2026-11-29", "2026-11-29"} {
		if _, err := (RecordTransaction{d}).Execute(ctx, owner, RecordCmd{CategoryID: makan.ID.String(), Header: domain.HeaderInput{Date: date},
			Items: []domain.ItemInput{{Name: "Teh", Quantity: "1", LineTotal: i64(10000)}}}); err != nil {
			t.Fatal(err)
		}
	}
	sp := Spending{d}
	from, _ := calendar.ParseDate("2026-11-29")
	to, _ := calendar.ParseDate("2026-11-30")
	if got, err := sp.Actual(ctx, owner.HouseholdID, from, to); err != nil || got != 20000 {
		t.Fatalf("actual = %d, %v", got, err)
	}
	if got, _ := sp.Actual(ctx, owner.HouseholdID, to, from); got != 0 {
		t.Fatalf("from after to = %d", got)
	}
}
