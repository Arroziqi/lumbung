package parser

import (
	"regexp"
	"strings"

	"lumbung/services/api/internal/kernel/calendar"
)

// WhatsApp export prefixes (BR-030): "[29/11/26, 21.14.15] Nama: …" and
// "29/11/26 21.14 - Nama: …".
var (
	reWABracket = regexp.MustCompile(`^\[(\d{1,2})/(\d{1,2})/(\d{2,4}),?\s+\d{1,2}[.:]\d{2}(?:[.:]\d{2})?\]\s*[^:]{1,40}:\s?`)
	reWADash    = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})/(\d{2,4}),?\s+\d{1,2}[.:]\d{2}\s+-\s+[^:]{1,40}:\s?`)
)

type message struct {
	ref   calendar.Date
	lines []string
}

// splitMessages splits a pasted WhatsApp export into messages, each with its own
// reference date (BR-030). Text without a prefix is one message with ref.
func splitMessages(text string, ref calendar.Date) []message {
	raw := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var out []message
	cur := -1
	for _, line := range raw {
		t := strings.TrimSpace(line)
		var m []string
		var rest string
		if m = reWABracket.FindStringSubmatch(t); m != nil {
			rest = t[len(m[0]):]
		} else if m = reWADash.FindStringSubmatch(t); m != nil {
			rest = t[len(m[0]):]
		}
		if m != nil {
			d, ok := mkDate(atoi(m[3]), atoi(m[2]), atoi(m[1]))
			if !ok {
				d = ref
			}
			out = append(out, message{ref: d, lines: []string{rest}})
			cur = len(out) - 1
			continue
		}
		if cur < 0 {
			out = append(out, message{ref: ref})
			cur = 0
		}
		out[cur].lines = append(out[cur].lines, line)
	}
	if len(out) == 0 {
		out = append(out, message{ref: ref})
	}
	return out
}

// MessageCount returns how many WhatsApp messages the text holds (BR-030 rule 1); text
// without a message prefix counts as one.
func MessageCount(text string) int { return len(splitMessages(text, calendar.Date{})) }

// Message is one message of a pasted WhatsApp export: its reference date (the prefix
// date, BR-030 rule 1) and its text without the prefix.
type Message struct {
	Ref  calendar.Date
	Text string
}

// Messages splits text into its WhatsApp messages (BR-030); text without a prefix is
// one message on ref.
func Messages(text string, ref calendar.Date) []Message {
	ms := splitMessages(text, ref)
	out := make([]Message, len(ms))
	for i, m := range ms {
		out[i] = Message{Ref: m.ref, Text: strings.Join(m.lines, "\n")}
	}
	return out
}

// ParseMessage parses the text of one message into one draft against ref (BR-030 rule 2).
func ParseMessage(text string, ref calendar.Date, h History) Draft {
	return parseOne(strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n"), ref, h)
}
