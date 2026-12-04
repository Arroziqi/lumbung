package chat

import (
	"regexp"
	"strings"

	"lumbung/services/api/internal/kernel/money"
	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
)

// Command kinds of the BR-025 correction grammar (SRS-CHT-002 classification: commands,
// then cancel or correction, otherwise entry text).
const (
	KindCancel   = "cancel"   // batal, hapus, cancel
	KindPrice    = "price"    // harga 25k, harga teh 25k, teh 25k (as a reply only)
	KindCategory = "category" // kategori jajan, #jajan
	KindDate     = "date"     // tanggal kemarin, tgl 30
	KindRemove   = "remove"   // hapus teh
	KindAdd      = "add"      // tambah gula 15k
	KindRename   = "rename"   // ganti teh jadi teh botol
)

// Command is a cancel or a correction.
type Command struct {
	Kind   string
	Item   string    // item name as written ("" = not named)
	Amount money.IDR // KindPrice
	Text   string    // category, date expression, added text or new name
}

var (
	reCancel   = regexp.MustCompile(`(?i)^(?:batal|batalkan|hapus|cancel)$`)
	reCategory = regexp.MustCompile(`(?i)^kategori\s+(.+)$`)
	reTagOnly  = regexp.MustCompile(`^#(\S.*)$`)
	reDateCmd  = regexp.MustCompile(`(?i)^(?:tanggal|tgl)\.?\s+\S`)
	reRemove   = regexp.MustCompile(`(?i)^hapus\s+(.+)$`)
	reAdd      = regexp.MustCompile(`(?i)^tambah\s+(.+)$`)
	reRename   = regexp.MustCompile(`(?i)^ganti\s+(.+?)\s+jadi\s+(.+)$`)
	rePrice    = regexp.MustCompile(`(?i)^harga\s+(?:(.+?)\s+)?(\S+)$`)
	reNamed    = regexp.MustCompile(`^(.*\D.*?)\s+(\S+)$`)
)

// ParseCommand reads text as a cancel or correction (BR-025). A bare `name amount`
// (`teh 25k`) is a correction only when it replies to a bot message (reply), because the
// same words are entry text otherwise. ok is false for entry text.
func ParseCommand(text string, reply bool) (Command, bool) {
	t := strings.Join(strings.Fields(text), " ")
	if t == "" || strings.Contains(strings.TrimSpace(text), "\n") {
		return Command{}, false
	}
	switch {
	case reCancel.MatchString(t):
		return Command{Kind: KindCancel}, true
	case reRename.MatchString(t):
		m := reRename.FindStringSubmatch(t)
		return Command{Kind: KindRename, Item: m[1], Text: m[2]}, true
	case reRemove.MatchString(t):
		return Command{Kind: KindRemove, Item: reRemove.FindStringSubmatch(t)[1]}, true
	case reAdd.MatchString(t):
		return Command{Kind: KindAdd, Text: reAdd.FindStringSubmatch(t)[1]}, true
	case reCategory.MatchString(t):
		return Command{Kind: KindCategory, Text: reCategory.FindStringSubmatch(t)[1]}, true
	case reTagOnly.MatchString(t):
		return Command{Kind: KindCategory, Text: reTagOnly.FindStringSubmatch(t)[1]}, true
	case reDateCmd.MatchString(t) && !hasAmount(t) && len(strings.Fields(t)) <= 4:
		return Command{Kind: KindDate, Text: t}, true
	}
	if m := rePrice.FindStringSubmatch(t); m != nil {
		if v, _, ok := parser.Amount(m[2]); ok {
			return Command{Kind: KindPrice, Item: m[1], Amount: v}, true
		}
	}
	if reply {
		if m := reNamed.FindStringSubmatch(t); m != nil {
			if v, _, ok := parser.Amount(m[2]); ok {
				return Command{Kind: KindPrice, Item: m[1], Amount: v}, true
			}
		}
	}
	return Command{}, false
}

// hasAmount reports a written amount (`25k`, `25.000`), which makes text an entry.
func hasAmount(t string) bool {
	for _, w := range strings.Fields(t) {
		if _, bare, ok := parser.Amount(w); ok && !bare {
			return true
		}
	}
	return false
}
