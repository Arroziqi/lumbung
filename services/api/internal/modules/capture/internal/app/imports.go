package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"lumbung/services/api/internal/kernel/actor"
	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/modules/capture/internal/domain/importing"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
	"lumbung/services/api/internal/modules/capture/internal/domain/sheet"
)

// ImportTTL is how long an upload is held (SRS-IMP-011).
const ImportTTL = 24 * time.Hour

// Import source kinds.
const (
	KindCSV      = "csv"
	KindXLSX     = "xlsx"
	KindPaste    = "paste"    // a pasted spreadsheet range (SRS-IMP-001)
	KindWhatsApp = "whatsapp" // a pasted WhatsApp export with several messages (BR-030)
)

var (
	// ErrNotFound is returned by repositories when no row matches.
	ErrNotFound = errors.New("capture: not found")
	// ErrNoSheet is returned by Readers for a sheet index the file does not have.
	ErrNoSheet = errors.New("capture: no such sheet")
)

// Import is an import in progress: the creator's upload, held until it expires.
type Import struct {
	ID          ids.ID
	HouseholdID ids.ID
	CreatedBy   ids.ID
	Kind        string
	Content     []byte
	SHA256      [32]byte
	CreatedAt   time.Time
	ExpiresAt   time.Time
}

// ImportRepo stores imports in progress.
type ImportRepo interface {
	Create(ctx context.Context, im Import) error
	// Get returns the creator's import that has not expired at now, or ErrNotFound.
	Get(ctx context.Context, householdID, userID, id ids.ID, now time.Time) (Import, error)
	// GetForUpdate is Get with a row lock held until the transaction ends.
	GetForUpdate(ctx context.Context, householdID, userID, id ids.ID, now time.Time) (Import, error)
	// Delete deletes an import with its upload (SRS-IMP-011).
	Delete(ctx context.Context, householdID, id ids.ID) error
	// DeleteExpired deletes the imports of every household that expired at now.
	DeleteExpired(ctx context.Context, now time.Time) (int64, error)
}

// Source is a table read from an upload.
type Source struct {
	Sheets   []string // XLSX sheet names; empty for other kinds
	Date1904 bool
	Table    sheet.Table
}

// Readers read uploads (capture/internal/adapters/xlsx and delimited, wired in
// module.go). Errors are sheet.LimitError, sheet.ErrUnreadable or ErrNoSheet.
type Readers interface {
	Read(kind string, content []byte, sheetIndex int) (Source, error)
}

// UnitOfWork runs fn in one database transaction.
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// ImportView is what start and get return: the source and the mapping step.
type ImportView struct {
	Import    Import
	Sheets    []string
	Sheet     int
	Layout    *importing.Layout // nil for a WhatsApp export
	Messages  int               // WhatsApp messages; 0 otherwise
	Duplicate *ImportRecord     // the latest confirmed import of the same content (SRS-IMP-008)
}

// kindOf decides the kind of an upload from its media type and first bytes: text/plain
// is pasted text, a ZIP archive is XLSX, anything else is read as CSV.
func kindOf(mediaType string, body []byte) string {
	switch {
	case strings.EqualFold(mediaType, "text/plain"):
		if parser.MessageCount(string(body)) >= 2 {
			return KindWhatsApp
		}
		return KindPaste
	case bytes.HasPrefix(body, []byte("PK\x03\x04")):
		return KindXLSX
	default:
		return KindCSV
	}
}

// sourceError maps reader and limit errors to 422 on field (SRS-IMP-002, 003).
func sourceError(field string, err error) error {
	var le *sheet.LimitError
	switch {
	case errors.As(err, &le):
		code := map[string]string{sheet.LimitFile: "too_large", sheet.LimitRows: "too_many_rows", sheet.LimitColumns: "too_many_columns"}[le.Limit]
		return apperr.Validation(apperr.FieldError{Field: field, Code: code})
	case errors.Is(err, sheet.ErrNotUTF8):
		return apperr.Validation(apperr.FieldError{Field: field, Code: "not_utf8"})
	case errors.Is(err, sheet.ErrUnreadable):
		return apperr.Validation(apperr.FieldError{Field: field, Code: "unreadable"})
	}
	return err
}

