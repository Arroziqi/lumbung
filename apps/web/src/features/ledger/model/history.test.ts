import { describe, expect, it } from 'vitest';
import { changedItems, formatDay, formatPeriod, formatQuantity, formFromTransaction, rangeDates, transactionTitle } from './history';
import { toRequest } from './entry';

describe('labels', () => {
  it('formats calendar dates without timezone shifts', () => {
    expect(formatDay('2026-11-30')).toBe('Senin, 30 Nov 2026');
    expect(formatPeriod('2026-11')).toBe('November 2026');
    expect(formatQuantity('0.5')).toBe('0,5');
  });
  it('titles a transaction by description, else its first item', () => {
    expect(transactionTitle({ description: 'Belanja pasar', items: [{ name: 'Ayam' }] as never })).toBe('Belanja pasar');
    expect(transactionTitle({ description: null, items: [{ name: 'Ayam' }] as never })).toBe('Ayam');
  });
});

describe('rangeDates (S-08 period)', () => {
  it('computes this month, last month (across years) and custom', () => {
    expect(rangeDates('all', '2026-11-30', { from: '', to: '' })).toEqual({});
    expect(rangeDates('this-month', '2026-11-30', { from: '', to: '' })).toEqual({ from: '2026-11-01', to: '2026-11-30' });
    expect(rangeDates('last-month', '2026-03-15', { from: '', to: '' })).toEqual({ from: '2026-02-01', to: '2026-02-28' });
    expect(rangeDates('last-month', '2026-01-05', { from: '', to: '' })).toEqual({ from: '2025-12-01', to: '2025-12-31' });
    expect(rangeDates('custom', '2026-11-30', { from: '2026-10-28', to: '' })).toEqual({ from: '2026-10-28', to: undefined });
  });
});

describe('formFromTransaction (US-011)', () => {
  it('round-trips the receipt back to the same request', () => {
    const t = {
      category: { id: 'c' }, transaction_date: '2026-11-30', description: 'Belanja pasar', notes: null,
      items: [
        { name: 'Ayam', quantity: '0.5', unit: 'kg', price_basis: 'total', unit_price: 48000, subtotal: 24000 },
        { name: 'Telur', quantity: '1', unit: 'kg', price_basis: 'unit', unit_price: 28000, subtotal: 28000 },
        { name: 'Teh', quantity: '1', unit: 'pcs', price_basis: 'total', unit_price: 10000, subtotal: 10000 },
      ],
    } as never;
    const f = formFromTransaction(t);
    expect(f.items.map((i) => [i.price, i.qty, i.basis, i.open])).toEqual([['24000', '0,5', 'total', true], ['28000', '1', 'unit', true], ['10000', '1', 'total', false]]);
    expect(toRequest(f).items).toEqual([
      { name: 'Ayam', quantity: '0.5', unit: 'kg', line_total: 24000 },
      { name: 'Telur', quantity: '1', unit: 'kg', unit_price: 28000 },
      { name: 'Teh', quantity: '1', unit: 'pcs', line_total: 10000 },
    ]);
  });
});

describe('changedItems (BR-031 rule 4)', () => {
  const item = (name: string, change: number | null) => ({
    id: name, position: 1, name, quantity: '1', unit: 'pcs', price_basis: 'total' as const, unit_price: 0, subtotal: 0,
    price_change: change === null ? null : { previous_unit_price: 25000, previous_date: '2026-11-12', change },
  });
  it('AC-037-5: largest absolute change first; items without a change are left out', () => {
    const got = changedItems([item('Le Mineral', 1000), item('Garam', null), item('Telur', -2000)] as never);
    expect(got.map((c) => c.name)).toEqual(['Telur', 'Le Mineral']);
  });
  it('AC-037-4: nothing changed → nothing to show', () => {
    expect(changedItems([item('Garam', null)] as never)).toEqual([]);
  });
});
