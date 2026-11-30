import { describe, expect, it } from 'vitest';
import { formKey, itemSubtotal, newItem, todayIn, toRequest, totalPreview, validateEntry, type EntryForm } from './entry';

const item = (over: Partial<ReturnType<typeof newItem>>) => ({ ...newItem(), ...over });

describe('entry preview (BR-002)', () => {
  it('AC-010-1: the receipt previews Rp80.000', () => {
    const items = [
      item({ name: 'Ayam', price: '24.000', qty: '0,5', unit: 'kg', basis: 'total' }),
      item({ name: 'Telur', price: '28k', qty: '1', unit: 'kg', basis: 'unit' }),
      item({ name: 'Teh', price: '10rb' }),
      item({ name: 'Minyak', price: '18000', unit: 'liter', basis: 'unit' }),
    ];
    expect(totalPreview(items)).toBe(80_000);
    expect(itemSubtotal(item({ price: '35000', qty: '0,25', basis: 'unit' }))).toBe(8750);
    expect(itemSubtotal(item({ price: '60004', qty: '0,125', basis: 'unit' }))).toBe(7501);
  });
  it('ignores items that are not valid yet', () => {
    expect(totalPreview([item({ price: '10k' }), item({ price: 'abc' }), item({ price: '5k', qty: '0' })])).toBe(10_000);
  });
});

describe('validateEntry (SRS-TRX-002..004)', () => {
  const form = (over: Partial<EntryForm>): EntryForm => ({
    items: [item({ name: 'Teh', price: '10k' })], categoryId: 'c', date: '2026-11-30', description: '', notes: '', ...over,
  });
  it('accepts a quick entry', () => {
    expect(validateEntry(form({}), '2026-11-30')).toEqual({});
  });
  it('AC-009-3: rejects tomorrow, and other errors per field', () => {
    expect(validateEntry(form({ date: '2026-12-01' }), '2026-11-30')).toEqual({ transaction_date: 'date_in_future' });
    expect(validateEntry(form({ items: [item({ name: ' ', price: '', qty: '0', unit: '' })], categoryId: '' }), '2026-11-30')).toEqual({
      category_id: 'required', 'items[0].name': 'required', 'items[0].price': 'required', 'items[0].quantity': 'invalid_quantity', 'items[0].unit': 'required',
    });
    expect(validateEntry(form({ items: [] }), '2026-11-30')).toEqual({ items: 'required' });
    expect(validateEntry(form({ items: [item({ name: 'x', price: 'abc' })] }), '2026-11-30')).toEqual({ 'items[0].price': 'invalid_price' });
  });
});

describe('toRequest', () => {
  it('sends quantity as a decimal string and one price field per basis', () => {
    const body = toRequest({
      items: [item({ name: ' Ayam ', price: '24.000', qty: '0,5', unit: 'kg' }), item({ name: 'Telur', price: '28k', basis: 'unit' })],
      categoryId: 'c', date: '2026-11-30', description: ' Belanja pasar ', notes: '  ',
    });
    expect(body).toEqual({
      category_id: 'c', transaction_date: '2026-11-30', description: 'Belanja pasar', notes: null,
      items: [{ name: 'Ayam', quantity: '0.5', unit: 'kg', line_total: 24000 }, { name: 'Telur', quantity: '1', unit: 'pcs', unit_price: 28000 }],
    });
  });
  it('maps server price fields to the price input', () => {
    expect(formKey('items[2].unit_price')).toBe('items[2].price');
    expect(formKey('items[2].line_total')).toBe('items[2].price');
    expect(formKey('transaction_date')).toBe('transaction_date');
  });
});

describe('todayIn', () => {
  it('uses the household timezone', () => {
    const now = new Date('2026-11-30T18:30:00Z');
    expect(todayIn('Asia/Jakarta', now)).toBe('2026-12-01');
    expect(todayIn('UTC', now)).toBe('2026-11-30');
  });
});