// view reads sheetIndex of im and proposes its mapping.
func view(r Readers, im Import, sheetIndex int, field string) (ImportView, Source, error) {
	v := ImportView{Import: im, Sheet: sheetIndex, Sheets: []string{}}
	if im.Kind == KindWhatsApp {
		if sheetIndex != 0 {
			return ImportView{}, Source{}, apperr.Validation(apperr.FieldError{Field: "sheet", Code: "out_of_range"})
		}
		v.Messages = parser.MessageCount(string(im.Content))
		return v, Source{}, nil
	}
	if im.Kind != KindXLSX && sheetIndex != 0 {
		return ImportView{}, Source{}, apperr.Validation(apperr.FieldError{Field: "sheet", Code: "out_of_range"})
	}
	src, err := r.Read(im.Kind, im.Content, sheetIndex)
	if err != nil {
		if errors.Is(err, ErrNoSheet) {
			return ImportView{}, Source{}, apperr.Validation(apperr.FieldError{Field: "sheet", Code: "out_of_range"})
		}
		return ImportView{}, Source{}, sourceError(field, err)
	}
	l, err := importing.Propose(src.Table)
	if err != nil {
		return ImportView{}, Source{}, sourceError(field, err)
	}
	if len(src.Table.Rows) == 0 || l.DataRows == 0 {
		return ImportView{}, Source{}, apperr.Validation(apperr.FieldError{Field: field, Code: "no_rows"})
	}
	if src.Sheets != nil {
		v.Sheets = src.Sheets
	}
	v.Layout = &l
	return v, src, nil
}

// StartImport reads an upload or pasted text and holds it for 24 hours (SRS-IMP-001..004,
// 011). Any member. Nothing is recorded.
type StartImport struct {
	Repo    ImportRepo
	Records RecordRepo
	Readers Readers
	UoW     UnitOfWork
	Clock   Clock
	NewID   func() ids.ID
}

// Execute checks the body, decides its kind, reads the first sheet and stores the import.
func (uc StartImport) Execute(ctx context.Context, a actor.Actor, mediaType string, body []byte) (ImportView, error) {
	switch {
	case len(bytes.TrimSpace(body)) == 0:
		return ImportView{}, apperr.Validation(apperr.FieldError{Field: "source", Code: "required"})
	case len(body) > sheet.MaxFileBytes:
		return ImportView{}, sourceError("source", &sheet.LimitError{Limit: sheet.LimitFile, Max: sheet.MaxFileBytes})
	}
	kind := kindOf(mediaType, body)
	if kind == KindPaste || kind == KindWhatsApp {
		if !utf8.Valid(body) {
			return ImportView{}, sourceError("source", sheet.ErrNotUTF8)
		}
	}
	now := uc.Clock.Now()
	im := Import{
		ID: uc.NewID(), HouseholdID: a.HouseholdID, CreatedBy: a.UserID, Kind: kind, Content: body,
		SHA256: sha256.Sum256(body), CreatedAt: now, ExpiresAt: now.Add(ImportTTL),
	}
	v, _, err := view(uc.Readers, im, 0, "source")
	if kind == KindXLSX && isCode(err, "no_rows") {
		// An empty first sheet: start on the first sheet with data (SRS-IMP-002).
		src, _ := uc.Readers.Read(kind, body, 0)
		for i := 1; i < len(src.Sheets) && isCode(err, "no_rows"); i++ {
			v, _, err = view(uc.Readers, im, i, "source")
		}
	}
	if err != nil {
		return ImportView{}, err
	}
	err = uc.UoW.Do(ctx, func(ctx context.Context) error {
		if _, err := uc.Repo.DeleteExpired(ctx, now); err != nil {
			return err
		}
		return uc.Repo.Create(ctx, im)
	})
	if err != nil {
		return ImportView{}, err
	}
	v.Duplicate, err = duplicate(ctx, uc.Records, a, im)
	return v, err
}

// GetImport returns the creator's import with the mapping step of one sheet.
type GetImport struct {
	Repo    ImportRepo
	Records RecordRepo
	Readers Readers
	Clock   Clock
}

// Execute loads the import (404 when missing, expired or someone else's).
func (uc GetImport) Execute(ctx context.Context, a actor.Actor, id ids.ID, sheetIndex int) (ImportView, error) {
	im, err := load(ctx, uc.Repo, a, id, uc.Clock.Now())
	if err != nil {
		return ImportView{}, err
	}
	v, _, err := view(uc.Readers, im, sheetIndex, "sheet")
	if err != nil {
		return ImportView{}, err
	}
	v.Duplicate, err = duplicate(ctx, uc.Records, a, im)
	return v, err
}

