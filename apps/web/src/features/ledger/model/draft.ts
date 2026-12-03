import type { DraftIssue, EntryDraft } from '@/features/capture';
import { itemSubtotal, newItem, type EntryForm, type EntryItem } from './entry';

// S-06 text mode (UX spec MVP 2 §3.1): a parsed draft becomes the normal entry form, and
// each issue is fixed on the field it concerns. Pure; the server stays authoritative.

/** The form for a draft; category, date and description fall back to `base`. */
export function draftToForm(d: EntryDraft, base: EntryForm): EntryForm {
  const items: EntryItem[] = d.items.length
    ? d.items.map((it) => ({
        ...newItem(),
        name: it.name,
        price: it.price === null ? '' : String(it.price),
        qty: it.quantity.replace('.', ','),
        unit: it.unit,
        basis: it.price_basis,
        open: it.quantity !== '1' || it.price_basis === 'unit' || it.unit !== 'pcs',
        notes: it.notes,
        priceChange: it.price_change,
      }))
    : [newItem()];
  return {
    items,
    categoryId: d.category_id ?? base.categoryId,
    date: d.transaction_date,
    description: d.description ?? '',
    notes: base.notes,
  };
}

/** Applies a fix choice (null = dismiss) and returns the new form (BR-021 fixes). */
export function applyFix(form: EntryForm, issue: DraftIssue, value: string | null): EntryForm {
  const at = (i: number, patch: Partial<EntryItem>) => ({ ...form, items: form.items.map((it, j) => (j === i ? { ...it, ...patch } : it)) });
  if (value === null) return form;
  switch (issue.code) {
    case 'ambiguous_amount':
      return issue.item_index === null ? form : at(issue.item_index, { price: value, priceChange: null });
    case 'ambiguous_unit':
      return issue.item_index === null ? form : at(issue.item_index, { unit: value, open: true });
    case 'unknown_category':
      return { ...form, categoryId: value };
    case 'ambiguous_date':
      return { ...form, date: value };
    case 'ambiguous_discount': {
      const i = Number(value);
      const it = form.items[i];
      const sub = it ? itemSubtotal(it) : null;
      if (!it || sub === null || issue.amount === null || issue.amount > sub) return form;
      return at(i, { basis: 'total', price: String(sub - issue.amount), priceChange: null, notes: [...(it.notes ?? []), { code: 'discount', amount: issue.amount }] });
    }
    default:
      return form;
  }
}

/** Fields of an item a form edit touches, for clearing their issues. */
const touches: Record<string, string[]> = { name: ['name'], price: ['price'], basis: ['price'], unit: ['unit'], qty: ['unit', 'price'] };

/** Issues left after the user edited item `i` (patch keys) or a draft-level field. */
export function clearIssues(issues: DraftIssue[], edit: { item?: number; keys?: string[]; field?: 'category' | 'date' }): DraftIssue[] {
  if (edit.field) return issues.filter((x) => !(x.item_index === null && x.field === edit.field));
  const fields = new Set((edit.keys ?? []).flatMap((k) => touches[k] ?? []));
  return issues.filter((x) => !(x.item_index === edit.item && fields.has(x.field)));
}
