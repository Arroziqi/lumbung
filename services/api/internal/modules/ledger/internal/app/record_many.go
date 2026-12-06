package app

import (
	"context"
	"errors"
	"fmt"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
)

// MaxRecordMany bounds one RecordMany call: an import has at most 1 000 rows
// (SRS-IMP-002), so at most 1 000 transactions.
const MaxRecordMany = 1000

// RecordMany records several expenses for another module in one database transaction
// (SRS-TRX-016, SRS-TRX-017, SRS-IMP-007): every input is validated like
// RecordTransaction, all are stored or none, and one TransactionRecorded is published
// per transaction after commit. Field errors are prefixed with `transactions[i].`.
type RecordMany struct{ *Deps }

// Execute returns the new transaction IDs in input order.
func (uc RecordMany) Execute(ctx context.Context, a actor.Actor, cmds []RecordCmd) ([]ids.ID, error) {
	if len(cmds) == 0 || len(cmds) > MaxRecordMany {
		return nil, apperr.Validation(apperr.FieldError{Field: "transactions", Code: "out_of_range"})
	}
	now := uc.Clock.Now().UTC()
	day := today(a, now)
	txs := make([]domain.Transaction, len(cmds))
	var errs []apperr.FieldError
	prefix := func(i int, fs []apperr.FieldError) {
		for _, f := range fs {
			f.Field = fmt.Sprintf("transactions[%d].%s", i, f.Field)
			errs = append(errs, f)
		}
	}
	for i, cmd := range cmds {
		header, herrs := domain.ValidateHeader(cmd.Header, day)
		items, total, ierrs := domain.BuildItems(cmd.Items)
		prefix(i, append(herrs, ierrs...))
		categoryID, err := ids.Parse(cmd.CategoryID)
		if err != nil {
			code := "invalid_format"
			if cmd.CategoryID == "" {
				code = "required"
			}
			prefix(i, []apperr.FieldError{{Field: "category_id", Code: code}})
		}
		txs[i] = domain.Transaction{
			ID: ids.New(), HouseholdID: a.HouseholdID, CategoryID: categoryID, Date: header.Date,
			Description: header.Description, Notes: header.Notes, Total: total, Items: items, Version: 1,
			CreatedBy: a.UserID, UpdatedBy: a.UserID, CreatedAt: now, UpdatedAt: now,
		}
		for j := range txs[i].Items {
			txs[i].Items[j].ID = ids.New()
		}
	}
	if len(errs) > 0 {
		return nil, apperr.Validation(errs...)
	}
	err := uc.UoW.Do(ctx, func(ctx context.Context) error {
		checked := map[ids.ID]bool{}
		for i, t := range txs {
			if !checked[t.CategoryID] {
				c, err := uc.Categories.ForShare(ctx, a.HouseholdID, t.CategoryID)
				if err == nil && c.IsIncome() { // expenses need expense categories (SRS-INC-002)
					err = ErrNotFound
				}
				if errors.Is(err, ErrNotFound) { // unknown, or another household's (BR-001)
					return apperr.Validation(apperr.FieldError{Field: fmt.Sprintf("transactions[%d].category_id", i), Code: "not_found"})
				}
				if err != nil {
					return err
				}
				if c.Archived() {
					return domain.CategoryArchived()
				}
				checked[t.CategoryID] = true
			}
			if err := uc.Transactions.Insert(ctx, t); err != nil {
				return err
			}
			if err := uc.Events.TransactionRecorded(ctx, Recorded{
				HouseholdID: a.HouseholdID, TransactionID: t.ID, CategoryID: t.CategoryID, Actor: a.UserID, Date: t.Date, Total: t.Total,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]ids.ID, len(txs))
	for i, t := range txs {
		out[i] = t.ID
	}
	return out, nil
}