func load(ctx context.Context, repo ImportRepo, a actor.Actor, id ids.ID, now time.Time) (Import, error) {
	im, err := repo.Get(ctx, a.HouseholdID, a.UserID, id, now)
	if errors.Is(err, ErrNotFound) {
		return Import{}, apperr.NotFound()
	}
	return im, err
}

// PreviewCmd is the mapping step's result.
type PreviewCmd struct {
	Sheet       int
	Mapping     []string       // required except for a WhatsApp export
	DefaultDate *calendar.Date // nil = today (SRS-IMP-009)
	Edits       importing.Edits
}

// PreviewImport builds the check step (SRS-IMP-005, 006): groups, issues, totals, with
// the user's edits. Nothing is stored.
type PreviewImport struct {
	Repo    ImportRepo
	Records RecordRepo
	Readers Readers
	History Histories
	Clock   Clock
}

// Execute validates the command, reads the sheet and builds the preview against the
// history snapshot and today in the household timezone.
func (uc PreviewImport) Execute(ctx context.Context, a actor.Actor, id ids.ID, cmd PreviewCmd) (ImportView, importing.Preview, error) {
	now := uc.Clock.Now()
	im, err := load(ctx, uc.Repo, a, id, now)
	if err != nil {
		return ImportView{}, importing.Preview{}, err
	}
	v, p, _, err := build(ctx, uc.Readers, uc.History, a, im, cmd, now)
	if err != nil {
		return ImportView{}, importing.Preview{}, err
	}
	v.Duplicate, err = duplicate(ctx, uc.Records, a, im)
	return v, p, err
}

// build reads the import with the command and returns the preview and today.
func build(ctx context.Context, r Readers, hist Histories, a actor.Actor, im Import, cmd PreviewCmd, now time.Time) (ImportView, importing.Preview, calendar.Date, error) {
	loc := a.Timezone
	if loc == nil {
		loc = time.UTC
	}
	today := calendar.Today(now, loc)
	def := today
	fail := func(err error) (ImportView, importing.Preview, calendar.Date, error) {
		return ImportView{}, importing.Preview{}, today, err
	}
	if cmd.DefaultDate != nil {
		def = *cmd.DefaultDate
		switch {
		case def.After(today):
			return fail(apperr.Validation(apperr.FieldError{Field: "default_date", Code: "date_in_future"}))
		case def.Before(calendar.NewDate(2000, time.January, 1)):
			return fail(apperr.Validation(apperr.FieldError{Field: "default_date", Code: "date_too_old"}))
		}
	}
	v, src, err := view(r, im, cmd.Sheet, "sheet")
	if err != nil {
		return fail(err)
	}
	if v.Layout != nil {
		if err := importing.CheckMapping(cmd.Mapping, src.Table.Width); err != nil {
			return fail(mappingError(err))
		}
	}
	h, err := hist.Snapshot(ctx, a.HouseholdID, a.UserID, today.AddDays(-HistoryWindowDays))
	if err != nil {
		return fail(err)
	}
	var p importing.Preview
	if v.Layout == nil {
		p, err = importing.WhatsApp(string(im.Content), today, h, cmd.Edits)
	} else {
		p, err = importing.BuildPreview(src.Table, *v.Layout, importing.Options{
			Mapping: cmd.Mapping, DefaultDate: def, Ref: today, Date1904: src.Date1904, History: h, Edits: cmd.Edits,
		})
	}
	if err != nil {
		return fail(editError(err))
	}
	return v, p, today, nil
}

func editError(err error) error {
	fe := map[error]apperr.FieldError{
		importing.ErrEditRow:    {Field: "edits", Code: "unknown_row"},
		importing.ErrEditColumn: {Field: "fixes", Code: "invalid_format"},
		importing.ErrJoinDates:  {Field: "joins", Code: "dates_differ"},
		importing.ErrEditKind:   {Field: "edits", Code: "not_supported"},
	}[err]
	return apperr.Validation(fe)
}

func mappingError(err error) error {
	code := map[error]string{
		importing.ErrMappingWidth:     "invalid_format",
		importing.ErrMappingUnknown:   "invalid_format",
		importing.ErrMappingDuplicate: "duplicate_column",
		importing.ErrMappingName:      "name_required",
		importing.ErrMappingPrice:     "price_required",
	}[err]
	return apperr.Validation(apperr.FieldError{Field: "mapping", Code: code})
}

// isCode reports a 422 whose first field error has code.
func isCode(err error, code string) bool {
	e, ok := apperr.As(err)
	return ok && len(e.Fields) > 0 && e.Fields[0].Code == code
}
