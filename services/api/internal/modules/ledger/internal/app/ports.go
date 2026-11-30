// Package app holds the ledger use cases. Each use case owns its transaction through
// UnitOfWork; infrastructure is reached only through these ports.
package app

import (
	"context"
	"errors"
	"time"

	"lumbung/services/api/internal/kernel/ids"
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
}

// UnitOfWork runs fn in one database transaction (joining an outer one if present).
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// Clock returns the current instant.
type Clock interface{ Now() time.Time }

// Deps are the ports shared by all use cases.
type Deps struct {
	UoW        UnitOfWork
	Categories CategoryRepo
	Clock      Clock
}
