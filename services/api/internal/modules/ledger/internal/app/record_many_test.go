package app

import (
	"context"
	"strings"
	"testing"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
)

// SRS-TRX-017: several transactions, every rule of RecordTransaction, one event each.
func TestRecordMany_SRSTRX017(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d, tx, p, owner, makan := recordSetup(t)
	unit := "kg"
	cmds := []RecordCmd{
		{CategoryID: makan.ID.String(), Header: domain.HeaderInput{Date: "2026-11-29"}, Items: []domain.ItemInput{{Name: "Teh", Quantity: "1", LineTotal: i64(10000)}}},
		{CategoryID: makan.ID.String(), Header: domain.HeaderInput{Date: "2026-11-30", Description: sp("Toko Ani")}, Items: []domain.ItemInput{
			{Name: "Beras", Quantity: "5", Unit: &unit, UnitPrice: i64(15000)}, {Name: "Telur", Quantity: "1.5", Unit: &unit, LineTotal: i64(42000)},
		}},
	}
	got, err := RecordMany{d}.Execute(ctx, owner, cmds)
	if err != nil || len(got) != 2 || len(tx.rows) != 2 || tx.rows[1].Total != 117000 || got[1] != tx.rows[1].ID {
		t.Fatalf("ids %v err %v rows %+v", got, err, tx.rows)
	}
	if len(p.recorded) != 2 || p.recorded[0].TransactionID != got[0] || p.recorded[1].Total != 117000 || p.recorded[1].Actor != owner.UserID {
		t.Fatalf("events %+v", p.recorded)
	}

	// any invalid input → nothing stored, errors name the transaction
	bad := append([]RecordCmd{}, cmds...)
	bad = append(bad, RecordCmd{CategoryID: makan.ID.String(), Header: domain.HeaderInput{Date: "2026-12-01"}}, RecordCmd{Header: domain.HeaderInput{Date: "2026-11-30"}, Items: cmds[0].Items}, RecordCmd{CategoryID: "x", Header: domain.HeaderInput{Date: "2026-11-30"}, Items: cmds[0].Items})
	_, err = RecordMany{d}.Execute(ctx, owner, bad)
	e, ok := apperr.As(err)
	if !ok || e.Code != "validation_failed" || len(tx.rows) != 2 {
		t.Fatalf("invalid: %v, rows %d", err, len(tx.rows))
	}
	var fields []string
	for _, f := range e.Fields {
		fields = append(fields, f.Field+":"+f.Code)
	}
	j := strings.Join(fields, " ")
	for _, want := range []string{"transactions[2].transaction_date:date_in_future", "transactions[2].items", "transactions[3].category_id:required", "transactions[4].category_id:invalid_format"} {
		if !strings.Contains(j, want) {
			t.Errorf("missing %s in %s", want, j)
		}
	}
	for _, c := range [][]RecordCmd{nil, make([]RecordCmd, MaxRecordMany+1)} {
		if _, err := (RecordMany{d}).Execute(ctx, owner, c); codeOf(err) != "validation_failed" {
			t.Errorf("%d inputs: %v", len(c), err)
		}
	}
	unknown := []RecordCmd{{CategoryID: ids.New().String(), Header: domain.HeaderInput{Date: "2026-11-30"}, Items: cmds[0].Items}}
	if _, err := (RecordMany{d}).Execute(ctx, owner, unknown); err == nil || !strings.Contains(err.Error(), "validation") {
		t.Fatalf("unknown category: %v", err)
	}
	if err := (ArchiveCategory{d}).Execute(ctx, owner, makan.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := (RecordMany{d}).Execute(ctx, owner, cmds[:1]); codeOf(err) != "category_archived" {
		t.Fatalf("archived: %v", err)
	}
}
