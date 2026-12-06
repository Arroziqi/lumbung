// Package postgres implements the ledger repositories with sqlc queries (schema ledger,
// database schema §5). Queries run in the caller's transaction via UnitOfWork.Q and
// always filter by household_id (BR-001).
package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/kernel/quantity"
	"lumbung/services/api/internal/modules/ledger/internal/adapters/postgres/sqlc"
	"lumbung/services/api/internal/modules/ledger/internal/app"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
	"lumbung/services/api/internal/platform/database"
)

// Querier returns the DBTX of the current transaction or the pool.
type Querier interface {
	Q(ctx context.Context) database.DBTX
}

// Categories implements app.CategoryRepo.
type Categories struct{ db Querier }

// New returns the category repository.
func New(db Querier) *Categories { return &Categories{db: db} }

func (r *Categories) q(ctx context.Context) *sqlc.Queries { return sqlc.New(r.db.Q(ctx)) }

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func text(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	v := t.String
	return &v
}

func tsPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time.UTC()
	return &v
}

func nameTaken(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "uq_categories_active_name" {
		return app.ErrNameTaken
	}
	return err
}

func category(id, hid ids.ID, name string, icon, color pgtype.Text, sort int16, def bool, archived pgtype.Timestamptz, kind string) domain.Category {
	return domain.Category{ID: id, HouseholdID: hid, Name: name, Icon: textPtr(icon), Color: textPtr(color), SortOrder: int(sort), IsDefault: def, ArchivedAt: tsPtr(archived), Kind: kind}
}

func kindOf(k string) string {
	if k == "" {
		return domain.KindExpense
	}
	return k
}

// Create stores a category; a duplicate active name is app.ErrNameTaken (SRS-CAT-003).
func (r *Categories) Create(ctx context.Context, c domain.Category, now time.Time) error {
	return nameTaken(r.q(ctx).CreateCategory(ctx, sqlc.CreateCategoryParams{
		ID: c.ID, HouseholdID: c.HouseholdID, Name: c.Name, Icon: text(c.Icon), Color: text(c.Color),
		SortOrder: int16(c.SortOrder), IsDefault: c.IsDefault, Kind: kindOf(c.Kind), CreatedAt: ts(now), //nolint:gosec // sort order is validated to 0–999
	}))
}

// List returns categories by sort order, then name (uses ix_categories_household); kind
// "" lists both kinds.
func (r *Categories) List(ctx context.Context, householdID ids.ID, includeArchived bool, kind string) ([]domain.Category, error) {
	rows, err := r.q(ctx).ListCategories(ctx, sqlc.ListCategoriesParams{HouseholdID: householdID, IncludeArchived: includeArchived, Kind: pgtype.Text{String: kind, Valid: kind != ""}})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Category, 0, len(rows))
	for _, x := range rows {
		out = append(out, category(x.ID, x.HouseholdID, x.Name, x.Icon, x.Color, x.SortOrder, x.IsDefault, x.ArchivedAt, x.Kind))
	}
	return out, nil
}

