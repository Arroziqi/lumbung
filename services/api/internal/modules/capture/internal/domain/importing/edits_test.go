package importing

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
	"lumbung/services/api/internal/modules/capture/internal/domain/sheet"
)

func edited(t *testing.T, tb sheet.Table, ed Edits) (Preview, error) {
	t.Helper()
	l, err := Propose(tb)
	if err != nil {
		t.Fatal(err)
	}
	h := history
	h.LastCategory = nil // a group without a category cell is blocking (missing_category)
	return BuildPreview(tb, l, Options{Mapping: l.Mapping, DefaultDate: today, Ref: today, History: h, Edits: ed})
}

func summary(p Preview) []string {
	var out []string
	for _, g := range p.Groups {
		out = append(out, fmt.Sprintf("%s %v %d %v", g.Draft.Date, g.Rows, g.Draft.Total, codes(g.Draft)))
	}
	return out
}

// SRS-IMP-006: fix a row, skip a row, merge and split groups.
func TestEdits_SRSIMP006(t *testing.T) {
	tb := table(
		[]sheet.Cell{txt("Tanggal"), txt("Nama"), txt("Total"), txt("Toko")},
		[]sheet.Cell{txt("30/11/2026"), txt("Beras"), num("75000"), txt("Toko Ani")},
		[]sheet.Cell{txt("30/11/2026"), txt("Telur"), {Value: "#N/A", Kind: sheet.Error}, txt("Toko Ani")},
		[]sheet.Cell{txt("30/11/2026"), txt("Bakso"), num("20000")},
		[]sheet.Cell{txt("kapan"), txt("Es teh"), num("5000")},
		[]sheet.Cell{txt("01/12/2026"), txt("Sabun"), num("4500")},
	)
	p, err := edited(t, tb, Edits{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"2026-12-02 [5] 5000 [missing_category@-1 ambiguous_date@0]",
		"2026-12-01 [6] 4500 [missing_category@-1]",
		"2026-11-30 [2 3] 75000 [missing_amount@1 missing_category@-1 unparsed_line@1]",
		"2026-11-30 [4] 20000 [missing_category@-1]",
	}
	if got := summary(p); !reflect.DeepEqual(got, want) || !p.Blocking() || p.IssueRows != 5 {
		t.Fatalf("before edits\n got %q\nwant %q", got, want)
	}

	// fix the #N/A total and the date, set categories on rows (a column the file lacks),
	// skip Sabun, join Bakso into Toko Ani
	p, err = edited(t, tb, Edits{
		Fixes: []Fix{
			{Row: 3, Column: parser.ColLineTotal, Value: "42.000"},
			{Row: 5, Column: parser.ColDate, Value: "30/11/2026"},
			{Row: 2, Column: parser.ColCategory, Value: "Belanja Dapur"},
			{Row: 3, Column: parser.ColCategory, Value: "belanja dapur"},
			{Row: 4, Column: parser.ColCategory, Value: "Belanja Dapur"},
			{Row: 5, Column: parser.ColCategory, Value: "Makan & Minum"},
		},
		Skip:  []int{6},
		Joins: [][]int{{2, 4}, {2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	want = []string{
		"2026-11-30 [2 3 4] 137000 []",
		"2026-11-30 [5] 5000 []",
	}
	if got := summary(p); !reflect.DeepEqual(got, want) || p.Blocking() || p.IssueRows != 0 || p.Skipped != 1 || p.RowCount != 5 || p.Total != 142000 {
		t.Fatalf("after edits\n got %q\nwant %q (%+v)", got, want, p)
	}
	if c := p.Groups[0].Draft.CategoryID; c == nil || *c != dapur || p.Groups[0].Draft.Description != "Toko Ani" {
		t.Fatalf("joined group: %+v", p.Groups[0].Draft)
	}

	// split the Toko Ani group: one transaction per row
	p, _ = edited(t, tb, Edits{Splits: []int{3}, Skip: []int{5, 6}})
	if got := summary(p); len(got) != 3 || p.Groups[0].Rows[0] != 2 || p.Groups[1].Rows[0] != 3 {
		t.Fatalf("split %q", got)
	}

	for name, c := range map[string]struct {
		ed   Edits
		want error
	}{
		"fix unknown row":    {Edits{Fixes: []Fix{{Row: 1, Column: "name", Value: "x"}}}, ErrEditRow},
		"fix unknown column": {Edits{Fixes: []Fix{{Row: 2, Column: "harga", Value: "x"}}}, ErrEditColumn},
		"fix skip column":    {Edits{Fixes: []Fix{{Row: 2, Column: "skip", Value: "x"}}}, ErrEditColumn},
		"skip unknown row":   {Edits{Skip: []int{99}}, ErrEditRow},
		"split unknown row":  {Edits{Splits: []int{99}}, ErrEditRow},
		"split skipped row":  {Edits{Skip: []int{4}, Splits: []int{4}}, ErrEditRow},
		"join unknown row":   {Edits{Joins: [][]int{{99, 2}}}, ErrEditRow},
		"join unknown other": {Edits{Joins: [][]int{{2, 99}}}, ErrEditRow},
		"join other dates":   {Edits{Joins: [][]int{{2, 6}}}, ErrJoinDates},
	} {
		if _, err := edited(t, tb, c.ed); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
}

// BR-030 with SRS-IMP-006: a message's text can be fixed and a message skipped.
func TestWhatsAppEdits(t *testing.T) {
	text := "[29/11/26, 21.14.15] Ibu: jeruk 3k\n[30/11/26, 08.00.00] Ibu: kangkung\n[30/11/26, 09.00.00] Ibu: teh 5k"
	p, err := WhatsApp(text, today, history, Edits{})
	if err != nil || p.IssueRows != 1 {
		t.Fatalf("%v %+v", err, p)
	}
	p, err = WhatsApp(text, today, history, Edits{Fixes: []Fix{{Row: 2, Column: ColText, Value: "kangkung 10k"}}, Skip: []int{3}})
	if err != nil || p.Blocking() || p.Total != 13000 || p.Skipped != 1 || len(p.Groups) != 2 || p.Groups[0].Draft.Date.String() != "2026-11-30" {
		t.Fatalf("%v %+v", err, p)
	}
	// a category by name clears the category issue (a member without history)
	none := history
	none.LastCategory = nil
	p, err = WhatsApp(text, today, none, Edits{Fixes: []Fix{{Row: 1, Column: parser.ColCategory, Value: " belanja  DAPUR "}, {Row: 3, Column: parser.ColCategory, Value: "Tidak ada"}}})
	if err != nil || codes(p.Groups[2].Draft) != nil || *p.Groups[2].Draft.CategoryID != dapur || len(codes(p.Groups[1].Draft)) != 1 {
		t.Fatalf("category fix: %v %v %v", err, codes(p.Groups[2].Draft), codes(p.Groups[1].Draft))
	}
	for name, c := range map[string]struct {
		ed   Edits
		want error
	}{
		"join":       {Edits{Joins: [][]int{{1, 2}}}, ErrEditKind},
		"split":      {Edits{Splits: []int{1}}, ErrEditKind},
		"fix row 0":  {Edits{Fixes: []Fix{{Row: 0, Column: ColText}}}, ErrEditRow},
		"fix column": {Edits{Fixes: []Fix{{Row: 1, Column: "name"}}}, ErrEditColumn},
		"skip row 4": {Edits{Skip: []int{4}}, ErrEditRow},
	} {
		if _, err := WhatsApp(text, today, history, c.ed); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
