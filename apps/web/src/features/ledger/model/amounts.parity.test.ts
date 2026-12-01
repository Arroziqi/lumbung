// @vitest-environment node
// (reads the fixture from disk; jsdom would give import.meta.url a non-file scheme)
import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { parseIDR } from '@/shared/lib/money';
import { computeItem, parseQty, qtyToApi } from '@/shared/lib/quantity';
import { itemSubtotal, newItem, totalPreview, validateEntry, type Basis, type EntryItem } from './entry';

// Testing strategy §3: the S-06 preview and the backend read the same BR-002 cases from
// contracts/fixtures/amounts.json. A case failing here or in the Go test
// (services/api/internal/modules/ledger/internal/domain/amounts_parity_test.go) is a parity bug.

interface FixtureItem { quantity: string; basis: Basis; price: number }
interface Fixture {
  items: (FixtureItem & { id: string; unit_price: number; subtotal: number; error?: string })[];
  transactions: { id: string; items: FixtureItem[]; total: number }[];
  quantities: { input: string; milli?: number; canonical?: string; error?: string; ui?: number }[];
  amount_inputs: { input: string; amount: number | null }[];
}

const fixture = JSON.parse(
  readFileSync(new URL('../../../../../../contracts/fixtures/amounts.json', import.meta.url), 'utf8'),
) as Fixture;

/** A form item as the user would type it: plain integer price, API-form quantity. */
function entry(it: FixtureItem): EntryItem {
  return { ...newItem(), qty: it.quantity, basis: it.basis, price: String(it.price) };
}

describe('amounts.json parity (BR-002)', () => {
  it('has every section', () => {
    for (const s of [fixture.items, fixture.transactions, fixture.quantities, fixture.amount_inputs]) expect(s.length).toBeGreaterThan(0);
  });

  it.each(fixture.items.map((c) => [c.id, c] as const))('item: %s', (_, c) => {
    const milli = parseQty(c.quantity);
    expect(milli).not.toBeNull();
    expect(computeItem(milli!, c.basis, c.price)).toEqual({ unitPrice: c.unit_price, subtotal: c.subtotal });
    expect(itemSubtotal(entry(c))).toBe(c.subtotal);
    // The form refuses what the API refuses (out_of_range on unit_price → the price field).
    const errors = validateEntry({ items: [{ ...entry(c), name: 'Barang' }], categoryId: 'c', date: '2026-11-30', description: '', notes: '' }, '2026-11-30');
    expect(errors).toEqual(c.error ? { 'items[0].price': 'subtotal_too_large' } : {});
  });

  it.each(fixture.transactions.map((c) => [c.id, c] as const))('transaction: %s', (_, c) => {
    expect(totalPreview(c.items.map(entry))).toBe(c.total);
  });

  it.each(fixture.quantities.map((c) => [JSON.stringify(c.input), c] as const))('quantity %s', (_, c) => {
    const want = c.ui ?? (c.error ? null : c.milli);
    expect(parseQty(c.input)).toBe(want);
    if (!c.error) expect(qtyToApi(c.milli!)).toBe(c.canonical);
  });

  it.each(fixture.amount_inputs.map((c) => [JSON.stringify(c.input), c] as const))('amount input %s (web only)', (_, c) => {
    expect(parseIDR(c.input)).toBe(c.amount);
  });
});
