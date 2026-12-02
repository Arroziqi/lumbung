---
id: ADR-0028
title: Read XLSX imports with a minimal standard-library reader (values only)
status: Proposed
date: 2026-12-02
deciders: [Product Owner, Tech Lead]
---

# ADR-0028: Read XLSX imports with a minimal standard-library reader (values only)

## Context
SRS-IMP-001..003 and SRS-IMP-009 require importing CSV and XLSX files:

- ≤ 1 MB, ≤ 1 000 data rows, ≤ 30 columns (SRS-IMP-002);
- one sheet (the first, or one the user picks), **values only**: formulas use their
  cached result;
- dates as text or Excel serial numbers;
- files come from users, so they are untrusted input.

CSV is covered by the standard library (`encoding/csv`). The Go standard library has no
XLSX reader. An XLSX file is a ZIP archive of XML parts (Office Open XML,
ECMA-376): `xl/workbook.xml` (sheet names, `date1904`), `xl/_rels/workbook.xml.rels`
(sheet part paths), `xl/sharedStrings.xml` (text values) and
`xl/worksheets/sheetN.xml` (cells). Reading cached values needs only these parts.

Constitution A6 and AGENTS.md rule 7: a new library needs an ADR and a tech-radar entry;
fewer dependencies also means a smaller attack surface for untrusted uploads.

## Decision
1. **Write a minimal reader** in `capture/internal/adapters/xlsx` using `archive/zip` and
   `encoding/xml` only. **No third-party spreadsheet library.**
2. **What it reads:**
   - sheet list (names, order) from `workbook.xml` + its relationships;
   - `date1904` from `workbookPr`;
   - shared strings, including rich-text runs (`<r><t>` concatenated);
   - cells of the chosen sheet by reference (`A1`), with types: shared string (`s`),
     inline string (`inlineStr`), formula string (`str`), boolean (`b`), error (`e`,
     read as empty with a row issue), number (default). A formula cell yields its cached
     `<v>`; formulas are never evaluated.
   - Number cells stay strings of digits as written in `<v>`, so money is parsed by
     BR-014 without floating point (constitution D1). A column mapped to `date` converts
     serial numbers to dates (1900 system with the Lotus leap-year quirk, or 1904 when
     set) with integer arithmetic on the whole-day part.
3. **What it ignores:** styles, number formats, merged cells, hidden rows, other sheets,
   images, macros. Number formats are not needed because columns are mapped by header
   and parsed by BR-014/BR-018.
4. **Safety limits** (checked before and while reading):
   - upload ≤ 1 MB (SRS-IMP-002) and ≤ 100 ZIP entries;
   - each XML part read through a limit of 20 MB uncompressed and the sum of all parts
     ≤ 50 MB (ZIP bomb guard);
   - only the four part kinds above are opened; paths outside `xl/` are rejected;
   - XML with a DOCTYPE is rejected (no entity expansion);
   - stop after 1 001 data rows or 30 columns and report the limit.
5. **Tests:** fixture files saved from Microsoft Excel, LibreOffice Calc and Google Sheets
   (shared strings, inline strings, formulas, dates in both systems, empty cells), plus
   crafted bad files (bomb, DOCTYPE, missing parts). Fuzz test on the cell parser.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **Minimal reader on `archive/zip` + `encoding/xml` (chosen)** | No dependency; small, fully tested surface for untrusted files; exactly the values-only behavior the SRS asks | We own edge cases (rich text, 1904 dates, odd generators); roughly 300 lines plus fixtures |
| A full-featured Go spreadsheet library (read/write, styles, formulas) | Mature, handles many edge cases | Large API and dependency tree for a read-only need; more surface for crafted files; a new tech-radar entry to maintain |
| Read XLSX in the browser and send rows as JSON | No server XLSX code | Needs a JavaScript spreadsheet library in the web app; the server must still validate rows; files from chat (later) would need a second reader |
| Accept CSV only; users export XLSX to CSV | Zero new code | Extra step for the user; against "kemudahan user" (PRD MVP 2 §1.2) |

## Consequences
**Positive**
- No new dependency; the import attack surface is a few hundred lines we test and fuzz.
- Money and dates never pass through floating point.

**Negative**
- Unusual generators may write parts the reader does not expect; such files fail with a
  clear "tidak bisa dibaca, simpan ulang sebagai XLSX atau CSV" message.

**Documents to update**
- Tech radar (XLSX: in-house minimal reader, no library; status Adopt for the approach);
  testing strategy (fuzz test, fixtures).

## Revisit when
- Real files fail to read more than occasionally, or
- a requirement needs styles, writing XLSX (export), or formula evaluation — then a
  library is reconsidered in a new ADR.
