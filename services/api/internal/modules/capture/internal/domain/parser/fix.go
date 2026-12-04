package parser

import (
	"strings"
	"time"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/money"
)

// Fix kinds: a user's correction of a draft (BR-025 applied to a chat draft, SRS-CHT-004)
// or a quick-fix button (an issue's choice).
const (
	FixPrice    = "price"    // Amount on Item, keeping its price basis (BR-025)
	FixUnit     = "unit"     // Text is the unit of Item (an ambiguous_unit choice)
	FixCategory = "category" // Text is a tag, a name or a category ID (BR-019 rule 1)
	FixDate     = "date"     // Text is a date expression (BR-018) or an ISO date
	FixRemove   = "remove"   // remove Item
	FixAdd      = "add"      // Text is entry text whose items are added
	FixRename   = "rename"   // Text is the new name of Item
)

// Fix is one change to a draft. Item is the index of the item it concerns, -1 for the
// draft itself.
type Fix struct {
	Kind   string    `json:"kind"`
	Item   int       `json:"item"`
	Amount money.IDR `json:"amount,omitempty"`
	Text   string    `json:"text,omitempty"`
}

// Apply returns d with f applied and its amounts, issues, price changes and stated-total
// warning recomputed against ref and h. ok is false when f cannot apply: an item index
// out of range, a date expression or added text that reads as nothing, the last item
// removed. An unknown category is not a failure: the draft keeps an unknown_category
// issue listing the closest names (BR-019).
func Apply(d Draft, f Fix, ref calendar.Date, h History) (out Draft, ok bool) {
	out = clone(d)
	item := func() bool { return f.Item >= 0 && f.Item < len(out.Items) }
	switch f.Kind {
	case FixPrice:
		if !item() || f.Amount <= 0 {
			return d, false
		}
		it := &out.Items[f.Item]
		it.Price, it.HasPrice = f.Amount, true
		it.Notes = dropNote(it.Notes, NoteReadAsThousands)
		out.Issues = dropIssues(out.Issues, f.Item, "price")
	case FixUnit:
		if !item() || strings.TrimSpace(f.Text) == "" {
			return d, false
		}
		u := strings.ToLower(strings.TrimSpace(f.Text))
		if c := unitOf(u); c != "" {
			u = c
		}
		out.Items[f.Item].Unit = u
		out.Issues = dropIssues(out.Issues, f.Item, "unit")
	case FixCategory:
		tag := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(f.Text), "#"))
		if tag == "" {
			return d, false
		}
		out.Issues = dropIssues(out.Issues, -1, "category")
		out.Notes = dropNote(dropNote(out.Notes, NoteCategoryHistory), NoteCategoryLastUsed)
		if id, choices, found := resolveTag(tag, h.Categories); found {
			out.CategoryID = &id
		} else {
			out.CategoryID = nil
			out.Issues = append(out.Issues, Issue{Code: IssueUnknownCategory, Item: -1, Field: "category", Choices: choices, Text: tag})
		}
	case FixDate:
		day, found := DateOf(f.Text, ref)
		if !found {
			return d, false
		}
		out.Date = day
		out.Issues = dropIssues(out.Issues, -1, "date")
		switch {
		case day.After(ref):
			out.Issues = append(out.Issues, Issue{Code: IssueFutureDate, Item: -1, Field: "date", Text: day.String()})
		case day.Before(calendar.NewDate(2000, time.January, 1)):
			out.Issues = append(out.Issues, Issue{Code: IssueOutOfRange, Item: -1, Field: "date"})
		}
	case FixRemove:
		if !item() || len(out.Items) == 1 {
			return d, false
		}
		out.Items = append(out.Items[:f.Item], out.Items[f.Item+1:]...)
		var kept []Issue
		for _, is := range out.Issues {
			switch {
			case is.Item == f.Item:
				continue
			case is.Item > f.Item:
				is.Item--
			}
			kept = append(kept, is)
		}
		out.Issues = kept
	case FixAdd:
		sub := parseOne(strings.Split(f.Text, "\n"), ref, h)
		if len(sub.Items) == 0 {
			return d, false
		}
		base := len(out.Items)
		out.Items = append(out.Items, sub.Items...)
		for _, is := range sub.Issues {
			if is.Item >= 0 { // the added text's own date and category are ignored
				is.Item += base
				out.Issues = append(out.Issues, is)
			}
		}
	case FixRename:
		name := strings.TrimSpace(f.Text)
		if !item() || name == "" {
			return d, false
		}
		out.Items[f.Item].Name = name
		out.Issues = dropIssues(out.Issues, f.Item, "name")
	default:
		return d, false
	}
	recompute(&out, h)
	return out, true
}

