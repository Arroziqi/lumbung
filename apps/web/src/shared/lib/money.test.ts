import { describe, expect, it } from 'vitest';
import { compactIDR, formatIDR, parseIDR } from './money';
import { computeItem, parseQty, qtyToApi } from './quantity';

describe('parseIDR', () => {
  it.each([
    ['24000', 24000], ['24.000', 24000], ['Rp24.000', 24000], ['24k', 24000], ['24rb', 24000],
    ['1,5jt', 1_500_000], ['1.5jt', 1_500_000], ['10K', 10000], ['abc', null], ['1.2.3k', null], ['', null],
  ])('%s → %s', (input, want) => expect(parseIDR(input)).toBe(want));
});

describe('formatIDR', () => {
  it('formats id-ID without decimals', () => {
    expect(formatIDR(24000)).toBe('Rp24.000');
    expect(formatIDR(-100000)).toBe('−Rp100.000');
    expect(formatIDR(null)).toBe('—');
  });
});

describe('BR-002 preview (srs-mvp1 §3 examples)', () => {
  it.each([
    ['0.5', 'total', 24000, 24000, 48000],
    ['1', 'unit', 28000, 28000, 28000],
    ['0.25', 'unit', 35000, 8750, 35000],
    ['3', 'total', 10000, 10000, 3333],
    ['0.125', 'unit', 60004, 7501, 60004],
  ] as const)('q=%s %s %d → subtotal %d, unit %d', (q, basis, price, subtotal, unit) => {
    const milli = parseQty(q);
    expect(milli).not.toBeNull();
    expect(computeItem(milli!, basis, price)).toEqual({ subtotal, unitPrice: unit });
  });

  it('round-trips quantity to the API form', () => {
    expect(qtyToApi(parseQty('0,5')!)).toBe('0.5');
    expect(qtyToApi(parseQty('0.125')!)).toBe('0.125');
    expect(parseQty('0.1234')).toBeNull();
  });
});

describe('compactIDR (BR-031 rule 3)', () => {
  it.each([
    [0, '0'], [500, '500'], [999, '999'], [1000, '1k'], [1500, '1,5k'], [2000, '2k'], [-2000, '2k'],
    [12_340, '12,3k'], [999_949, '999,9k'], [1_000_000, '1jt'], [1_250_000, '1,3jt'],
  ])('%i → %s', (n, s) => {
    expect(compactIDR(n)).toBe(s);
  });
});