// ForUpdate locks one category of the household.
func (r *Categories) ForUpdate(ctx context.Context, householdID, categoryID ids.ID) (domain.Category, error) {
	x, err := r.q(ctx).GetCategoryForUpdate(ctx, sqlc.GetCategoryForUpdateParams{ID: categoryID, HouseholdID: householdID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Category{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Category{}, err
	}
	return category(x.ID, x.HouseholdID, x.Name, x.Icon, x.Color, x.SortOrder, x.IsDefault, x.ArchivedAt, x.Kind), nil
}

// Update saves name, icon, color and sort order.
func (r *Categories) Update(ctx context.Context, c domain.Category, now time.Time) error {
	return nameTaken(r.q(ctx).UpdateCategory(ctx, sqlc.UpdateCategoryParams{
		ID: c.ID, HouseholdID: c.HouseholdID, Name: c.Name, Icon: text(c.Icon), Color: text(c.Color),
		SortOrder: int16(c.SortOrder), UpdatedAt: ts(now), //nolint:gosec // sort order is validated to 0–999
	}))
}

// Archive sets archived_at on an active category.
func (r *Categories) Archive(ctx context.Context, householdID, categoryID ids.ID, now time.Time) error {
	return r.q(ctx).ArchiveCategory(ctx, sqlc.ArchiveCategoryParams{ID: categoryID, HouseholdID: householdID, ArchivedAt: ts(now)})
}

// Count returns how many categories (active or archived) the household has.
func (r *Categories) Count(ctx context.Context, householdID ids.ID) (int, error) {
	n, err := r.q(ctx).CountCategories(ctx, householdID)
	return int(n), err
}

// ForShare reads one category and locks it against a concurrent archive (SRS-CAT-004).
func (r *Categories) ForShare(ctx context.Context, householdID, categoryID ids.ID) (domain.Category, error) {
	x, err := r.q(ctx).GetCategoryForShare(ctx, sqlc.GetCategoryForShareParams{ID: categoryID, HouseholdID: householdID})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Category{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Category{}, err
	}
	return category(x.ID, x.HouseholdID, x.Name, x.Icon, x.Color, x.SortOrder, x.IsDefault, x.ArchivedAt, x.Kind), nil
}

// Transactions implements app.TransactionRepo.
type Transactions struct{ *Categories }

// Transactions returns the transaction repository (same database access).
func (r *Categories) Transactions() *Transactions { return &Transactions{r} }

// Insert stores the header and its items in the caller's transaction (SRS-TRX-006). The
// deferred trigger trg_items_totals re-checks total and item count at commit.
func (r *Transactions) Insert(ctx context.Context, t domain.Transaction) error {
	q := r.q(ctx)
	if err := q.InsertTransaction(ctx, sqlc.InsertTransactionParams{
		ID: t.ID, HouseholdID: t.HouseholdID, CategoryID: t.CategoryID, Type: typeOf(t.Type), Source: sourceOf(t.Source), Description: text(t.Description),
		TransactionDate: pgtype.Date{Time: t.Date.Time(), Valid: true}, Notes: text(t.Notes), TotalAmount: t.Total.Int64(),
		ItemCount: int16(len(t.Items)), CreatedBy: t.CreatedBy, CreatedAt: ts(t.CreatedAt), //nolint:gosec // 1–100 items, validated
	}); err != nil {
		return err
	}
	for _, it := range t.Items {
		if err := q.InsertItem(ctx, sqlc.InsertItemParams{
			ID: it.ID, TransactionID: t.ID, HouseholdID: t.HouseholdID, Position: int16(it.Position), Name: it.Name, //nolint:gosec // position ≤ 100
			Quantity: it.Quantity.String(), Unit: it.Unit, PriceBasis: it.PriceBasis, UnitPrice: it.UnitPrice.Int64(),
			Subtotal: it.Subtotal.Int64(), CreatedAt: ts(t.CreatedAt),
		}); err != nil {
			return err
		}
	}
	return nil
}

func date(d calendar.Date) pgtype.Date { return pgtype.Date{Time: d.Time(), Valid: true} }

func dateOf(d pgtype.Date) calendar.Date {
	return calendar.NewDate(d.Time.Year(), d.Time.Month(), d.Time.Day())
}

func typeOf(t string) string {
	if t == "" {
		return domain.TypeExpense
	}
	return t
}

func filterArgs(f domain.Filter) (from, to pgtype.Date, cat pgtype.UUID, pattern pgtype.Text) {
	if f.From != nil {
		from = date(*f.From)
	}
	if f.To != nil {
		to = date(*f.To)
	}
	if f.CategoryID != nil {
		cat = pgtype.UUID{Bytes: *f.CategoryID, Valid: true}
	}
	return from, to, cat, text(f.Pattern)
}

// header has the field names and order of the sqlc rows of ListTransactions,
// GetTransaction and GetTransactionForUpdate, so they convert to it directly.
type header struct {
	ID              ids.ID
	HouseholdID     ids.ID
	CategoryID      ids.ID
	TransactionDate pgtype.Date
	Description     pgtype.Text
	Notes           pgtype.Text
	TotalAmount     int64
	Version         int32
	CreatedBy       ids.ID
	UpdatedBy       ids.ID
	CreatedAt       pgtype.Timestamptz
	UpdatedAt       pgtype.Timestamptz
	Source          string
	Type            string
}

func sourceOf(s string) string {
	if s == "" {
		return "web"
	}
	return s
}

func (h header) transaction() domain.Transaction {
	return domain.Transaction{
		ID: h.ID, HouseholdID: h.HouseholdID, CategoryID: h.CategoryID, Date: dateOf(h.TransactionDate),
		Description: textPtr(h.Description), Notes: textPtr(h.Notes), Total: money.IDR(h.TotalAmount), Version: int(h.Version),
		CreatedBy: h.CreatedBy, UpdatedBy: h.UpdatedBy, CreatedAt: h.CreatedAt.Time.UTC(), UpdatedAt: h.UpdatedAt.Time.UTC(),
		Source: h.Source, Type: h.Type,
	}
}

// withItems loads the items of ts (one query) in position order.
func (r *Transactions) withItems(ctx context.Context, householdID ids.ID, ts []domain.Transaction) ([]domain.Transaction, error) {
	if len(ts) == 0 {
		return ts, nil
	}
	idx := make(map[ids.ID]int, len(ts))
	txIDs := make([]ids.ID, 0, len(ts))
	for i, t := range ts {
		idx[t.ID] = i
		txIDs = append(txIDs, t.ID)
	}
	rows, err := r.q(ctx).ItemsOf(ctx, sqlc.ItemsOfParams{HouseholdID: householdID, TransactionIds: txIDs})
	if err != nil {
		return nil, err
	}
	for _, x := range rows {
		q, err := quantity.Parse(trimZeros(x.Quantity))
		if err != nil {
			return nil, err
		}
		i := idx[x.TransactionID]
		ts[i].Items = append(ts[i].Items, domain.Item{
			ID: x.ID, Position: int(x.Position), Name: x.Name, Quantity: q, Unit: x.Unit, PriceBasis: x.PriceBasis,
			UnitPrice: money.IDR(x.UnitPrice), Subtotal: money.IDR(x.Subtotal),
		})
	}
	return ts, nil
}

// trimZeros turns NUMERIC text such as "0.500" into "0.5" for quantity.Parse.
func trimZeros(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

// List returns one page, newest first (uses ix_transactions_household_date).
func (r *Transactions) List(ctx context.Context, householdID ids.ID, f domain.Filter) ([]domain.Transaction, error) {
	from, to, cat, pattern := filterArgs(f)
	rows, err := r.q(ctx).ListTransactions(ctx, sqlc.ListTransactionsParams{
		HouseholdID: householdID, FromDate: from, ToDate: to, CategoryID: cat, Pattern: pattern, Type: text(f.Type),
		PageSize: int32(f.PageSize), PageOffset: int32((f.Page - 1) * f.PageSize), //nolint:gosec // validated: size ≤ 100, page ≤ 1e6
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Transaction, 0, len(rows))
	for _, x := range rows {
		out = append(out, header(x).transaction())
	}
	return r.withItems(ctx, householdID, out)
}

// Totals counts all matching transactions and sums their spending and income
// (SRS-INC-004: totals are expenses only).
func (r *Transactions) Totals(ctx context.Context, householdID ids.ID, f domain.Filter) (int, money.IDR, money.IDR, error) {
	from, to, cat, pattern := filterArgs(f)
	x, err := r.q(ctx).CountTransactions(ctx, sqlc.CountTransactionsParams{HouseholdID: householdID, FromDate: from, ToDate: to, CategoryID: cat, Pattern: pattern, Type: text(f.Type)})
	return int(x.Items), money.IDR(x.Total), money.IDR(x.Income), err
}

// DayTotals groups the matching transactions of days by date.
func (r *Transactions) DayTotals(ctx context.Context, householdID ids.ID, f domain.Filter, days []calendar.Date) ([]app.GroupTotal, error) {
	from, to, cat, pattern := filterArgs(f)
	ds := make([]pgtype.Date, 0, len(days))
	for _, d := range days {
		ds = append(ds, date(d))
	}
	rows, err := r.q(ctx).DayTotals(ctx, sqlc.DayTotalsParams{HouseholdID: householdID, FromDate: from, ToDate: to, CategoryID: cat, Pattern: pattern, Type: text(f.Type), Days: ds})
	if err != nil {
		return nil, err
	}
	out := make([]app.GroupTotal, 0, len(rows))
	for _, x := range rows {
		out = append(out, app.GroupTotal{Key: dateOf(x.Day).String(), Count: int(x.Items), Total: money.IDR(x.Total)})
	}
	return out, nil
}

// MonthTotals groups the matching transactions of periods by month.
func (r *Transactions) MonthTotals(ctx context.Context, householdID ids.ID, f domain.Filter, periods []string) ([]app.GroupTotal, error) {
	from, to, cat, pattern := filterArgs(f)
	rows, err := r.q(ctx).MonthTotals(ctx, sqlc.MonthTotalsParams{HouseholdID: householdID, FromDate: from, ToDate: to, CategoryID: cat, Pattern: pattern, Type: text(f.Type), Periods: periods})
	if err != nil {
		return nil, err
	}
	out := make([]app.GroupTotal, 0, len(rows))
	for _, x := range rows {
		out = append(out, app.GroupTotal{Key: x.Period, Count: int(x.Items), Total: money.IDR(x.Total)})
	}
	return out, nil
}

func (r *Transactions) one(ctx context.Context, householdID ids.ID, h header, err error) (domain.Transaction, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Transaction{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Transaction{}, err
	}
	ts, err := r.withItems(ctx, householdID, []domain.Transaction{h.transaction()})
	if err != nil {
		return domain.Transaction{}, err
	}
	return ts[0], nil
}

// Get returns one transaction that is not deleted.
func (r *Transactions) Get(ctx context.Context, householdID, id ids.ID) (domain.Transaction, error) {
	x, err := r.q(ctx).GetTransaction(ctx, sqlc.GetTransactionParams{ID: id, HouseholdID: householdID})
	return r.one(ctx, householdID, header(x), err)
}

// ForUpdate locks one transaction that is not deleted.
func (r *Transactions) ForUpdate(ctx context.Context, householdID, id ids.ID) (domain.Transaction, error) {
	x, err := r.q(ctx).GetTransactionForUpdate(ctx, sqlc.GetTransactionForUpdateParams{ID: id, HouseholdID: householdID})
	return r.one(ctx, householdID, header(x), err)
}

// Update saves the header if the version still matches, and rewrites items when asked.
func (r *Transactions) Update(ctx context.Context, t domain.Transaction, expectedVersion int, replaceItems bool) (bool, error) {
	q := r.q(ctx)
	n, err := q.UpdateTransaction(ctx, sqlc.UpdateTransactionParams{
		ID: t.ID, HouseholdID: t.HouseholdID, CategoryID: t.CategoryID, TransactionDate: date(t.Date),
		Description: text(t.Description), Notes: text(t.Notes), TotalAmount: t.Total.Int64(), ItemCount: int16(len(t.Items)), //nolint:gosec // 1–100 items
		UpdatedBy: t.UpdatedBy, UpdatedAt: ts(t.UpdatedAt), Version: int32(expectedVersion), //nolint:gosec // versions stay small
	})
	if err != nil || n == 0 {
		return false, err
	}
	if !replaceItems {
		return true, nil
	}
	if err := q.DeleteItems(ctx, sqlc.DeleteItemsParams{TransactionID: t.ID, HouseholdID: t.HouseholdID}); err != nil {
		return false, err
	}
	for _, it := range t.Items {
		if err := q.InsertItem(ctx, sqlc.InsertItemParams{
			ID: it.ID, TransactionID: t.ID, HouseholdID: t.HouseholdID, Position: int16(it.Position), Name: it.Name, //nolint:gosec // position ≤ 100
			Quantity: it.Quantity.String(), Unit: it.Unit, PriceBasis: it.PriceBasis, UnitPrice: it.UnitPrice.Int64(),
			Subtotal: it.Subtotal.Int64(), CreatedAt: ts(t.UpdatedAt),
		}); err != nil {
			return false, err
		}
	}
	return true, nil
}

// SoftDelete sets deleted_at and deleted_by (SRS-TRX-009).
func (r *Transactions) SoftDelete(ctx context.Context, householdID, id, by ids.ID, at time.Time) error {
	return r.q(ctx).SoftDeleteTransaction(ctx, sqlc.SoftDeleteTransactionParams{ID: id, HouseholdID: householdID, DeletedAt: ts(at), DeletedBy: pgtype.UUID{Bytes: by, Valid: true}})
}

// ItemUses returns the items of live transactions since a date, newest first (SRS-TRX-014).
func (r *Transactions) ItemUses(ctx context.Context, householdID ids.ID, since calendar.Date) ([]domain.ItemUse, error) {
	rows, err := r.q(ctx).SuggestionRows(ctx, sqlc.SuggestionRowsParams{HouseholdID: householdID, Since: date(since)})
	if err != nil {
		return nil, err
	}
	out := make([]domain.ItemUse, 0, len(rows))
	for _, x := range rows {
		out = append(out, domain.ItemUse{Name: x.Name, CategoryID: x.CategoryID, Subtotal: money.IDR(x.Subtotal)})
	}
	return out, nil
}

// SpendingByDay sums live transactions per day (uses ix_transactions_household_date).
func (r *Transactions) SpendingByDay(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]app.DaySpending, error) {
	rows, err := r.q(ctx).SpendingByDay(ctx, sqlc.SpendingByDayParams{HouseholdID: householdID, FromDate: date(from), ToDate: date(to)})
	if err != nil {
		return nil, err
	}
	out := make([]app.DaySpending, 0, len(rows))
	for _, x := range rows {
		out = append(out, app.DaySpending{Date: dateOf(x.Day), Amount: money.IDR(x.Total)})
	}
	return out, nil
}

func categoryRef(id ids.ID, name string, icon, color pgtype.Text, archivedAt pgtype.Timestamptz) app.CategoryRef {
	return app.CategoryRef{ID: id, Name: name, Icon: textPtr(icon), Color: textPtr(color), Archived: archivedAt.Valid}
}

// SpendingByCategory sums live transactions per category (uses ix_transactions_household_category_date).
func (r *Transactions) SpendingByCategory(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]app.CategorySpending, error) {
	rows, err := r.q(ctx).SpendingByCategory(ctx, sqlc.SpendingByCategoryParams{HouseholdID: householdID, FromDate: date(from), ToDate: date(to)})
	if err != nil {
		return nil, err
	}
	out := make([]app.CategorySpending, 0, len(rows))
	for _, x := range rows {
		out = append(out, app.CategorySpending{Category: categoryRef(x.ID, x.Name, x.Icon, x.Color, x.ArchivedAt), Amount: money.IDR(x.Total)})
	}
	return out, nil
}

// Recent lists the latest live transactions on or before upTo (uses ix_transactions_household_date).
func (r *Transactions) Recent(ctx context.Context, householdID ids.ID, upTo calendar.Date, limit int) ([]app.Summary, error) {
	rows, err := r.q(ctx).RecentTransactions(ctx, sqlc.RecentTransactionsParams{HouseholdID: householdID, UpTo: date(upTo), RowLimit: int32(limit)}) //nolint:gosec // limit is a small constant
	if err != nil {
		return nil, err
	}
	out := make([]app.Summary, 0, len(rows))
	for _, x := range rows {
		out = append(out, app.Summary{
			ID: x.ID, Date: dateOf(x.TransactionDate), Category: categoryRef(x.CategoryID, x.CategoryName, x.Icon, x.Color, x.ArchivedAt),
			Total: money.IDR(x.TotalAmount), ItemCount: int(x.ItemCount), Description: textPtr(x.Description), FirstItem: x.FirstItem,
			CreatedBy: x.CreatedBy,
		})
	}
	return out, nil
}

// TopItems groups live items by name ignoring case (ix_items_household_name).
func (r *Transactions) TopItems(ctx context.Context, householdID ids.ID, from, to calendar.Date, limit int) ([]app.ItemSpending, error) {
	rows, err := r.q(ctx).TopItems(ctx, sqlc.TopItemsParams{HouseholdID: householdID, FromDate: date(from), ToDate: date(to), RowLimit: int32(limit)}) //nolint:gosec // limit is clamped to 1..20
	if err != nil {
		return nil, err
	}
	out := make([]app.ItemSpending, 0, len(rows))
	for _, x := range rows {
		out = append(out, app.ItemSpending{Name: x.Name, Amount: money.IDR(x.Total), Times: int(x.Times)})
	}
	return out, nil
}

// History returns the item rows of live transactions since since, newest first
// (SRS-PRS-009; uses ix_transactions_household_date).
func (r *Transactions) History(ctx context.Context, householdID ids.ID, since calendar.Date) ([]domain.HistoryRow, error) {
	rows, err := r.q(ctx).HistoryRows(ctx, sqlc.HistoryRowsParams{HouseholdID: householdID, Since: date(since)})
	if err != nil {
		return nil, err
	}
	out := make([]domain.HistoryRow, 0, len(rows))
	for _, x := range rows {
		out = append(out, domain.HistoryRow{Name: x.Name, Unit: x.Unit, UnitPrice: money.IDR(x.UnitPrice), CategoryID: x.CategoryID, Date: dateOf(x.TransactionDate)})
	}
	return out, nil
}

// LastCategory returns the category of the user's most recent live transaction, or nil.
func (r *Transactions) LastCategory(ctx context.Context, householdID, userID ids.ID) (*ids.ID, error) {
	rows, err := r.q(ctx).LastCategoryOf(ctx, sqlc.LastCategoryOfParams{HouseholdID: householdID, UserID: userID})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	id := rows[0]
	return &id, nil
}

// LastIncomeCategory returns the category of the user's most recent live income, or nil.
func (r *Transactions) LastIncomeCategory(ctx context.Context, householdID, userID ids.ID) (*ids.ID, error) {
	rows, err := r.q(ctx).LastIncomeCategoryOf(ctx, sqlc.LastIncomeCategoryOfParams{HouseholdID: householdID, UserID: userID})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	id := rows[0]
	return &id, nil
}

// IncomeTotal sums live income dated from..to (uses ix_transactions_household_date).
func (r *Transactions) IncomeTotal(ctx context.Context, householdID ids.ID, from, to calendar.Date) (money.IDR, error) {
	v, err := r.q(ctx).IncomeTotal(ctx, sqlc.IncomeTotalParams{HouseholdID: householdID, FromDate: date(from), ToDate: date(to)})
	return money.IDR(v), err
}

// PreviousPrices returns, per item ID, the previous purchase of the same name and unit
// (BR-031 rule 1). Items without one are absent.
func (r *Transactions) PreviousPrices(ctx context.Context, householdID ids.ID, itemIDs []ids.ID) (map[ids.ID]domain.PricePoint, error) {
	out := map[ids.ID]domain.PricePoint{}
	if len(itemIDs) == 0 {
		return out, nil
	}
	rows, err := r.q(ctx).PreviousPrices(ctx, sqlc.PreviousPricesParams{HouseholdID: householdID, ItemIds: itemIDs})
	if err != nil {
		return nil, err
	}
	for _, x := range rows {
		out[x.ItemID] = domain.PricePoint{UnitPrice: money.IDR(x.UnitPrice), Date: dateOf(x.TransactionDate)}
	}
	return out, nil
}

// PriceChanges runs BR-031 rule 5 over a range (PriceChangesInRange).
func (r *Transactions) PriceChanges(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]app.RangePriceChange, error) {
	rows, err := r.q(ctx).PriceChangesInRange(ctx, sqlc.PriceChangesInRangeParams{HouseholdID: householdID, DateFrom: date(from), DateTo: date(to)})
	if err != nil {
		return nil, err
	}
	out := make([]app.RangePriceChange, 0, len(rows))
	for _, x := range rows {
		out = append(out, app.RangePriceChange{
			Name: x.Name, Unit: x.Unit, Previous: money.IDR(x.PreviousUnitPrice), PreviousDate: dateOf(x.PreviousDate),
			Current: money.IDR(x.CurrentUnitPrice), CurrentDate: dateOf(x.CurrentDate),
		})
	}
	return out, nil
}

// FindDuplicate runs FindDuplicate (BR-021); names are lower case, distinct and sorted.
func (r *Transactions) FindDuplicate(ctx context.Context, householdID ids.ID, day calendar.Date, total money.IDR, names []string) (app.Summary, error) {
	x, err := r.q(ctx).FindDuplicate(ctx, sqlc.FindDuplicateParams{HouseholdID: householdID, Day: date(day), Total: int64(total), Names: names})
	if errors.Is(err, pgx.ErrNoRows) {
		return app.Summary{}, app.ErrNotFound
	}
	if err != nil {
		return app.Summary{}, err
	}
	return app.Summary{ID: x.ID, Date: day, Total: money.IDR(x.TotalAmount), Description: textPtr(x.Description), FirstItem: x.FirstItem}, nil
}
