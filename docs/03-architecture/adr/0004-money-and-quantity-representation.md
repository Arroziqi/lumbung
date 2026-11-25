---
id: ADR-0004
title: Money as integer IDR, quantity as fixed-point decimal
status: Accepted
date: 2026-11-24
deciders: [Product Owner, Tech Lead]
---

# ADR-0004: Money as integer IDR, quantity as fixed-point decimal

## Context
Floating point causes rounding errors. IDR has no minor unit in practice. Quantities
like 0.5 kg or 0.125 kg are common. NFR-02.

## Decision
- Money: integer rupiah. DB `BIGINT`, Go `money.IDR` (int64 newtype), JSON integer,
  TypeScript `number` (safe: limits keep values < 2^53).
- Quantity: DB `NUMERIC(18,3)`; Go `quantity.Q` as int64 milli-units; JSON **string**
  (`"0.5"`) to avoid float parsing; TS string.
- Rounding: half-up for non-negative values, only in BR-002 calculations.
- Limits (SRS-TRX-004, SRS-BUD-002) guarantee no int64 overflow in any calculation.
- Currency column kept (`IDR` only) to allow multi-currency later.

## Consequences
+ Exact, reproducible totals in Go, SQL, and TS.
− Multi-currency with minor units will need a `minor_units` scale per currency later.

## Revisit when
Supporting a currency with minor units.