// ItemIndex finds an item by name (BR-025): exact ignoring case and spaces, else a
// unique prefix. -1 when none or several match.
func ItemIndex(d Draft, name string) int {
	key := NameKey(name)
	if key == "" {
		return -1
	}
	prefix := -1
	n := 0
	for i, it := range d.Items {
		k := NameKey(it.Name)
		if k == key {
			return i
		}
		if strings.HasPrefix(k, key) {
			prefix = i
			n++
		}
	}
	if n == 1 {
		return prefix
	}
	return -1
}

// Amount reads a correction amount (BR-014): `12k`, `12.000`, `Rp12.000`; a bare number
// below 1000 is read as thousands (D2-13), and thousands reports it.
func Amount(tok string) (v money.IDR, thousands, ok bool) {
	a := amountOf(tok)
	switch {
	case a.ok && a.value > 0:
		return a.value, false, true
	case a.bare && a.value > 0:
		return a.value * 1000, true, true
	}
	return 0, false, false
}

// recompute applies BR-002 to every priced item, the item limits, the total, price
// changes (BR-031) and the stated-total warning (SRS-DRF-005).
func recompute(d *Draft, h History) {
	var issues []Issue
	for _, is := range d.Issues {
		if is.Code == IssueOutOfRange && is.Field == "price" || is.Code == IssueTooManyItems {
			continue
		}
		issues = append(issues, is)
	}
	d.Issues = issues
	d.Total = 0
	for i := range d.Items {
		it := &d.Items[i]
		it.PriceChange = nil
		if !it.HasPrice {
			continue
		}
		if it.Basis == BasisUnit {
			it.UnitPrice, it.Subtotal = it.Price, money.MulQty(it.Price, it.Qty)
		} else {
			it.Subtotal, it.UnitPrice = it.Price, money.DivQty(it.Price, it.Qty)
		}
		if it.Subtotal > MaxItemTotal || len([]rune(it.Name)) > ItemNameMaxLen {
			d.Issues = append(d.Issues, Issue{Code: IssueOutOfRange, Item: i, Field: "price"})
		}
		d.Total += it.Subtotal
	}
	if len(d.Items) > MaxItems {
		d.Issues = append(d.Issues, Issue{Code: IssueTooManyItems, Item: -1, Field: "items"})
	}
	s := &state{h: h, d: *d}
	s.priceChanges()
	*d = s.d
	d.Warnings = nil
	if d.StatedTotal != nil && *d.StatedTotal != d.Total {
		d.Warnings = append(d.Warnings, Warning{Code: WarningTotalMismatch, Stated: *d.StatedTotal, Total: d.Total})
	}
}

func clone(d Draft) Draft {
	out := d
	out.Items = append([]Item(nil), d.Items...)
	for i := range out.Items {
		out.Items[i].Notes = append([]Note(nil), d.Items[i].Notes...)
	}
	out.Issues = append([]Issue(nil), d.Issues...)
	out.Warnings = append([]Warning(nil), d.Warnings...)
	out.Notes = append([]Note(nil), d.Notes...)
	return out
}

func dropIssues(is []Issue, item int, field string) []Issue {
	var out []Issue
	for _, x := range is {
		if x.Item == item && x.Field == field {
			continue
		}
		out = append(out, x)
	}
	return out
}

func dropNote(ns []Note, code string) []Note {
	var out []Note
	for _, n := range ns {
		if n.Code != code {
			out = append(out, n)
		}
	}
	return out
}
