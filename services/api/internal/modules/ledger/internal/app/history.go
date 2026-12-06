package app

import (
	"context"
	"errors"
	"sort"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
)

// views adds category, authors and can_modify for the caller to transactions.
func (d *Deps) views(ctx context.Context, a actor.Actor, ts []domain.Transaction) ([]TransactionView, error) {
	if len(ts) == 0 {
		return []TransactionView{}, nil
	}
	cats, err := d.Categories.List(ctx, a.HouseholdID, true, "")
	if err != nil {
		return nil, err
	}
	byID := make(map[ids.ID]domain.Category, len(cats))
	for _, c := range cats {
		byID[c.ID] = c
	}
	seen := map[ids.ID]bool{}
	var userIDs []ids.ID
	for _, t := range ts {
		for _, u := range []ids.ID{t.CreatedBy, t.UpdatedBy} {
			if !seen[u] {
				seen[u] = true
				userIDs = append(userIDs, u)
			}
		}
	}
	users, err := d.Users.Users(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	pcs, err := d.priceChanges(ctx, a.HouseholdID, ts)
	if err != nil {
		return nil, err
	}
	out := make([]TransactionView, 0, len(ts))
	for _, t := range ts {
		out = append(out, TransactionView{
			Transaction: t, Category: byID[t.CategoryID], CreatedBy: users[t.CreatedBy], UpdatedBy: users[t.UpdatedBy],
			CanModify: domain.CanModify(a.IsOwner(), a.UserID, t.CreatedBy), PriceChanges: pcs,
		})
	}
	return out, nil
}

// priceChanges computes BR-031 for the items of ts in one query (SRS-TRX-018).
func (d *Deps) priceChanges(ctx context.Context, householdID ids.ID, ts []domain.Transaction) (map[ids.ID]PriceChange, error) {
	var itemIDs []ids.ID
	price := map[ids.ID]money.IDR{}
	for _, t := range ts {
		for _, it := range t.Items {
			itemIDs = append(itemIDs, it.ID)
			price[it.ID] = it.UnitPrice
		}
	}
	prev, err := d.Transactions.PreviousPrices(ctx, householdID, itemIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[ids.ID]PriceChange, len(prev))
	for id, p := range prev {
		if ch, ok := domain.PriceChangeOf(price[id], p.UnitPrice); ok {
			out[id] = PriceChange{Previous: p.UnitPrice, PreviousDate: p.Date, Change: ch}
		}
	}
	return out, nil
}

// Page is one page of the history with server-computed totals (AC-013-1, AC-013-4).
type Page struct {
	Items      []TransactionView
	Page       int
	PageSize   int
	TotalItems int
	TotalPages int
	Total      money.IDR // spending of all matches (expenses only, SRS-INC-004)
	Income     money.IDR // income of all matches (MVP 3)
	Days       []GroupTotal
	Months     []GroupTotal
}

// ListTransactions is the history (US-013, SRS-TRX-011): any member, newest first.
type ListTransactions struct{ *Deps }

// Execute returns the requested page, the totals of all matches, and day and month
// totals for the days and months on this page.
func (uc ListTransactions) Execute(ctx context.Context, a actor.Actor, in domain.FilterInput) (Page, error) {
	f, err := domain.ParseFilter(in)
	if err != nil {
		return Page{}, err
	}
	count, total, income, err := uc.Transactions.Totals(ctx, a.HouseholdID, f)
	if err != nil {
		return Page{}, err
	}
	list, err := uc.Transactions.List(ctx, a.HouseholdID, f)
	if err != nil {
		return Page{}, err
	}
	var days []calendar.Date
	var periods []string
	seenDay, seenPeriod := map[string]bool{}, map[string]bool{}
	for _, t := range list {
		if d := t.Date.String(); !seenDay[d] {
			seenDay[d] = true
			days = append(days, t.Date)
		}
		if p := t.Date.Period().String(); !seenPeriod[p] {
			seenPeriod[p] = true
			periods = append(periods, p)
		}
	}
	page := Page{Page: f.Page, PageSize: f.PageSize, TotalItems: count, TotalPages: domain.TotalPages(count, f.PageSize), Total: total, Income: income, Days: []GroupTotal{}, Months: []GroupTotal{}}
	if len(list) > 0 {
		if page.Days, err = uc.Transactions.DayTotals(ctx, a.HouseholdID, f, days); err != nil {
			return Page{}, err
		}
		if page.Months, err = uc.Transactions.MonthTotals(ctx, a.HouseholdID, f, periods); err != nil {
			return Page{}, err
		}
		desc := func(g []GroupTotal) { sort.Slice(g, func(i, j int) bool { return g[i].Key > g[j].Key }) }
		desc(page.Days)
		desc(page.Months)
	}
	if page.Items, err = uc.views(ctx, a, list); err != nil {
		return Page{}, err
	}
	return page, nil
}

// GetTransaction returns one transaction with items (any member, S-09).
type GetTransaction struct{ *Deps }

// Execute answers not_found for unknown, deleted and other households' transactions.
func (uc GetTransaction) Execute(ctx context.Context, a actor.Actor, id ids.ID) (TransactionView, error) {
	t, err := uc.Transactions.Get(ctx, a.HouseholdID, id)
	if errors.Is(err, ErrNotFound) {
		return TransactionView{}, apperr.NotFound()
	}
	if err != nil {
		return TransactionView{}, err
	}
	vs, err := uc.views(ctx, a, []domain.Transaction{t})
	if err != nil {
		return TransactionView{}, err
	}
	return vs[0], nil
}

// UpdateCmd changes a transaction; unset fields are kept (contract UpdateTransactionRequest).
type UpdateCmd struct {
	Version                  *int
	CategoryID, Date         *string
	Description, Notes       *string
	DescriptionSet, NotesSet bool
	Items                    []domain.ItemInput
	ItemsSet                 bool
	// Amount replaces an income's amount (MVP 3); not allowed for an expense.
	Amount *int64
}

// UpdateTransaction edits a transaction (US-011, SRS-TRX-005..008, 010): creator or
// owner; optimistic concurrency on version; items, when given, replace all items.
type UpdateTransaction struct{ *Deps }

// Execute validates, applies the changes under a row lock, and publishes
// TransactionChanged after commit.
func (uc UpdateTransaction) Execute(ctx context.Context, a actor.Actor, id ids.ID, cmd UpdateCmd) (TransactionView, error) {
	now := uc.Clock.Now().UTC()
	var errs []apperr.FieldError
	if cmd.Version == nil || *cmd.Version < 1 {
		errs = append(errs, apperr.FieldError{Field: "version", Code: "required"})
	}
	var date *calendar.Date
	if cmd.Date != nil {
		d, e := domain.ValidateDate("transaction_date", *cmd.Date, today(a, now))
		if e != nil {
			errs = append(errs, *e)
		}
		date = &d
	}
	header, headerErrs := domain.ValidateHeader(domain.HeaderInput{Date: "2000-01-01", Description: cmd.Description, Notes: cmd.Notes}, today(a, now))
	errs = append(errs, headerErrs...)
	var categoryID *ids.ID
	if cmd.CategoryID != nil {
		cid, err := ids.Parse(*cmd.CategoryID)
		if err != nil {
			errs = append(errs, apperr.FieldError{Field: "category_id", Code: "invalid_format"})
		}
		categoryID = &cid
	}
	var items []domain.Item
	var total money.IDR
	if cmd.ItemsSet {
		var itemErrs []apperr.FieldError
		items, total, itemErrs = domain.BuildItems(cmd.Items)
		errs = append(errs, itemErrs...)
	}
	if cmd.Amount != nil && (*cmd.Amount < 1 || *cmd.Amount > domain.MaxIncome) {
		errs = append(errs, apperr.FieldError{Field: "amount", Code: "out_of_range"})
	}
	if len(errs) > 0 {
		return TransactionView{}, apperr.Validation(errs...)
	}

	var before, after domain.Transaction
	err := uc.UoW.Do(ctx, func(ctx context.Context) error {
		t, err := uc.Transactions.ForUpdate(ctx, a.HouseholdID, id)
		if errors.Is(err, ErrNotFound) {
			return apperr.NotFound()
		}
		if err != nil {
			return err
		}
		if !domain.CanModify(a.IsOwner(), a.UserID, t.CreatedBy) {
			return apperr.Forbidden()
		}
		if t.Version != *cmd.Version {
			return domain.VersionConflict()
		}
		switch { // income takes an amount, an expense its items (MVP 3)
		case t.IsIncome() && cmd.ItemsSet:
			return apperr.Validation(apperr.FieldError{Field: "items", Code: "not_allowed"})
		case !t.IsIncome() && cmd.Amount != nil:
			return apperr.Validation(apperr.FieldError{Field: "amount", Code: "not_allowed"})
		}
		before, after = t, t
		if cmd.Amount != nil {
			after.Total = money.IDR(*cmd.Amount)
		}
		if categoryID != nil && *categoryID != t.CategoryID { // keeping an archived category is fine (SRS-CAT-004)
			c, err := uc.Categories.ForShare(ctx, a.HouseholdID, *categoryID)
			if err == nil && c.IsIncome() != t.IsIncome() { // the category keeps the transaction's kind
				err = ErrNotFound
			}
			if errors.Is(err, ErrNotFound) {
				return apperr.Validation(apperr.FieldError{Field: "category_id", Code: "not_found"})
			}
			if err != nil {
				return err
			}
			if c.Archived() {
				return domain.CategoryArchived()
			}
			after.CategoryID = c.ID
		}
		if date != nil {
			after.Date = *date
		}
		if cmd.DescriptionSet {
			after.Description = header.Description
		}
		if cmd.NotesSet {
			after.Notes = header.Notes
		}
		if cmd.ItemsSet {
			after.Items, after.Total = items, total
			for i := range after.Items {
				after.Items[i].ID = ids.New()
			}
		}
		after.Version, after.UpdatedBy, after.UpdatedAt = t.Version+1, a.UserID, now
		ok, err := uc.Transactions.Update(ctx, after, t.Version, cmd.ItemsSet)
		if err != nil {
			return err
		}
		if !ok {
			return domain.VersionConflict()
		}
		if t.IsIncome() { // spending events only (SRS-INC-004)
			return nil
		}
		return uc.Events.TransactionChanged(ctx, Changed{
			HouseholdID: a.HouseholdID, TransactionID: t.ID, Actor: a.UserID,
			OldDate: before.Date, NewDate: after.Date, OldTotal: before.Total, NewTotal: after.Total,
		})
	})
	if err != nil {
		return TransactionView{}, err
	}
	return GetTransaction(uc).Execute(ctx, a, id)
}

// DeleteTransaction soft-deletes a transaction (US-012, SRS-TRX-009, 010): creator or
// owner; the row stays with deleted_at and deleted_by.
type DeleteTransaction struct{ *Deps }

// Execute locks the transaction, checks the caller, marks it deleted and publishes
// TransactionDeleted after commit.
func (uc DeleteTransaction) Execute(ctx context.Context, a actor.Actor, id ids.ID) error {
	return uc.UoW.Do(ctx, func(ctx context.Context) error {
		t, err := uc.Transactions.ForUpdate(ctx, a.HouseholdID, id)
		if errors.Is(err, ErrNotFound) {
			return apperr.NotFound()
		}
		if err != nil {
			return err
		}
		if !domain.CanModify(a.IsOwner(), a.UserID, t.CreatedBy) {
			return apperr.Forbidden()
		}
		if err := uc.Transactions.SoftDelete(ctx, a.HouseholdID, id, a.UserID, uc.Clock.Now().UTC()); err != nil {
			return err
		}
		if t.IsIncome() { // spending events only: income never moves budgets (SRS-INC-004)
			return nil
		}
		return uc.Events.TransactionDeleted(ctx, Recorded{
			HouseholdID: a.HouseholdID, TransactionID: t.ID, CategoryID: t.CategoryID, Actor: a.UserID, Date: t.Date, Total: t.Total,
		})
	})
}
