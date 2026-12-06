package ledger

// Public contract: interfaces and DTOs other modules may depend on (ADR-0006).
// Use kernel types (ids, money, calendar) and plain DTOs, never domain entities.

import (
	"context"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/ledger/internal/app"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
)

// DailySpending is the actual spending of one day.
type DailySpending struct {
	Date   calendar.Date
	Amount money.IDR
}

// SpendingReader is the only way other modules read spending (backend architecture
// §4.1): Σ total_amount of non-deleted expenses with from ≤ date ≤ to.
type SpendingReader interface {
	Actual(ctx context.Context, householdID ids.ID, from, to calendar.Date) (money.IDR, error)
	// ActualByDay lists days with spending in from..to, in date order.
	ActualByDay(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]DailySpending, error)
	// ActualByCategory lists categories with spending in from..to, largest first (ties by
	// name); categories without spending are absent (SRS-RPT-005).
	ActualByCategory(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]CategorySpending, error)
	// TopItems lists up to limit (1..20) item names by spend in from..to, grouped ignoring
	// case and shown as the latest spelling; ties by name (SRS-RPT-003).
	TopItems(ctx context.Context, householdID ids.ID, from, to calendar.Date, limit int) ([]ItemSpending, error)
	// PriceChanges lists the price changes of items bought in from..to (BR-031 rule 5,
	// SRS-TRX-019): the last unit price in the range against the last one before it, or
	// against the first one in the range for an item first bought then; rises first, then
	// by absolute change. Used by the monthly report and the weekly recap.
	PriceChanges(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]RangePriceChange, error)
}

// IncomeReader is the only way other modules read income (SRS-INC-006): Σ total_amount
// of live income transactions with from ≤ date ≤ to. Spending figures never include it
// (SRS-INC-004).
type IncomeReader interface {
	Income(ctx context.Context, householdID ids.ID, from, to calendar.Date) (money.IDR, error)
}

func (s spending) Income(ctx context.Context, householdID ids.ID, from, to calendar.Date) (money.IDR, error) {
	return s.uc.Income(ctx, householdID, from, to)
}

// RangePriceChange is an item's price change over a range (BR-031 rule 5).
type RangePriceChange struct {
	Name, Unit   string
	Previous     money.IDR
	PreviousDate calendar.Date
	Current      money.IDR
	CurrentDate  calendar.Date
	Change       money.IDR // Current − Previous; never 0
}

// ItemSpending is the spend on one item name in a range.
type ItemSpending struct {
	Name   string
	Amount money.IDR
	// Times is how many item lines (purchases) carry the name.
	Times int
}

// CategoryRef is a category as reports show it; archived categories still resolve.
type CategoryRef struct {
	ID       ids.ID
	Name     string
	Icon     *string
	Color    *string
	Archived bool
}

// CategorySpending is the actual spending of one category.
type CategorySpending struct {
	Category CategoryRef
	Amount   money.IDR
}

// TransactionSummary is one transaction in a short list (contract TransactionSummary).
type TransactionSummary struct {
	ID        ids.ID
	Date      calendar.Date
	Category  CategoryRef
	Total     money.IDR
	ItemCount int
	// Title is the description, or the first item's name when there is none.
	Title string
	// CreatedBy is the member who recorded it (chat answers, AC-035-5).
	CreatedBy ids.ID
}

// TransactionReader lists transactions for other modules (reporting, AC-018-1).
type TransactionReader interface {
	// Recent returns up to limit (1..20) live transactions dated on or before upTo,
	// newest date first, then newest recorded (SRS-TRX-011 order).
	Recent(ctx context.Context, householdID ids.ID, upTo calendar.Date, limit int) ([]TransactionSummary, error)
}

type spending struct{ uc app.Spending }

func toRef(c app.CategoryRef) CategoryRef {
	return CategoryRef{ID: c.ID, Name: c.Name, Icon: c.Icon, Color: c.Color, Archived: c.Archived}
}

func (s spending) ActualByCategory(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]CategorySpending, error) {
	rows, err := s.uc.ByCategory(ctx, householdID, from, to)
	if err != nil {
		return nil, err
	}
	out := make([]CategorySpending, 0, len(rows))
	for _, r := range rows {
		out = append(out, CategorySpending{Category: toRef(r.Category), Amount: r.Amount})
	}
	return out, nil
}

func (s spending) TopItems(ctx context.Context, householdID ids.ID, from, to calendar.Date, limit int) ([]ItemSpending, error) {
	rows, err := s.uc.TopItems(ctx, householdID, from, to, limit)
	if err != nil {
		return nil, err
	}
	out := make([]ItemSpending, 0, len(rows))
	for _, r := range rows {
		out = append(out, ItemSpending{Name: r.Name, Amount: r.Amount, Times: r.Times})
	}
	return out, nil
}

