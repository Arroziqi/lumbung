// Package app holds the ledger use cases. Each use case owns its transaction through
// UnitOfWork; infrastructure is reached only through these ports.
package app

import (
	"context"
	"errors"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/ledger/internal/domain"
)

var (
	// ErrNotFound is returned by repositories when no row matches.
	ErrNotFound = errors.New("ledger: not found")
	// ErrNameTaken is returned when an active category with the same name exists.
	ErrNameTaken = errors.New("ledger: category name taken")
)

// CategoryRepo stores categories; every call is scoped to one household (BR-001).
type CategoryRepo interface {
	Create(ctx context.Context, c domain.Category, now time.Time) error
	// List returns categories of a kind ("" = both kinds).
	List(ctx context.Context, householdID ids.ID, includeArchived bool, kind string) ([]domain.Category, error)
	ForUpdate(ctx context.Context, householdID, categoryID ids.ID) (domain.Category, error)
	Update(ctx context.Context, c domain.Category, now time.Time) error
	Archive(ctx context.Context, householdID, categoryID ids.ID, now time.Time) error
	Count(ctx context.Context, householdID ids.ID) (int, error)
	// ForShare reads one category and locks it against a concurrent archive.
	ForShare(ctx context.Context, householdID, categoryID ids.ID) (domain.Category, error)
}

// TransactionRepo stores transactions with their items; every call is household-scoped.
type TransactionRepo interface {
	// Insert stores the header and its items (one database transaction, SRS-TRX-006).
	Insert(ctx context.Context, t domain.Transaction) error
	// List returns one page of the history, newest first, with items (SRS-TRX-011).
	List(ctx context.Context, householdID ids.ID, f domain.Filter) ([]domain.Transaction, error)
	// Totals counts and sums all transactions matching f.
	// Totals counts matches and sums their spending (expenses) and income separately.
	Totals(ctx context.Context, householdID ids.ID, f domain.Filter) (count int, total, income money.IDR, err error)
	// DayTotals and MonthTotals group the matching transactions of the given days/periods.
	DayTotals(ctx context.Context, householdID ids.ID, f domain.Filter, days []calendar.Date) ([]GroupTotal, error)
	MonthTotals(ctx context.Context, householdID ids.ID, f domain.Filter, periods []string) ([]GroupTotal, error)
	// Get returns one transaction that is not deleted, with items, or ErrNotFound.
	Get(ctx context.Context, householdID, id ids.ID) (domain.Transaction, error)
	// ForUpdate locks one transaction that is not deleted, with items, or ErrNotFound.
	ForUpdate(ctx context.Context, householdID, id ids.ID) (domain.Transaction, error)
	// Update saves t if its stored version is still expectedVersion (false otherwise).
	// When replaceItems is set, the items are rewritten (SRS-TRX-008).
	Update(ctx context.Context, t domain.Transaction, expectedVersion int, replaceItems bool) (bool, error)
	SoftDelete(ctx context.Context, householdID, id, by ids.ID, at time.Time) error
	// ItemUses returns the items of live transactions dated on or after since, newest first.
	ItemUses(ctx context.Context, householdID ids.ID, since calendar.Date) ([]domain.ItemUse, error)
	// SpendingByDay sums live transactions per day in from..to (days without spending are absent).
	SpendingByDay(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]DaySpending, error)
	// SpendingByCategory sums live transactions per category in from..to, largest first
	// (ties by name); categories without spending are absent.
	SpendingByCategory(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]CategorySpending, error)
	// Recent returns up to limit live transactions dated on or before upTo, newest first.
	Recent(ctx context.Context, householdID ids.ID, upTo calendar.Date, limit int) ([]Summary, error)
	// TopItems returns up to limit item names (grouped ignoring case) by spend in from..to.
	TopItems(ctx context.Context, householdID ids.ID, from, to calendar.Date, limit int) ([]ItemSpending, error)
	// FindDuplicate returns the latest live transaction on day with total and exactly the
	// item names (lower case, distinct, sorted), or ErrNotFound (BR-021).
	FindDuplicate(ctx context.Context, householdID ids.ID, day calendar.Date, total money.IDR, names []string) (Summary, error)
	// PriceChanges lists BR-031 rule 5 changes of items bought in from..to, unordered.
	PriceChanges(ctx context.Context, householdID ids.ID, from, to calendar.Date) ([]RangePriceChange, error)
	// History returns the item rows of live transactions since since, newest first (SRS-PRS-009).
	History(ctx context.Context, householdID ids.ID, since calendar.Date) ([]domain.HistoryRow, error)
	// LastCategory returns the category of the user's most recent live transaction, or nil.
	LastCategory(ctx context.Context, householdID, userID ids.ID) (*ids.ID, error)
	// LastIncomeCategory returns the category of the user's most recent live income, or nil.
	LastIncomeCategory(ctx context.Context, householdID, userID ids.ID) (*ids.ID, error)
	// IncomeTotal sums live income dated from..to (SRS-INC-006).
	IncomeTotal(ctx context.Context, householdID ids.ID, from, to calendar.Date) (money.IDR, error)
	// PreviousPrices returns the previous purchase per item ID (BR-031 rule 1).
	PreviousPrices(ctx context.Context, householdID ids.ID, itemIDs []ids.ID) (map[ids.ID]domain.PricePoint, error)
}

