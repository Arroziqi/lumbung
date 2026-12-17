---
id: ADR-0035
title: Photo entry through a self-hosted OCR service
status: Proposed
date: 2026-12-17
deciders: [Product Owner, Tech Lead]
---

# ADR-0035: Photo entry through a self-hosted OCR service

## Context
The Product Owner pays mostly by transfer and QRIS and keeps the proof as a screenshot,
or photographs a shop receipt. Typing the amount again is the step they skip. MVP 2 left
photos out (PRD MVP 2 D2-03: "no in-app OCR"; §3.3 "Telegram photos … once an OCR
approach is decided by ADR"). On 2026-12-17 the Product Owner asked for photo entry
(D3-15): a photo plus a short caption such as `bensin` becomes an entry, on the web
first and by Telegram later.

The Product Owner built a separate service for it, `ocr-struk` (own repository): Python,
FastAPI and RapidOCR (`rapidocr-onnxruntime`, CPU only). It takes one image
(`POST /api/v1/ocr`, `multipart/form-data`, field `file`) and returns
`{ text, lines: [{ text, score }], processing_ms }`; it stores nothing and does nothing
beyond reading text. Running cost stays Rp0 (ADR-0013).

Trying it on transfer, QRIS and receipt images showed what the API has to deal with:
a label and its value come back as separate lines (`Total Bayar` / `Rp100.000`), the
space between words is sometimes lost (`SPBUPERTAMINA34.123`, `TELURAYAM1KG`), and
amounts carry bank formatting (`Rp 150.000,00`).

## Decision
1. **OCR is the `ocr-struk` service**, called by the API over HTTP at `OCR_URL`
   (`POST {OCR_URL}/api/v1/ocr`, the image as the `file` part, 10 s timeout). No paid
   API. Without `OCR_URL` photo entry is off and the operation answers 503
   `ocr_unavailable`; everything else works as before.
2. **Only the API calls OCR.** The web sends the image to `parseEntryPhoto`
   (membership checked, one origin); the OCR service is never exposed to the browser.
3. **Nothing is stored.** The image and the OCR text live in memory for the request; they
   are not written to the database, files or logs (SRS-PHO-002). Like `parseEntry`, the
   result is drafts; the user saves through `recordTransaction`.
4. **Reading the text is rule-based and deterministic** (BR-039), in capture's
   `domain/photo` package, as small separate steps: rows, kind, amount, date,
   counterparty, composing the parser text. The composed text goes through the existing
   entry parser (BR-014..BR-022), so categories, receipts, totals and duplicates behave
   exactly as for typed text. No LLM (D3-02 still holds).
5. **Images stay small.** The web shrinks a photo to at most 1600 px on the longest side
   (JPEG) before sending, so the 1 MiB request limit holds; the API accepts JPEG, PNG or
   WebP by content, at most 1 MiB (SRS-PHO-001).
6. **Tests use a fake OCR**: with `APP_ENV=test` and `OCR_FAKE=true` an in-process fake
   answers from fixtures embedded in `internal/adapters/ocr/fakeocr` keyed by the upload's
   file name, so unit, integration and E2E tests need no Python (as ADR-0029 does for
   Telegram).
7. **Telegram photos** (later, M17.2) reuse the same use case: the adapter downloads the
   photo and passes it with the caption.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **Self-hosted `ocr-struk` over HTTP (chosen)** | Rp0; already built and tested by the Product Owner; Python OCR libraries are the strongest free ones; the Go API stays pure Go | A second process to run; its output loses row layout |
| OCR inside the Go API (Tesseract through cgo) | One process | cgo and system libraries break the static build (ADR-0017 native setup); weaker on screenshots |
| Hosted OCR or a vision LLM API | Best accuracy | Costs money or quota (ADR-0013); sends financial screenshots outside (NFR-20); D3-02 |
| Keep "use your own AI tool and paste" (D2-03) | Nothing to build | The step the Product Owner skips |

## Consequences
- Local setup gets an optional second service (`services/api/README.md`, config in
  cross-cutting concerns §7); E2E and CI use the fake.
- The OCR text of a receipt is reassembled by heuristics (BR-039 rule 1). Mistakes are
  corrected in the form or, for the whole text, in the text mode.
- `ocr-struk`'s contract is pinned by the client tests (`internal/adapters/ocr`).

## Revisit when
- `ocr-struk` returns line positions (boxes): rows can then be grouped by position
  instead of BR-039 rule 1.
- Deployment (OQ-09): the OCR service needs a host next to the API.
