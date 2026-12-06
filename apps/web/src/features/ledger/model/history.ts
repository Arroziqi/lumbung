import type { components } from '@/shared/api/schema';
import { newItem, type EntryForm } from './entry';

type Transaction = components['schemas']['Transaction'];

// S-08 / S-09 view helpers. Dates are calendar dates (YYYY-MM-DD), formatted in UTC so
// the day never shifts with the browser's timezone.

const dayFmt = new Intl.DateTimeFormat('id-ID', { weekday: 'long', day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' });
const monthFmt = new Intl.DateTimeFormat('id-ID', { month: 'long', year: 'numeric', timeZone: 'UTC' });
const shortFmt = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' });

const utc = (d: string) => new Date(`${d}T00:00:00Z`);

/** "Senin, 30 Nov 2026" */
export const formatDay = (date: string) => dayFmt.format(utc(date));
/** "November 2026" from "2026-11" */
export const formatPeriod = (period: string) => monthFmt.format(utc(`${period}-01`));
/** "30 Nov 2026" */
export const formatShortDate = (date: string) => shortFmt.format(utc(date));

/** List title: the description, else the first item name (prototype txTitle). */
export function transactionTitle(t: Pick<Transaction, 'description' | 'items'>): string {
  return t.description?.trim() || t.items[0]?.name || '';
}

/** Quantity for people: "0.5" → "0,5". */
export const formatQuantity = (q: string) => q.replace('.', ',');

/** Period presets of S-08 relative to `today` (YYYY-MM-DD). */
export type Range = 'all' | 'this-month' | 'last-month' | 'custom';
export function rangeDates(range: Range, today: string, custom: { from: string; to: string }): { from?: string; to?: string } {
  const [y = 0, m = 1] = today.split('-').map(Number);
  const first = (yy: number, mm: number) => `${yy}-${String(mm).padStart(2, '0')}-01`;
  const last = (yy: number, mm: number) => new Date(Date.UTC(yy, mm, 0)).toISOString().slice(0, 10);
  switch (range) {
    case 'this-month':
      return { from: first(y, m), to: today };
    case 'last-month': {
      const py = m === 1 ? y - 1 : y;
      const pm = m === 1 ? 12 : m - 1;
      return { from: first(py, pm), to: last(py, pm) };
    }
    case 'custom':
      return { from: custom.from || undefined, to: custom.to || undefined };
    default:
      return {};
  }
}

/** S-06 in edit mode starts from the saved transaction (US-011). */
export function formFromTransaction(t: Transaction): EntryForm {
  return {
    categoryId: t.category.id,
    date: t.transaction_date,
    description: t.description ?? '',
    notes: t.notes ?? '',
    items: t.items.map((it) => {
      const basis = it.price_basis === 'unit' ? 'unit' : 'total';
      return {
        ...newItem(),
        name: it.name,
        price: String(basis === 'unit' ? it.unit_price : it.subtotal),
        qty: formatQuantity(it.quantity),
        unit: it.unit,
        basis,
        open: it.quantity !== '1' || it.unit !== 'pcs' || basis === 'unit',
      };
    }),
  };
}

/** One changed item of a transaction (BR-031). */
export interface ChangedItem {
  name: string;
  pc: { previous_unit_price: number; previous_date: string; change: number };
}

/**
 * BR-031 rule 4 (AC-037-5): a transaction's changed items, the largest absolute change
 * first; the row shows the first and "+N" for the others.
 */
export function changedItems(items: Transaction['items']): ChangedItem[] {
  return items
    .flatMap((it) => (it.price_change ? [{ name: it.name, pc: it.price_change }] : []))
    .sort((a, b) => Math.abs(b.pc.change) - Math.abs(a.pc.change));
}
