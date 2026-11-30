package domain

import "testing"

// SRS-TRX-011 query rules.
func TestParseFilter(t *testing.T) {
	t.Parallel()
	f, err := ParseFilter(FilterInput{From: "2026-10-28", To: "2026-11-03", Q: "  Minyak ", PageSize: "50"})
	if err != nil || f.From.String() != "2026-10-28" || f.To.String() != "2026-11-03" || *f.Pattern != "%minyak%" || f.Page != 1 || f.PageSize != 50 || f.CategoryID != nil {
		t.Fatalf("filter = %+v, %v", f, err)
	}
	if f, err := ParseFilter(FilterInput{}); err != nil || f.PageSize != 20 || f.Pattern != nil || f.From != nil {
		t.Fatalf("defaults = %+v, %v", f, err)
	}
	for name, in := range map[string]FilterInput{
		"from after to": {From: "2026-11-04", To: "2026-11-03"},
		"bad date":      {From: "04/11/2026"},
		"bad category":  {CategoryID: "x"},
		"page 0":        {Page: "0"},
		"page text":     {Page: "two"},
		"page size 101": {PageSize: "101"},
		"q too long":    {Q: string(make([]byte, 101))},
	} {
		if _, err := ParseFilter(in); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if _, err := ParseFilter(FilterInput{Q: "   "}); err != nil {
		t.Error("blank q is no filter")
	}
}

func TestLikePatternAndPages(t *testing.T) {
	t.Parallel()
	if got := LikePattern(`Diskon 50%_a\b`); got != `%diskon 50\%\_a\\b%` {
		t.Fatalf("pattern = %q", got)
	}
	for _, c := range [][3]int{{0, 20, 0}, {1, 20, 1}, {20, 20, 1}, {21, 20, 2}, {45, 20, 3}} {
		if got := TotalPages(c[0], c[1]); got != c[2] {
			t.Errorf("TotalPages(%d, %d) = %d; want %d", c[0], c[1], got, c[2])
		}
	}
	if errCode := VersionConflict(); errCode == nil {
		t.Fatal("version conflict")
	}
}
