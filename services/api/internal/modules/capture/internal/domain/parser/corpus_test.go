package parser

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/quantity"
)

// The entry corpus (contracts/fixtures/entry-corpus.jsonl, M7.0, OQ-21) holds real
// household texts with the draft the household meant. PRD MVP 2 §6: the parser must
// give the intended draft for at least 90% of them.
const corpusTarget = 90.0

type corpusItem struct {
	Name  string `json:"name"`
	Qty   string `json:"qty"`
	Unit  string `json:"unit"`
	Basis string `json:"basis"`
	Price int64  `json:"price"`
}

type corpusCase struct {
	ID     string `json:"id"`
	Src    string `json:"src"`
	Text   string `json:"text"`
	Ref    string `json:"ref"`
	Expect struct {
		Items       []corpusItem `json:"items"`
		Date        string       `json:"date"`
		Description *string      `json:"description"`
		StatedTotal *int64       `json:"stated_total"`
		Issues      []string     `json:"issues"`
	} `json:"expect"`
}

func loadCorpus(t *testing.T) []corpusCase {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		raw, err := os.ReadFile(filepath.Join(dir, "contracts", "fixtures", "entry-corpus.jsonl"))
		if err == nil {
			var out []corpusCase
			sc := bufio.NewScanner(bytes.NewReader(raw))
			sc.Buffer(make([]byte, 1<<20), 1<<20)
			for sc.Scan() {
				if strings.TrimSpace(sc.Text()) == "" {
					continue
				}
				var c corpusCase
				if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
					t.Fatalf("entry-corpus.jsonl: %v", err)
				}
				out = append(out, c)
			}
			if len(out) == 0 {
				t.Fatal("entry-corpus.jsonl is empty")
			}
			return out
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("contracts/fixtures/entry-corpus.jsonl not found above the test directory")
		}
		dir = parent
	}
}

// corpusMismatch returns why a draft differs from the expectation, or "".
func corpusMismatch(c corpusCase, d Draft) string {
	var why []string
	if len(d.Items) != len(c.Expect.Items) {
		why = append(why, fmt.Sprintf("items %d≠%d", len(d.Items), len(c.Expect.Items)))
	} else {
		for i, w := range c.Expect.Items {
			g := d.Items[i]
			q, _ := quantity.Parse(w.Qty)
			if !strings.EqualFold(g.Name, w.Name) || g.Qty != q || g.Unit != w.Unit || g.Basis != w.Basis || int64(g.Price) != w.Price || !g.HasPrice {
				why = append(why, fmt.Sprintf("item %d {%s %s %s %s %d}", i, g.Name, g.Qty, g.Unit, g.Basis, g.Price))
			}
		}
	}
	want := c.Ref
	if c.Expect.Date != "" {
		want = c.Expect.Date
	}
	if d.Date.String() != want {
		why = append(why, "date "+d.Date.String())
	}
	if c.Expect.Description != nil && d.Description != *c.Expect.Description {
		why = append(why, fmt.Sprintf("description %q", d.Description))
	}
	if c.Expect.StatedTotal != nil && (d.StatedTotal == nil || int64(*d.StatedTotal) != *c.Expect.StatedTotal) {
		why = append(why, fmt.Sprintf("stated_total %v", d.StatedTotal))
	}
	var got []string
	for _, is := range d.Issues {
		got = append(got, is.Code)
	}
	exp := append([]string(nil), c.Expect.Issues...)
	sort.Strings(got)
	sort.Strings(exp)
	if strings.Join(got, ",") != strings.Join(exp, ",") {
		why = append(why, "issues ["+strings.Join(got, ",")+"]")
	}
	return strings.Join(why, "; ")
}

func TestParser_CorpusAccuracy(t *testing.T) {
	cases := loadCorpus(t)
	pass := 0
	for _, c := range cases {
		ref, err := calendar.ParseDate(c.Ref)
		if err != nil {
			t.Fatalf("%s: ref %v", c.ID, err)
		}
		// History is empty: corpus cases do not check categories (entry-corpus.md).
		ds := Parse(Input{Text: c.Text, Ref: ref, History: History{Categories: defaultCategories(), LastCategory: ptr(catLain)}})
		if len(ds) != 1 {
			t.Logf("%s: %d drafts", c.ID, len(ds))
			continue
		}
		if why := corpusMismatch(c, ds[0]); why != "" {
			t.Logf("%s (%s): %s", c.ID, c.Src, why)
			continue
		}
		pass++
	}
	acc := 100 * float64(pass) / float64(len(cases)) // a ratio for the report, not money
	t.Logf("corpus accuracy: %d/%d = %.1f%% (target %.0f%%)", pass, len(cases), acc, corpusTarget)
	if acc < corpusTarget {
		t.Fatalf("corpus accuracy %.1f%% is below %.0f%% (PRD MVP 2 §6)", acc, corpusTarget)
	}
}
