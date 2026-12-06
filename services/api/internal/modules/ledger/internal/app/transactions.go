package app

import (
	"context"
	"errors"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
)

// TransactionView is a transaction as the API shows it (contract Transaction).
type TransactionView struct {
	domain.Transaction
	Category  domain.Category
	CreatedBy UserInfo
	UpdatedBy UserInfo
	CanModify bool
	// PriceChanges by item ID (BR-031, SRS-TRX-018); items without a change are absent.
	PriceChanges map[ids.ID]PriceChange
}

// RecordCmd records an expense: quick entry is one item, detailed entry many
// (SRS-TRX-001), through the same use case.
type RecordCmd struct {
	CategoryID string
	Header     domain.HeaderInput
	Items      []domain.ItemInput
	// Source is the channel (SRS-TRX-015): "" or "web" for HTTP, "telegram" for chat.
	Source string
}

// RecordTransaction records an expense (US-009, US-010, SRS-TRX-001..006, 012, 013).
// Amounts are computed here (BR-002); budget targets never block it (BR-010).
type RecordTransaction struct{ *Deps }

func today(a actor.Actor, now time.Time) calendar.Date {
	loc := a.Timezone
	if loc == nil {
		loc = time.UTC
	}
	return calendar.Today(now, loc)
}

// Execute validates, stores header and items atomically, and publishes
// TransactionRecorded after commit.
func (uc RecordTransaction) Execute(ctx context.Context, a actor.Actor, cmd RecordCmd) (TransactionView, error) {
	now := uc.Clock.Now().UTC()
	header, errs := domain.ValidateHeader(cmd.Header, today(a, now))
	items, total, itemErrs := domain.BuildItems(cmd.Items)
	errs = append(errs, itemErrs...)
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
		Description: header.Description, Notes: header.Notes, Total: total, Items: items, Version: 1,
		CreatedBy: a.UserID, UpdatedBy: a.UserID, CreatedAt: now, UpdatedAt: now, Source: cmd.Source,
	}
	for i := range t.Items {
		t.Items[i].ID = ids.New()
	}
	var category domain.Category
	err = uc.UoW.Do(ctx, func(ctx context.Context) error {
		var err error
		category, err = uc.Categories.ForShare(ctx, a.HouseholdID, categoryID)
		if err == nil && category.IsIncome() { // an expense needs an expense category (SRS-INC-002)
			err = ErrNotFound
		}
		if errors.Is(err, ErrNotFound) { // unknown, or another household's (BR-001)
			return apperr.Validation(apperr.FieldError{Field: "category_id", Code: "not_found"})
		}
		if err != nil {
			return err
		}
		if category.Archived() {
			return domain.CategoryArchived()
		}
		if err := uc.Transactions.Insert(ctx, t); err != nil {
			return err
		}
		return uc.Events.TransactionRecorded(ctx, Recorded{
			HouseholdID: a.HouseholdID, TransactionID: t.ID, CategoryID: categoryID, Actor: a.UserID, Date: t.Date, Total: t.Total,
		})
	})
	if err != nil {
		return TransactionView{}, err
	}
	users, err := uc.Users.Users(ctx, []ids.ID{a.UserID})
	if err != nil {
		return TransactionView{}, err
	}
	me := users[a.UserID]
	pcs, err := uc.priceChanges(ctx, a.HouseholdID, []domain.Transaction{t})
	if err != nil {
		return TransactionView{}, err
	}
	return TransactionView{Transaction: t, Category: category, CreatedBy: me, UpdatedBy: me, CanModify: true, PriceChanges: pcs}, nil
}