type transactions struct{ uc app.RecentTransactions }

func (t transactions) Recent(ctx context.Context, householdID ids.ID, upTo calendar.Date, limit int) ([]TransactionSummary, error) {
	rows, err := t.uc.Execute(ctx, householdID, upTo, limit)
	if err != nil {
		return nil, err
	}
	out := make([]TransactionSummary, 0, len(rows))
	for _, r := range rows {
		out = append(out, TransactionSummary{ID: r.ID, Date: r.Date, Category: toRef(r.Category), Total: r.Total, ItemCount: r.ItemCount, Title: r.Title(), CreatedBy: r.CreatedBy})
	}
	return out, nil
}

func (s spending) PriceChanges(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]RangePriceChange, error) {
	rows, err := s.uc.PriceChanges(ctx, householdID, from, to)
	if err != nil {
		return nil, err
	}
	out := make([]RangePriceChange, 0, len(rows))
	for _, r := range rows {
		out = append(out, RangePriceChange{Name: r.Name, Unit: r.Unit, Previous: r.Previous, PreviousDate: r.PreviousDate, Current: r.Current, CurrentDate: r.CurrentDate, Change: r.Change()})
	}
	return out, nil
}

func (s spending) Actual(ctx context.Context, householdID ids.ID, from, to calendar.Date) (money.IDR, error) {
	return s.uc.Actual(ctx, householdID, from, to)
}

func (s spending) ActualByDay(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]DailySpending, error) {
	days, err := s.uc.ByDay(ctx, householdID, from, to)
	if err != nil {
		return nil, err
	}
	out := make([]DailySpending, 0, len(days))
	for _, d := range days {
		out = append(out, DailySpending{Date: d.Date, Amount: d.Amount})
	}
	return out, nil
}

// PricePoint is the unit price of an item's last purchase in one unit (BR-031).
type PricePoint struct {
	Unit      string
	UnitPrice money.IDR
	Date      calendar.Date
}

// HistoryItem is what past purchases say about one item name (SRS-PRS-009).
type HistoryItem struct {
	Name       string // the most recent spelling
	CategoryID ids.ID // the most frequent category; may be archived (see Categories)
	Unit       string // the most frequent unit
	LastPrices []PricePoint
}

// HistoryCategory is a category of the household; archived ones are marked.
type HistoryCategory struct {
	ID       ids.ID
	Name     string
	Archived bool
}

// HistorySnapshot is the household history the entry parser reads (SRS-PRS-009).
type HistorySnapshot struct {
	Items        []HistoryItem
	Categories   []HistoryCategory
	LastCategory *ids.ID // the member's last used category
}

// HistoryReader gives capture the history snapshot (ADR-0025). Read-only.
type HistoryReader interface {
	// Snapshot covers live transactions dated on or after since (180 days, SRS-PRS-009).
	Snapshot(ctx context.Context, householdID, userID ids.ID, since calendar.Date) (HistorySnapshot, error)
	// Duplicate finds the latest live transaction on day with the same total and the
	// same item names ignoring case (BR-021 possible_duplicate); nil when none.
	Duplicate(ctx context.Context, householdID ids.ID, day calendar.Date, total money.IDR, names []string) (*TransactionSummary, error)
	// Income gives the income categories (archived ones marked) and the member's last
	// used income category, for income by chat (BR-036 rule 1).
	Income(ctx context.Context, householdID, userID ids.ID) (IncomeSnapshot, error)
}

// IncomeSnapshot is what the chat needs to choose an income category (BR-036 rule 1).
type IncomeSnapshot struct {
	Categories   []HistoryCategory
	LastCategory *ids.ID
}

type history struct {
	uc       app.HistorySnapshot
	income   app.IncomeHistory
	spending app.Spending
}

func (h history) Income(ctx context.Context, householdID, userID ids.ID) (IncomeSnapshot, error) {
	s, err := h.income.Execute(ctx, householdID, userID)
	if err != nil {
		return IncomeSnapshot{}, err
	}
	out := IncomeSnapshot{LastCategory: s.LastCategory}
	for _, c := range s.Categories {
		out.Categories = append(out.Categories, HistoryCategory{ID: c.ID, Name: c.Name, Archived: c.Archived()})
	}
	return out, nil
}

func (h history) Duplicate(ctx context.Context, householdID ids.ID, day calendar.Date, total money.IDR, names []string) (*TransactionSummary, error) {
	s, ok, err := h.spending.FindDuplicate(ctx, householdID, day, total, names)
	if err != nil || !ok {
		return nil, err
	}
	return &TransactionSummary{ID: s.ID, Date: s.Date, Total: s.Total, Title: s.Title()}, nil
}

