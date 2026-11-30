package domain

import (
	"strings"
	"testing"

	"lumbung/services/api/internal/kernel/apperr"
)

func code(e *apperr.FieldError) string {
	if e == nil {
		return ""
	}
	return e.Code
}

// PRD FR-07, SRS-CAT-001, AC-003-2: nine defaults with unique names and sort orders.
func TestDefaultCategories(t *testing.T) {
	t.Parallel()
	if len(DefaultCategories) != 9 {
		t.Fatalf("defaults = %d; want 9", len(DefaultCategories))
	}
	names := map[string]bool{}
	for i, c := range DefaultCategories {
		if !c.IsDefault || c.SortOrder != i+1 || c.Icon == nil || c.Color == nil || names[strings.ToLower(c.Name)] {
			t.Errorf("default %d = %+v", i, c)
		}
		names[strings.ToLower(c.Name)] = true
	}
	if DefaultCategories[0].Name != "Makan & Minum" || DefaultCategories[8].Name != "Lainnya" {
		t.Fatal("order must follow PRD FR-07")
	}
}

func TestNormalizeCategoryName(t *testing.T) {
	t.Parallel()
	tests := []struct{ in, want, code string }{
		{"  Jajan   Anak ", "Jajan Anak", ""},
		{"A", "A", ""},
		{"", "", "required"},
		{"   ", "", "required"},
		{strings.Repeat("é", 100), strings.Repeat("é", 100), ""},
		{strings.Repeat("x", 101), "", "too_long"},
	}
	for _, tt := range tests {
		got, err := NormalizeCategoryName("name", tt.in)
		if got != tt.want || code(err) != tt.code {
			t.Errorf("NormalizeCategoryName(%q) = %q, %q; want %q, %q", tt.in, got, code(err), tt.want, tt.code)
		}
	}
}

func TestOptionalAndSortOrder(t *testing.T) {
	t.Parallel()
	s := func(v string) *string { return &v }
	if v, err := NormalizeIcon(s(" bus ")); err != nil || *v != "bus" {
		t.Fatalf("icon = %v, %v", v, err)
	}
	if v, err := NormalizeIcon(s("  ")); err != nil || v != nil {
		t.Fatal("blank icon becomes nil")
	}
	if v, err := NormalizeColor(nil); err != nil || v != nil {
		t.Fatal("nil stays nil")
	}
	if _, err := NormalizeColor(s(strings.Repeat("#", 21))); code(err) != "too_long" {
		t.Fatal("color over 20")
	}
	if ValidateSortOrder("sort_order", 0) != nil || ValidateSortOrder("sort_order", 999) != nil || code(ValidateSortOrder("sort_order", 1000)) != "out_of_range" || code(ValidateSortOrder("sort_order", -1)) != "out_of_range" {
		t.Fatal("sort order 0–999")
	}
	if Collect(nil) != nil || Collect(&apperr.FieldError{Field: "name", Code: "required"}) == nil {
		t.Fatal("Collect")
	}
	if e, _ := apperr.As(CategoryNameTaken()); e.Code != "category_name_taken" {
		t.Fatal("name taken code")
	}
	if (Category{}).Archived() {
		t.Fatal("not archived by default")
	}
}
