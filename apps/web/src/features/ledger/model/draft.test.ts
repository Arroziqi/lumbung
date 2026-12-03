import { describe, expect, it } from 'vitest';
import type { DraftIssue, EntryDraft } from '@/features/capture';
import { applyFix, clearIssues, draftToForm } from './draft';
import type { EntryForm } from './entry';

const base: EntryForm = { items: [], categoryId: 'cat-last', date: '2026-12-02', description: '', notes: '' };
const draft = (p: Partial<EntryDraft>): EntryDraft => ({
  items: [], category_id: null, transaction_date: '2026-12-02', description: null, stated_total: null, total_amount: 0,
  issues: [], warnings: [], notes: [], receipt: false, mapping: null, ...p,
});
const item = (p: Partial<EntryDraft['items'][number]>): EntryDraft['items'][number] => ({
  name: 'teh', quantity: '1', unit: 'pcs', price_basis: 'total', price: 10000, unit_price: 10000, subtotal: 10000, notes: [], price_change: null, ...p,
});
const issue = (p: Partial<DraftIssue>): DraftIssue => ({ code: 'missing_amount', item_index: 0, field: 'price', choices: [], text: null, amount: null, ...p });

describe('draftToForm (US-026)', () => {
  it('fills the normal form from the draft', () => {
    const f = draftToForm(draft({
      items: [item({ name: 'ayam', quantity: '0.5', unit: 'kg', price: 24000 }), item({ name: 'telur', quantity: '2', unit: 'kg', price_basis: 'unit', price: 28000 })],
      category_id: 'cat-dapur', transaction_date: '2026-12-01', description: 'Pasar',
    }), base);
    expect(f.items.map((i) => [i.name, i.qty, i.unit, i.basis, i.price, i.open])).toEqual([
      ['ayam', '0,5', 'kg', 'total', '24000', true], ['telur', '2', 'kg', 'unit', '28000', true],
    ]);
    expect([f.categoryId, f.date, f.description]).toEqual(['cat-dapur', '2026-12-01', 'Pasar']);
  });
  it('keeps the base category and gives one empty item when the draft has none', () => {
    const f = draftToForm(draft({ items: [] }), base);
    expect(f.categoryId).toBe('cat-last');
    expect(f.items).toHaveLength(1);
    expect(draftToForm(draft({ items: [item({ price: null })] }), base).items[0]?.price).toBe('');
  });
});

describe('applyFix (BR-021)', () => {
  const form = draftToForm(draft({ items: [item({ name: 'roti', quantity: '1', price_basis: 'unit', price: 12000 }), item({ name: 'susu' })] }), base);
  it('picks an amount, a unit, a category and a date', () => {
    expect(applyFix(form, issue({ code: 'ambiguous_amount', choices: ['10000', '12000'] }), '12000').items[0]?.price).toBe('12000');
    expect(applyFix(form, issue({ code: 'ambiguous_unit', field: 'unit' }), 'kg').items[0]?.unit).toBe('kg');
    expect(applyFix(form, issue({ code: 'unknown_category', item_index: null, field: 'category' }), 'cat-x').categoryId).toBe('cat-x');
    expect(applyFix(form, issue({ code: 'ambiguous_date', item_index: null, field: 'date' }), '2026-11-30').date).toBe('2026-11-30');
  });
  it('folds a receipt-level discount into the chosen item (D2-08)', () => {
    const f = applyFix(form, issue({ code: 'ambiguous_discount', item_index: null, amount: 2000, choices: ['0', '1'] }), '0');
    expect(f.items[0]).toMatchObject({ basis: 'total', price: '10000' });
    expect(f.items[0]?.notes).toContainEqual({ code: 'discount', amount: 2000 });
    expect(applyFix(form, issue({ code: 'ambiguous_discount', item_index: null, amount: 99000, choices: ['0'] }), '0')).toBe(form);
  });
  it('dismisses without changes', () => {
    expect(applyFix(form, issue({ code: 'columns_guessed' }), null)).toBe(form);
  });
});

describe('clearIssues', () => {
  const issues = [issue({}), issue({ code: 'missing_name', field: 'name' }), issue({ code: 'future_date', item_index: null, field: 'date' })];
  it('clears the issues of the edited field only', () => {
    expect(clearIssues(issues, { item: 0, keys: ['price'] }).map((i) => i.code)).toEqual(['missing_name', 'future_date']);
    expect(clearIssues(issues, { field: 'date' }).map((i) => i.code)).toEqual(['missing_amount', 'missing_name']);
    expect(clearIssues(issues, { item: 1, keys: ['name'] })).toHaveLength(3);
  });
});