func (h history) Snapshot(ctx context.Context, householdID, userID ids.ID, since calendar.Date) (HistorySnapshot, error) {
	s, err := h.uc.Execute(ctx, householdID, userID, since)
	if err != nil {
		return HistorySnapshot{}, err
	}
	out := HistorySnapshot{LastCategory: s.LastCategory}
	for _, it := range s.Items {
		hi := HistoryItem{Name: it.Name, CategoryID: it.CategoryID, Unit: it.Unit}
		for _, p := range it.LastPrices {
			hi.LastPrices = append(hi.LastPrices, PricePoint{Unit: p.Unit, UnitPrice: p.UnitPrice, Date: p.Date})
		}
		out.Items = append(out.Items, hi)
	}
	for _, c := range s.Categories {
		out.Categories = append(out.Categories, HistoryCategory{ID: c.ID, Name: c.Name, Archived: c.Archived()})
	}
	return out, nil
}

// NewItem is one item of a transaction another module records. Exactly one of
// UnitPrice and LineTotal is set; the ledger computes the amounts (BR-002).
type NewItem struct {
	Name      string
	Quantity  string // decimal, at most 3 decimals
	Unit      string // "" = pcs
	UnitPrice *money.IDR
	LineTotal *money.IDR
}

// NewTransaction is an expense another module records on behalf of a member.
type NewTransaction struct {
	CategoryID  ids.ID
	Date        calendar.Date
	Description string // "" = none
	Items       []NewItem
}

// TransactionWriter records transactions for capture (ADR-0025 rule 2, SRS-TRX-016):
// the same validation, authorization (actor = the member) and events as the HTTP
// operations. Errors are apperr errors with fields prefixed `transactions[i].`.
type TransactionWriter interface {
	// RecordMany records all inputs in one database transaction, or none, and publishes
	// one TransactionRecorded per transaction after commit (SRS-TRX-017). It returns
	// the new IDs in input order. Called inside the caller's unit of work, it joins it.
	RecordMany(ctx context.Context, a actor.Actor, inputs []NewTransaction) ([]ids.ID, error)
	// Record records one transaction with source = telegram (SRS-TRX-015, 016; chat,
	// ADR-0025 rule 5). Called inside the caller's unit of work, it joins it; the event
	// is published after that commit. Errors are apperr errors without a prefix.
	Record(ctx context.Context, a actor.Actor, input NewTransaction) (RecordedTransaction, error)
	// Delete soft-deletes a transaction with MVP 1 rules (SRS-TRX-009, 010): apperr
	// NotFound when it is unknown, another household's or already deleted; Forbidden
	// when the actor is neither its creator nor an owner.
	Delete(ctx context.Context, a actor.Actor, id ids.ID) error
	// Get reads a live transaction of the actor's household with its version (apperr
	// NotFound otherwise), for corrections by chat (BR-025).
	Get(ctx context.Context, a actor.Actor, id ids.ID) (RecordedTransaction, error)
	// Update replaces the category, date and items of a transaction at version (MVP 1
	// update rules, SRS-TRX-005..008, 010; the description is kept). apperr Conflict
	// `version_conflict` when it changed meanwhile (SRS-CHT-006 retries once).
	Update(ctx context.Context, a actor.Actor, id ids.ID, version int, input NewTransaction) (RecordedTransaction, error)
	// RecordIncome records income with source = telegram (SRS-INC-001, 005; BR-036): any
	// member, an active income category; joins the caller's unit of work. Errors are
	// apperr errors without a prefix.
	RecordIncome(ctx context.Context, a actor.Actor, input NewIncome) (RecordedTransaction, error)
	// UpdateIncome replaces the category, date and amount of an income at version (MVP 1
	// update rules, SRS-INC-003; the description is kept), for corrections by chat
	// (BR-036 rule 3). apperr Conflict `version_conflict` when it changed meanwhile.
	UpdateIncome(ctx context.Context, a actor.Actor, id ids.ID, version int, input NewIncome) (RecordedTransaction, error)
}

// NewIncome is income another module records on behalf of a member (SRS-INC-001).
type NewIncome struct {
	CategoryID  ids.ID
	Date        calendar.Date
	Description string // "" = none
	Amount      money.IDR
}

// RecordedItem is one stored item with the amounts the ledger computed (BR-002).
type RecordedItem struct {
	Name      string
	Quantity  string // decimal as stored, e.g. "0.5"
	Unit      string
	Basis     string // "unit" or "total"
	UnitPrice money.IDR
	Subtotal  money.IDR
	// PriceChange compares with the item's last purchase (BR-031); nil when none.
	PriceChange *PriceChange
}

// PriceChange is an item's change against its last purchase (BR-031).
type PriceChange struct {
	Previous     money.IDR
	PreviousDate calendar.Date
	Change       money.IDR
}

// RecordedTransaction is a stored transaction as capture reads it.
type RecordedTransaction struct {
	// Income marks an income transaction (no items, SRS-INC-001).
	Income   bool
	ID       ids.ID
	Version  int
	Date     calendar.Date
	Category CategoryRef
	Total    money.IDR
	Items    []RecordedItem
}

