package domain

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
)

// History paging (SRS-TRX-011, contract Page/PageSize).
const (
	DefaultPageSize = 20
	MaxPageSize     = 100
	maxQuery        = 100
)

// Filter selects transactions for the history (SRS-TRX-011). Nil fields do not filter.
type Filter struct {
	From, To   *calendar.Date
	CategoryID *ids.ID
	// Type limits to expenses or income (MVP 3), or nil for both.
	Type *string
	// Pattern is a lower-case LIKE pattern for description or item name, or nil.
	Pattern        *string
	Page, PageSize int
}

// FilterInput is the raw query of listTransactions.
type FilterInput struct {
	From, To, CategoryID, Q, Page, PageSize string
	Type                                    string
}

// LikePattern turns a search text into a case-insensitive substring pattern, escaping
// LIKE wildcards so "50%" finds "50%" literally.
func LikePattern(q string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(strings.ToLower(q)) + "%"
}

func intParam(field, s string, def, minV, maxV int) (int, *apperr.FieldError) {
	if s == "" {
		return def, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, &apperr.FieldError{Field: field, Code: "invalid_format"}
	}
	if n < minV || n > maxV {
		return 0, &apperr.FieldError{Field: field, Code: "out_of_range"}
	}
	return n, nil
}

// ParseFilter validates the history query: dates, from ≤ to, category ID, q 1–100
// characters after trimming, page ≥ 1, page_size 1–100 (default 20).
func ParseFilter(in FilterInput) (Filter, error) {
	var f Filter
	var errs []*apperr.FieldError
	date := func(field, s string) *calendar.Date {
		if s == "" {
			return nil
		}
		d, err := calendar.ParseDate(s)
		if err != nil {
			errs = append(errs, &apperr.FieldError{Field: field, Code: "invalid_format"})
			return nil
		}
		return &d
	}
	f.From, f.To = date("from", in.From), date("to", in.To)
	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		errs = append(errs, &apperr.FieldError{Field: "from", Code: "out_of_range"})
	}
	if in.CategoryID != "" {
		id, err := ids.Parse(in.CategoryID)
		if err != nil {
			errs = append(errs, &apperr.FieldError{Field: "category_id", Code: "invalid_format"})
		} else {
			f.CategoryID = &id
		}
	}
	switch in.Type {
	case "":
	case TypeExpense, TypeIncome:
		t := in.Type
		f.Type = &t
	default:
		errs = append(errs, &apperr.FieldError{Field: "type", Code: "invalid_format"})
	}
	if q := strings.TrimSpace(in.Q); q != "" {
		if utf8.RuneCountInString(q) > maxQuery {
			errs = append(errs, &apperr.FieldError{Field: "q", Code: "too_long"})
		} else {
			p := LikePattern(q)
			f.Pattern = &p
		}
	}
	var e *apperr.FieldError
	f.Page, e = intParam("page", in.Page, 1, 1, 1_000_000)
	errs = append(errs, e)
	f.PageSize, e = intParam("page_size", in.PageSize, DefaultPageSize, 1, MaxPageSize)
	errs = append(errs, e)
	return f, Collect(errs...)
}

// TotalPages is ceil(items / pageSize), at least 1 when there are items.
func TotalPages(items, pageSize int) int {
	if items == 0 {
		return 0
	}
	return (items + pageSize - 1) / pageSize
}

// VersionConflict is SRS-TRX-007: the transaction changed since the client read it.
func VersionConflict() error {
	return apperr.Conflict("version_conflict", "the transaction was changed by someone else; reload it")
}