// PriceChange is an item's change against its previous purchase (BR-031).
type PriceChange struct {
	Previous     money.IDR
	PreviousDate calendar.Date
	Change       money.IDR
}

// RangePriceChange is an item's price change over a range (BR-031 rule 5).
type RangePriceChange struct {
	Name, Unit   string
	Previous     money.IDR
	PreviousDate calendar.Date
	Current      money.IDR
	CurrentDate  calendar.Date
}

// Change is Current − Previous (never 0).
func (c RangePriceChange) Change() money.IDR { return c.Current - c.Previous }

// ItemSpending is the spend on one item name in a range (SRS-RPT-003).
type ItemSpending struct {
	Name   string
	Amount money.IDR
	Times  int
}

// CategoryRef is a category as reports show it (archived ones still resolve, SRS-CAT-004).
type CategoryRef struct {
	ID       ids.ID
	Name     string
	Icon     *string
	Color    *string
	Archived bool
}

// CategorySpending is the actual spending of one category (BR-004).
type CategorySpending struct {
	Category CategoryRef
	Amount   money.IDR
}

// Summary is one transaction in a short list (contract TransactionSummary).
type Summary struct {
	ID          ids.ID
	Date        calendar.Date
	Category    CategoryRef
	Total       money.IDR
	ItemCount   int
	Description *string
	FirstItem   string
	CreatedBy   ids.ID
}

// DaySpending is the actual spending of one day (BR-004).
type DaySpending struct {
	Date   calendar.Date
	Amount money.IDR
}

// GroupTotal is a count and sum for one day ("YYYY-MM-DD") or month ("YYYY-MM").
type GroupTotal struct {
	Key   string
	Count int
	Total money.IDR
}

// UserInfo is what members see of a transaction's author (identity.UserDirectory).
type UserInfo struct {
	FullName  string
	AvatarURL *string
}

// Users looks up user details by ID.
type Users interface {
	Users(ctx context.Context, userIDs []ids.ID) (map[ids.ID]UserInfo, error)
}

// Recorded is what subscribers of TransactionRecorded need (SRS-TRX-013).
type Recorded struct {
	HouseholdID, TransactionID, CategoryID, Actor ids.ID
	Date                                          calendar.Date
	Total                                         money.IDR
}

// Publisher publishes ledger events; delivered after commit (SRS-TRX-013).
type Publisher interface {
	TransactionRecorded(ctx context.Context, e Recorded) error
	TransactionChanged(ctx context.Context, e Changed) error
	TransactionDeleted(ctx context.Context, e Recorded) error
}

// Changed is what subscribers of TransactionChanged need (SRS-TRX-013): budgeting
// reconciles both the old and the new date (SRS-BUD-007).
type Changed struct {
	HouseholdID, TransactionID, Actor ids.ID
	OldDate, NewDate                  calendar.Date
	OldTotal, NewTotal                money.IDR
}

// UnitOfWork runs fn in one database transaction (joining an outer one if present).
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// Clock returns the current instant.
type Clock interface{ Now() time.Time }

// Deps are the ports shared by all use cases.
type Deps struct {
	UoW          UnitOfWork
	Categories   CategoryRepo
	Transactions TransactionRepo
	Users        Users
	Events       Publisher
	Clock        Clock
}
