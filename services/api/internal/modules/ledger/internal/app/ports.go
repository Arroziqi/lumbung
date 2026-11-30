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
	List(ctx context.Context, householdID ids.ID, includeArchived bool) ([]domain.Category, error)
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
