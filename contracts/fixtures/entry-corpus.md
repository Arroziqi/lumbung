# Entry corpus (MVP 2, M7.0)

`entry-corpus.jsonl` holds real entry texts from the household's notes, chats and
receipts, each with the draft the parser should produce. It measures the parser's
accuracy (target ≥ 90%, PRD MVP 2 §6). The parser vectors in SRS MVP 2 Appendix B
(PV-*) are different: they are rules and must pass 100%.

Readers: the Go parser tests (`capture/internal/domain/parser`, from M7.1) and the
prototype parser (`design/prototype/js/parser.js`) as a cross-check.

## Privacy (OQ-21 (b))

The file is a **cleaned copy**:

| Replace | With | Example |
| ------- | ---- | ------- |
| Store or market names | a generic name of the same kind | `Indomaret Ciputat` → `Minimarket A`; `Pasar Kebayoran` → `Pasar A` |
| Places, addresses, phone numbers, receipt or cashier codes | removed or `X` | `Jl. Melati 5` → removed |
| Personal names (in items like "kado Rina", notes, payees) | a role | `kado Rina` → `kado teman` |
| Brand names | **kept** | they are item names the parser must read |
| Item names, quantities, units, prices, dates, shorthand, typos | **kept as written** | the point of the corpus |

## Format

One JSON object per line:

```json
{"id":"C-001","src":"notes","text":"ayam setengah kilo 24k","ref":"2026-11-20","expect":{"items":[{"name":"ayam","qty":"0.5","unit":"kg","basis":"total","price":24000}]}}
```

| Field | Meaning |
| ----- | ------- |
| `id` | `C-NNN`, never reused |
| `src` | `notes` (notes app), `chat` (message to self or family), `receipt` (typed from a receipt), `ocr` (table from an AI OCR tool), `sheet` (spreadsheet row) |
| `text` | the entry text exactly as written after cleaning; `\n` for line breaks |
| `ref` | the reference date (the day it was written) |
| `expect.items` | items in order: `name` (as written), `qty` (dot-decimal string), `unit` (canonical, BR-015), `basis` (`total` or `unit`), `price` (integer IDR: the line total for `total`, the unit price for `unit`) |
| `expect.date` | optional; omitted when it equals `ref` |
| `expect.description` | optional (store line or note) |
| `expect.category` | optional; only when the text names it (`#makan`); history-based categories are not checked |
| `expect.issues` | optional; issue codes the text should raise (BR-021), e.g. `["ambiguous_amount"]` |
| `expect.stated_total` | optional; the receipt's TOTAL line |
| `meaning` | optional; for a text the household reads one way but the rules read another (e.g. `teh 10` meant Rp10.000). Used to decide OQ-20 and future rule changes. |

A corpus case **passes** when the parser's items, date, description and issues equal
`expect` (fields that are omitted are not checked).

## Workflow

1. The Product Owner gives raw lines (paste, file, or export).
2. They are cleaned per the table above and drafted with the prototype parser.
3. The Product Owner reviews each `expect` (what they meant), especially lines the
   prototype flagged.
4. Accuracy and the dropped-`k` rate are reported; OQ-20 is decided from them.
