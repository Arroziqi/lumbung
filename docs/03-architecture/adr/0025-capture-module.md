---
id: ADR-0025
title: Capture module for entry parsing, drafts, import and chat conversations
status: Proposed
date: 2026-12-02
deciders: [Product Owner, Tech Lead]
---

# ADR-0025: Capture module for entry parsing, drafts, import and chat conversations

## Context
MVP 2 adds many new ways to turn input into expenses (PRD MVP 2 FR-12..FR-22,
[SRS MVP 2](../../02-requirements/srs-mvp2.md)):

- a deterministic entry parser (SRS-PRS-*, BR-014..BR-022);
- entry drafts with issues, confirmation and expiry (SRS-DRF-*);
- chat behavior: classification, corrections, questions, recap content (SRS-CHT-*,
  BR-025..BR-027);
- file and pasted-table import with preview, grouping and duplicate warnings
  (SRS-IMP-*, BR-023, BR-024);
- channel links between a Telegram account and a user (SRS-CHN-*).

The module map (AGENTS.md §5) has no home for this. Putting it in `ledger` would make the
ledger, which owns money correctness, also own a large, fast-changing text parser and
chat state. Constitution A1/A2 and ADR-0002 want one module per business capability with
a public contract, and ADR-0005 one schema per module.

ADR-0006 named "MVP 2 chat replies" as the trigger to adopt a transactional outbox,
because a reply lost after commit is user-visible.

## Decision
1. **New module `capture`** (backend `internal/modules/capture`, frontend
   `features/capture`, schema `capture`). It owns:
   - the entry parser (pure package `capture/internal/domain/parser`, no I/O; SRS-PRS-002);
   - drafts, imports and import history;
   - channel links and link codes;
   - the chat conversation logic (classification, corrections, questions, recap text),
     independent of Telegram (the adapter is ADR-0026);
   - the chat update log and reply outbox (rule 5).
2. **Ledger stays the only writer of transactions** (SRS-DRF-001). Ledger's
   `contract.go` gains (SRS-TRX-016, SRS-TRX-017):
   - `TransactionWriter.Record(ctx, actor, householdID, input) (TransactionRef, error)`;
   - `TransactionWriter.Update(ctx, actor, householdID, id, version, patch)`;
   - `TransactionWriter.Delete(ctx, actor, householdID, id)`;
   - `TransactionWriter.RecordMany(ctx, actor, householdID, inputs)` (one database
     transaction, one event per transaction after commit);
   - `TransactionReader.Get` and the existing `Recent`;
   - `HistoryReader.Snapshot(ctx, householdID, since)` for SRS-PRS-009 (same data as
     entry suggestions, SRS-TRX-014).
   Each call runs the same use case, validation, authorization (actor = member) and
   events as the HTTP operation. `source` is an input field (`web` | `telegram`).
3. **Other dependencies of capture**, all through existing or new public contracts:
   - `household`: resolve the household of a user per D2-10 and check membership;
   - `identity`: user display name;
   - `reporting`: dashboard and weekly figures for questions and the recap (P4);
   - `ledger`: rule 2.
   Nothing depends on `capture`, so no contract cycle appears (ADR-0006).
4. **Parser determinism:** the parser receives text, a history snapshot, the reference
   date and the household timezone as arguments and returns a draft. It MUST NOT read a
   clock, the database or the network. Parser vectors (PV-*) and the real-message corpus
   are table-driven tests in that package.
5. **Chat reply outbox (module-local), adopting ADR-0006's trigger for chat only:**
   - Processing one Telegram update runs in one `UnitOfWork`: insert the update-log row
     (unique `update_id`, BR-024), call ledger (which joins the same database
     transaction through the context), and insert the reply into `capture.outbox`.
   - After commit, a sender delivers outbox rows and marks them sent. Rows left unsent
     (crash, Telegram down) are retried by the job runner (ADR-0027) with backoff, at
     most 24 hours.
   - Telegram's update offset is advanced only after that transaction commits, so an
     update is never acknowledged before its effects are stored.
   - Ledger events keep ADR-0006's after-commit, at-most-once dispatch; no system-wide
     outbox is introduced.
6. **Web text entry** calls `parseEntry` (capture) for the draft and then the existing
   ledger create operation (`source = web`) to save (SRS-WEB-003). Import confirm is a
   capture operation that calls `RecordMany`.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **New `capture` module (chosen)** | Parser and chat change often without touching money code; own schema; extractable with the Telegram adapter as the "channel gateway" the vision foresees | One more module and contract surface |
| Put everything in `ledger` | No new contracts | Ledger grows a text parser, chat state and import files; harder to reason about money correctness; violates one-capability-per-module |
| Split into `parsing`, `import`, `conversation` modules | Finer boundaries | Three modules sharing drafts and issues; premature (A6) |
| System-wide transactional outbox for all events | Reliable everywhere | Larger change to every publisher; not needed by any other flow today |
| No outbox; send the reply after commit only | Simplest | A crash after commit loses the reply (ADR-0006 revisit trigger) |

## Consequences
**Positive**
- Money rules stay in one place; every MVP 2 path reuses ledger validation and events.
- The parser is a pure package with its own fast tests.
- Chat replies survive crashes and restarts.

**Negative**
- Ledger gains a write contract used by another module; its tests must cover the
  contract calls as well as HTTP.
- `UnitOfWork` spanning capture and ledger tables couples them at the database
  transaction level (still no cross-schema foreign keys or joins).

**Documents to update**
- AGENTS.md §5 module map; backend architecture (module list, dependency graph);
  system overview (stage S1: chat replies done by a module-local outbox); database
  schema (`capture` schema, when migrations are written); glossary (module of the MVP 2
  terms becomes `capture`); SRS MVP 2 §1.5.

## Revisit when
- A second consumer needs reliable delivery of ledger events (then a system-wide outbox).
- The channel gateway is extracted into its own service (then rule 5's outbox becomes the
  boundary).
