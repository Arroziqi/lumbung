package app

import (
	"context"
	"errors"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
)

// IncomeCmd records income (SRS-INC-001).
type IncomeCmd struct {
	CategoryID string
	Header     domain.HeaderInput
	Amount     int64
	Source     string // "" or "web"; "telegram" for chat (M12.2)
}

// RecordIncome records income: any member, an active income category of the household,
// no items, never a spending event (SRS-INC-001, 002, 004).
type RecordIncome struct{ *Deps }

// Execute validates and stores the income.
func (uc RecordIncome) Execute(ctx context.Context, a actor.Actor, cmd IncomeCmd) (TransactionView, error) {
	now := uc.Clock.Now().UTC()
	header, errs := domain.ValidateHeader(cmd.Header, today(a, now))
	if cmd.Amount < 1 || cmd.Amount > domain.MaxIncome {
		errs = append(errs, apperr.FieldError{Field: "amount", Code: "out_of_range"})
	}
	categoryID, err := ids.Parse(cmd.CategoryID)
	if err != nil {
		code := "invalid_format"
		if cmd.CategoryID == "" {
			code = "required"
		}
		errs = append([]apperr.FieldError{{Field: "category_id", Code: code}}, errs...)
	}
	if len(errs) > 0 {
		return TransactionView{}, apperr.Validation(errs...)
	}
	t := domain.Transaction{
		ID: ids.New(), HouseholdID: a.HouseholdID, CategoryID: categoryID, Date: header.Date,
		Description: header.Description, Notes: header.Notes, Total: money.IDR(cmd.Amount), Version: 1,
		CreatedBy: a.UserID, UpdatedBy: a.UserID, CreatedAt: now, UpdatedAt: now, Source: cmd.Source, Type: domain.TypeIncome,
	}
	var category domain.Category
	err = uc.UoW.Do(ctx, func(ctx context.Context) error {
		var err error
		category, err = uc.Categories.ForShare(ctx, a.HouseholdID, categoryID)
		if err == nil && !category.IsIncome() {
			err = ErrNotFound
		}
		if errors.Is(err, ErrNotFound) { // unknown, another household's, or an expense category
			return apperr.Validation(apperr.FieldError{Field: "category_id", Code: "not_found"})
		}
		if err != nil {
			return err
		}
		if category.Archived() {
			return domain.CategoryArchived()
		}
		return uc.Transactions.Insert(ctx, t)
	})
	if err != nil {
		return TransactionView{}, err
	}
	users, err := uc.Users.Users(ctx, []ids.ID{a.UserID})
	if err != nil {
		return TransactionView{}, err
	}
	me := users[a.UserID]
	return TransactionView{Transaction: t, Category: category, CreatedBy: me, UpdatedBy: me, CanModify: true, PriceChanges: map[ids.ID]PriceChange{}}, nil
}
