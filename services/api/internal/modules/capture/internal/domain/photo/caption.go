package photo

import (
	"strings"

	"lumbung/services/api/internal/modules/capture/internal/domain/parser"
)

// MaxCaptionLen is the longest caption in characters (SRS-PHO-001).
const MaxCaptionLen = 500

// Caption is the member's words sent with a photo (BR-039 rule 7).
type Caption struct {
	Text string
	// List is true when the caption has its own amount (BR-014): it is the member's own
	// list, kept line by line, and the photo only checks its total.
	List bool
}

// ReadCaption trims the caption; without an amount its lines are joined by a space.
func ReadCaption(raw string) Caption {
	lines := Lines(raw)
	for _, l := range lines {
		for _, w := range strings.Fields(l) {
			if _, thousands, ok := parser.Amount(w); ok && !thousands {
				return Caption{Text: strings.Join(lines, "\n"), List: true}
			}
		}
	}
	return Caption{Text: strings.Join(lines, " ")}
}
