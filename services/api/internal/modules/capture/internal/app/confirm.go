package app

import (
	"context"
	"errors"
	"time"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/kernel/quantity"
	"lumbung/services/api/internal/modules/capture/internal/domain/importing"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
)

// MaxDescription is the ledger's description limit (SRS-TRX-002).
const MaxDescription = 255

// ErrDuplicateKey is returned by RecordRepo.Insert when the idempotency key was used.
var ErrDuplicateKey = errors.New("capture: idempotency key already used")

// ImportRecord is the summary kept of a confirmed import (SRS-IMP-008, 011; BR-024).
type ImportRecord struct {
	ID               ids.ID
	HouseholdID      ids.ID
	CreatedBy        ids.ID
	ImportID         ids.ID
	SHA256           [32]byte
	IdempotencyKey   ids.ID
	RowCount         int // rows recorded (skipped rows excluded)
	SkippedCount     int
	TransactionCount int
	Total            money.IDR
	DateFrom, DateTo calendar.Date
	ConfirmedAt      time.Time
}

// RecordRepo stores the summaries of confirmed imports.
type RecordRepo interface {
	// Insert stores a summary; a used (household, user, key) is ErrDuplicateKey.
	Insert(ctx context.Context, r ImportRecord) error
	// ByKey returns the user's summary with that idempotency key, or ErrNotFound.
	ByKey(ctx context.Context, householdID, userID, key ids.ID) (ImportRecord, error)
	// LatestBySHA256 returns the household's latest summary of that content, or ErrNotFound.
	LatestBySHA256(ctx context.Context, householdID ids.ID, sum [32]byte) (ImportRecord, error)
}

// NewItem and NewTransaction are what capture asks the ledger to record
// (ledger.TransactionWriter, adapted in module.go).
type NewItem struct {
	Name      string
	Quantity  quantity.Q
	Unit      string
	UnitPrice *money.IDR // the unit basis
	LineTotal *money.IDR // the total basis
}

// NewTransaction is one transaction to record.
type NewTransaction struct {
	CategoryID  ids.ID
	Date        calendar.Date
	Description string
	Items       []NewItem
}

// Writer records transactions in the caller's unit of work (SRS-TRX-017).
type Writer interface {
	RecordMany(ctx context.Context, a actor.Actor, txs []NewTransaction) ([]ids.ID, error)
}

func duplicate(ctx context.Context, repo RecordRepo, a actor.Actor, im Import) (*ImportRecord, error) {
	r, err := repo.LatestBySHA256(ctx, a.HouseholdID, im.SHA256)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// ConfirmImport records every group of the preview in one database transaction, or none
// (SRS-IMP-007), keeps the summary with the content hash (SRS-IMP-008) and deletes the
// upload (SRS-IMP-011). The same idempotency key returns the first result (BR-024).
type ConfirmImport struct {
	Repo    ImportRepo
	Records RecordRepo
	Readers Readers
	History Histories
	Writer  Writer
	UoW     UnitOfWork
	Clock   Clock
	NewID   func() ids.ID
}

// Execute returns the summary and whether it repeats an earlier confirmation.
func (uc ConfirmImport) Execute(ctx context.Context, a actor.Actor, id, key ids.ID, cmd PreviewCmd) (ImportRecord, bool, error) {
	if r, err := uc.Records.ByKey(ctx, a.HouseholdID, a.UserID, key); err == nil {
		return r, true, nil
	} else if !errors.Is(err, ErrNotFound) {
		return ImportRecord{}, false, err
	}
	now := uc.Clock.Now()
	im, err := load(ctx, uc.Repo, a, id, now)
	if err != nil {
		return ImportRecord{}, false, err
	}
	_, p, _, err := build(ctx, uc.Readers, uc.History, a, im, cmd, now)
	if err != nil {
		return ImportRecord{}, false, err
	}
	switch {
	case len(p.Groups) == 0:
		return ImportRecord{}, false, apperr.Validation(apperr.FieldError{Field: "edits", Code: "no_rows"})
	case p.Blocking():
		return ImportRecord{}, false, apperr.Validation(apperr.FieldError{Field: "groups", Code: "has_issues"})
	}
	txs, rec := plan(p)
	rec.ID, rec.HouseholdID, rec.CreatedBy, rec.ImportID = uc.NewID(), a.HouseholdID, a.UserID, im.ID
	rec.SHA256, rec.IdempotencyKey, rec.ConfirmedAt = im.SHA256, key, now
	err = uc.UoW.Do(ctx, func(ctx context.Context) error {
		// The lock makes a second confirmation of the same import wait, then find it gone.
		if _, err := uc.Repo.GetForUpdate(ctx, a.HouseholdID, a.UserID, id, now); err != nil {
			return err
		}
		if _, err := uc.Writer.RecordMany(ctx, a, txs); err != nil {
			return err
		}
		if err := uc.Records.Insert(ctx, rec); err != nil {
			return err
		}
		return uc.Repo.Delete(ctx, a.HouseholdID, id)
	})
	switch {
	case errors.Is(err, ErrDuplicateKey), errors.Is(err, ErrNotFound):
		// A concurrent confirmation with the same key won, or the import was confirmed.
		if r, err2 := uc.Records.ByKey(ctx, a.HouseholdID, a.UserID, key); err2 == nil {
			return r, true, nil
		}
		if errors.Is(err, ErrNotFound) {
			return ImportRecord{}, false, apperr.NotFound()
		}
		return ImportRecord{}, false, apperr.Conflict("idempotency_key_reused", "the key was used for another import")
	case err != nil:
		return ImportRecord{}, false, err
	}
	return rec, false, nil
}

// plan turns the preview's groups into ledger inputs and the summary counts. Every
// group has a category: a group without one has a blocking issue (BR-019, BR-021).
func plan(p importing.Preview) ([]NewTransaction, ImportRecord) {
	rec := ImportRecord{SkippedCount: p.Skipped, TransactionCount: len(p.Groups), Total: p.Total}
	txs := make([]NewTransaction, 0, len(p.Groups))
	for i, g := range p.Groups {
		d := g.Draft
		desc := d.Description
		if r := []rune(desc); len(r) > MaxDescription {
			desc = string(r[:MaxDescription])
		}
		tx := NewTransaction{CategoryID: *d.CategoryID, Date: d.Date, Description: desc}
		for _, it := range d.Items {
			price := it.Price
			x := NewItem{Name: it.Name, Quantity: it.Qty, Unit: it.Unit}
			if it.Basis == parser.BasisTotal {
				x.LineTotal = &price
			} else {
				x.UnitPrice = &price
			}
			tx.Items = append(tx.Items, x)
		}
		txs = append(txs, tx)
		rec.RowCount += len(g.Rows)
		if i == 0 || d.Date.After(rec.DateTo) {
			rec.DateTo = d.Date
		}
		if i == 0 || d.Date.Before(rec.DateFrom) {
			rec.DateFrom = d.Date
		}
	}
	return txs, rec
}
