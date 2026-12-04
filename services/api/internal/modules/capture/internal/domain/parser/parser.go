// Package parser is the entry parser of MVP 2 (SRS MVP 2 §2.2, BR-014..BR-022, BR-029,
// BR-030, BR-031). It is a pure, deterministic function (SRS-PRS-002): text, the
// household history snapshot and the reference date in, drafts out. No clock, database
// or network.
package parser

import (
	"strings"

	"lumbung/services/api/internal/kernel/calendar"
	"lumbung/services/api/internal/kernel/ids"
	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/kernel/quantity"
)

// Price bases (BR-002, BR-016).
const (
	BasisUnit  = "unit"
	BasisTotal = "total"
)

// Limits (SRS-PRS-004, SRS-TRX-004).
const (
	MaxTextLen     = 8000
	MaxItems       = 100
	MaxItemTotal   = money.IDR(1_000_000_000)
	ItemNameMaxLen = 200
)

// Issue codes (BR-021). Every one of them is blocking except the warnings.
const (
	IssueMissingAmount     = "missing_amount"
	IssueMissingName       = "missing_name"
	IssueAmbiguousAmount   = "ambiguous_amount"
	IssueAmbiguousUnit     = "ambiguous_unit"
	IssueAmbiguousDiscount = "ambiguous_discount"
	IssueUnknownCategory   = "unknown_category"
	IssueMissingCategory   = "missing_category"
	IssueFutureDate        = "future_date"
	IssueAmbiguousDate     = "ambiguous_date"
	IssueOutOfRange        = "out_of_range"
	IssueUnparsedLine      = "unparsed_line"
	IssueColumnsGuessed    = "columns_guessed"
	IssueTooManyItems      = "too_many_items"

	WarningTotalMismatch     = "total_mismatch"
	WarningPossibleDuplicate = "possible_duplicate" // set by the caller from the ledger (BR-021)
)

// Note codes: informational, never blocking.
const (
	NoteReadAsThousands  = "read_as_thousands"  // BR-014, D2-13
	NoteDiscount         = "discount"           // BR-020, D2-08
	NoteVoided           = "voided"             // BR-020 receipt mode
	NoteCategoryHistory  = "category_history"   // BR-019 rule 2
	NoteCategoryLastUsed = "category_last_used" // BR-019 rule 3
)

// Category is an active or archived category of the household.
type Category struct {
	ID       ids.ID
	Name     string
	Archived bool
}

// PricePoint is the unit price of an item's last purchase (BR-031).
type PricePoint struct {
	UnitPrice money.IDR
	Date      calendar.Date
}

// ItemHistory is what the household's past purchases say about one item name
// (SRS-PRS-009). Keys of LastPrice are canonical units.
type ItemHistory struct {
	Category  *ids.ID
	Unit      string
	LastPrice map[string]PricePoint
}

// History is the household history snapshot (SRS-PRS-009). Items are keyed by
// NameKey(name).
type History struct {
	Items        map[string]ItemHistory
	Categories   []Category
	LastCategory *ids.ID
}

// Input is everything the parser reads.
type Input struct {
	Text    string
	Ref     calendar.Date // the reference date ("today" of BR-018) in the household timezone
	History History
}

// Note is an informational remark on an item or on the draft.
type Note struct {
	Code   string
	Amount money.IDR
}

// PriceChange compares an item with its last purchase (BR-031).
type PriceChange struct {
	Previous     money.IDR
	PreviousDate calendar.Date
	Change       money.IDR // this unit price − previous unit price; never 0
}

// Item is one proposed item. Price is what was written: the unit price for the unit
// basis, the line total for the total basis. UnitPrice and Subtotal follow BR-002.
type Item struct {
	Name        string
	Qty         quantity.Q
	Unit        string
	Basis       string
	Price       money.IDR
	HasPrice    bool
	UnitPrice   money.IDR
	Subtotal    money.IDR
	Notes       []Note
	PriceChange *PriceChange
}

// Issue is a problem the user must fix (BR-021). Item is -1 for draft-level issues.
type Issue struct {
	Code    string
	Item    int
	Field   string // name, price, unit, category, date, line, columns, items
	Choices []string
	Text    string
	Amount  money.IDR
}

// Warning is shown but does not stop recording (BR-021).
type Warning struct {
	Code   string
	Stated money.IDR
	Total  money.IDR
	// Duplicate is the existing transaction a possible_duplicate warning points to.
	Duplicate *DuplicateRef
}

// DuplicateRef names an existing transaction that looks the same (BR-021).
type DuplicateRef struct {
	ID    ids.ID
	Title string
	Total money.IDR
	Date  calendar.Date
}

// Names lists the draft's item names (for the duplicate check).
func (d Draft) Names() []string {
	out := make([]string, 0, len(d.Items))
	for _, it := range d.Items {
		out = append(out, it.Name)
	}
	return out
}

// Draft is one proposed transaction (SRS-PRS-005).
type Draft struct {
	Items       []Item
	CategoryID  *ids.ID
	Date        calendar.Date
	Description string
	StatedTotal *money.IDR
	Total       money.IDR
	Issues      []Issue
	Warnings    []Warning
	Notes       []Note
	Receipt     bool     // receipt mode (BR-020)
	Mapping     []string // table column mapping when the text was a table (BR-022)
}

// Blocking reports whether the draft has an issue that stops recording (SRS-DRF-002).
func (d Draft) Blocking() bool { return len(d.Issues) > 0 }

// Parse turns entry text into drafts: one per WhatsApp message (BR-030), otherwise one
// (BR-023). The text must already be within MaxTextLen (SRS-PRS-004, checked by the
// caller).
func Parse(in Input) []Draft {
	msgs := splitMessages(in.Text, in.Ref)
	out := make([]Draft, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, parseOne(m.lines, m.ref, in.History))
	}
	return out
}

// NameKey normalizes an item name for history lookups: lower case, single spaces
// (BR-031 rule 1, SRS-TRX-014 grouping).
func NameKey(name string) string { return strings.Join(strings.Fields(strings.ToLower(name)), " ") }