type writer struct {
	income app.RecordIncome
	many   app.RecordMany
	one    app.RecordTransaction
	delete app.DeleteTransaction
	get    app.GetTransaction
	update app.UpdateTransaction
}

func recordCmd(in NewTransaction) app.RecordCmd {
	cmd := app.RecordCmd{CategoryID: in.CategoryID.String(), Header: domain.HeaderInput{Date: in.Date.String()}}
	if in.Description != "" {
		desc := in.Description
		cmd.Header.Description = &desc
	}
	for _, it := range in.Items {
		x := domain.ItemInput{Name: it.Name, Quantity: it.Quantity}
		if it.Unit != "" {
			u := it.Unit
			x.Unit = &u
		}
		if it.UnitPrice != nil {
			v := it.UnitPrice.Int64()
			x.UnitPrice = &v
		}
		if it.LineTotal != nil {
			v := it.LineTotal.Int64()
			x.LineTotal = &v
		}
		cmd.Items = append(cmd.Items, x)
	}
	return cmd
}

func (w writer) RecordMany(ctx context.Context, a actor.Actor, inputs []NewTransaction) ([]ids.ID, error) {
	cmds := make([]app.RecordCmd, len(inputs))
	for i, in := range inputs {
		cmds[i] = recordCmd(in)
	}
	return w.many.Execute(ctx, a, cmds)
}

func (w writer) Record(ctx context.Context, a actor.Actor, input NewTransaction) (RecordedTransaction, error) {
	cmd := recordCmd(input)
	cmd.Source = domain.SourceTelegram
	v, err := w.one.Execute(ctx, a, cmd)
	if err != nil {
		return RecordedTransaction{}, err
	}
	return recorded(v), nil
}

func recorded(v app.TransactionView) RecordedTransaction {
	out := RecordedTransaction{
		ID: v.ID, Version: v.Version, Date: v.Date, Total: v.Total, Income: v.IsIncome(),
		Category: CategoryRef{ID: v.Category.ID, Name: v.Category.Name, Icon: v.Category.Icon, Color: v.Category.Color, Archived: v.Category.Archived()},
	}
	for _, it := range v.Items {
		ri := RecordedItem{Name: it.Name, Quantity: it.Quantity.String(), Unit: it.Unit, Basis: it.PriceBasis, UnitPrice: it.UnitPrice, Subtotal: it.Subtotal}
		if pc, ok := v.PriceChanges[it.ID]; ok {
			ri.PriceChange = &PriceChange{Previous: pc.Previous, PreviousDate: pc.PreviousDate, Change: pc.Change}
		}
		out.Items = append(out.Items, ri)
	}
	return out
}

func (w writer) Get(ctx context.Context, a actor.Actor, id ids.ID) (RecordedTransaction, error) {
	v, err := w.get.Execute(ctx, a, id)
	if err != nil {
		return RecordedTransaction{}, err
	}
	return recorded(v), nil
}

func (w writer) Update(ctx context.Context, a actor.Actor, id ids.ID, version int, input NewTransaction) (RecordedTransaction, error) {
	in := recordCmd(input)
	cat, date := in.CategoryID, in.Header.Date
	v, err := w.update.Execute(ctx, a, id, app.UpdateCmd{Version: &version, CategoryID: &cat, Date: &date, Items: in.Items, ItemsSet: true})
	if err != nil {
		return RecordedTransaction{}, err
	}
	return recorded(v), nil
}

func (w writer) Delete(ctx context.Context, a actor.Actor, id ids.ID) error {
	return w.delete.Execute(ctx, a, id)
}

func (w writer) RecordIncome(ctx context.Context, a actor.Actor, input NewIncome) (RecordedTransaction, error) {
	cmd := app.IncomeCmd{CategoryID: input.CategoryID.String(), Header: domain.HeaderInput{Date: input.Date.String()}, Amount: input.Amount.Int64(), Source: domain.SourceTelegram}
	if input.Description != "" {
		desc := input.Description
		cmd.Header.Description = &desc
	}
	v, err := w.income.Execute(ctx, a, cmd)
	if err != nil {
		return RecordedTransaction{}, err
	}
	return recorded(v), nil
}

func (w writer) UpdateIncome(ctx context.Context, a actor.Actor, id ids.ID, version int, input NewIncome) (RecordedTransaction, error) {
	cat, date, amount := input.CategoryID.String(), input.Date.String(), input.Amount.Int64()
	v, err := w.update.Execute(ctx, a, id, app.UpdateCmd{Version: &version, CategoryID: &cat, Date: &date, Amount: &amount})
	if err != nil {
		return RecordedTransaction{}, err
	}
	return recorded(v), nil
}
