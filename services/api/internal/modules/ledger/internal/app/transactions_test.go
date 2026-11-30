package app

import (
	"context"
	"testing"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
)

type txs struct{ rows []domain.Transaction }

func (s *txs) Insert(_ context.Context, t domain.Transaction) error {
	s.rows = append(s.rows, t)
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

type pub struct{ recorded []Recorded }

func (p *pub) TransactionRecorded(_ context.Context, e Recorded) error {
	p.recorded = append(p.recorded, e)
	return nil
}

func i64(v int64) *int64 { return &v }

func recordSetup(t *testing.T) (*Deps, *txs, *pub, actor.Actor, domain.Category) {
	t.Helper()
	d, s, owner, _ := setup()
	tx, p := &txs{}, &pub{}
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
	all, _ := ListCategories{d}.Execute(ctx, owner, false)
	other = all[0]
	if _, err := (RecordTransaction{d}).Execute(ctx, member, RecordCmd{CategoryID: other.ID.String(), Header: domain.HeaderInput{Date: "2026-11-29"}, Items: item}); err != nil {
		t.Fatalf("member records: %v", err)
	}
	if len(tx.rows) != 1 {
		t.Fatalf("stored %d; only the member's valid one", len(tx.rows))
	}
}
