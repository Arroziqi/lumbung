// Package domain holds ledger rules. This file: categories (SRS-CAT-001..005).
// Pure: no I/O, no clock.
package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"lumbung/services/api/internal/kernel/apperr"
	"lumbung/services/api/internal/kernel/ids"
)

const (
	maxCategoryName = 100
	maxIcon         = 50
	maxColor        = 20
	maxSortOrder    = 999
)

// Category groups transactions of one household. It is never hard-deleted (SRS-CAT-005).
type Category struct {
	ID          ids.ID
	HouseholdID ids.ID
	Name        string
	Icon        *string
	Color       *string
	SortOrder   int
	IsDefault   bool
	ArchivedAt  *time.Time
	// Kind is KindExpense or KindIncome (SRS-INC-002); "" reads as expense.
	Kind string
}

// Category kinds (MVP 3, SRS-INC-002).
const (
	KindExpense = "expense"
	KindIncome  = "income"
)

// IsIncome reports an income category.
func (c Category) IsIncome() bool { return c.Kind == KindIncome }

// Archived reports whether the category can no longer be chosen (SRS-CAT-004).
func (c Category) Archived() bool { return c.ArchivedAt != nil }

// DefaultCategories is the set every household starts with (PRD FR-07, database schema
// §5). Icons are Lucide names; colors come from design tokens `color.category`.
var DefaultCategories = []Category{
	{Name: "Makan & Minum", Icon: ptr("utensils"), Color: ptr("#EA580C"), SortOrder: 1, IsDefault: true},
	{Name: "Belanja Dapur", Icon: ptr("shopping-basket"), Color: ptr("#16A34A"), SortOrder: 2, IsDefault: true},
	{Name: "Transportasi", Icon: ptr("bus"), Color: ptr("#2563EB"), SortOrder: 3, IsDefault: true},
	{Name: "Kebutuhan Rumah", Icon: ptr("home"), Color: ptr("#9333EA"), SortOrder: 4, IsDefault: true},
	{Name: "Tagihan & Utilitas", Icon: ptr("receipt"), Color: ptr("#A16207"), SortOrder: 5, IsDefault: true},
	{Name: "Kesehatan", Icon: ptr("heart-pulse"), Color: ptr("#0891B2"), SortOrder: 6, IsDefault: true},
	{Name: "Hiburan", Icon: ptr("gamepad-2"), Color: ptr("#DB2777"), SortOrder: 7, IsDefault: true},
	{Name: "Belanja", Icon: ptr("shopping-bag"), Color: ptr("#0D9488"), SortOrder: 8, IsDefault: true},
	{Name: "Lainnya", Icon: ptr("circle-ellipsis"), Color: ptr("#6B7280"), SortOrder: 9, IsDefault: true},
}

// DefaultIncomeCategories are the income categories every household starts with
// (SRS-INC-002; migration 0006 adds them to existing households).
var DefaultIncomeCategories = []Category{
	{Name: "Gaji", Icon: ptr("briefcase"), Color: ptr("#16A34A"), SortOrder: 1, IsDefault: true, Kind: KindIncome},
	{Name: "Usaha", Icon: ptr("store"), Color: ptr("#2563EB"), SortOrder: 2, IsDefault: true, Kind: KindIncome},
	{Name: "Lainnya", Icon: ptr("circle-ellipsis"), Color: ptr("#6B7280"), SortOrder: 3, IsDefault: true, Kind: KindIncome},
}

func ptr(s string) *string { return &s }

// NormalizeCategoryName collapses whitespace and checks 1–100 characters.
func NormalizeCategoryName(field, s string) (string, *apperr.FieldError) {
	s = strings.Join(strings.Fields(s), " ")
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		return "", &apperr.FieldError{Field: field, Code: "required"}
	case n > maxCategoryName:
		return "", &apperr.FieldError{Field: field, Code: "too_long"}
	}
	return s, nil
}

// NormalizeOptional trims an optional icon or color; empty becomes nil.
func NormalizeOptional(field string, s *string, maxLen int) (*string, *apperr.FieldError) {
	if s == nil {
		return nil, nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(v) > maxLen {
		return nil, &apperr.FieldError{Field: field, Code: "too_long"}
	}
	return &v, nil
}

// NormalizeIcon and NormalizeColor apply the contract limits (50 and 20 characters).
func NormalizeIcon(s *string) (*string, *apperr.FieldError) {
	return NormalizeOptional("icon", s, maxIcon)
}
func NormalizeColor(s *string) (*string, *apperr.FieldError) {
	return NormalizeOptional("color", s, maxColor)
}

// ValidateSortOrder checks 0–999.
func ValidateSortOrder(field string, n int) *apperr.FieldError {
	if n < 0 || n > maxSortOrder {
		return &apperr.FieldError{Field: field, Code: "out_of_range"}
	}
	return nil
}

// CategoryNameTaken is SRS-CAT-003: active names are unique per household, ignoring case.
func CategoryNameTaken() error {
	return apperr.Conflict("category_name_taken", "an active category with this name exists")
}

// Collect turns field errors into one validation error, or nil when there are none.
func Collect(errs ...*apperr.FieldError) error {
	var fields []apperr.FieldError
	for _, e := range errs {
		if e != nil {
			fields = append(fields, *e)
		}
	}
	if len(fields) == 0 {
		return nil
	}
	return apperr.Validation(fields...)
}
