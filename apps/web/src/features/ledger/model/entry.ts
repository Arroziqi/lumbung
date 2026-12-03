import type { DraftNote } from '@/features/capture';
import { parseIDR } from '@/shared/lib/money';
import type { PriceChangeValue } from '@/shared/ui/price-change-badge';
import { computeItem, parseQty, qtyToApi } from '@/shared/lib/quantity';

// S-06 entry form state and its pure rules. The total is only a preview of BR-002; the
// server computes the stored amounts (SRS-TRX-005).

export type Basis = 'total' | 'unit';

export interface EntryItem {
  key: number;
  name: string;
  /** As typed: "10k", "24.000", "1,5jt" (parseIDR). */
  price: string;
  /** As typed: "1", "0,5" (parseQty). */
  qty: string;
  unit: string;
  basis: Basis;
  /** "Jumlah & satuan" is expanded. */
  open: boolean;
  /** From a parsed draft (MVP 2): notes and the price change, until the price is edited. */
  notes?: DraftNote[];
  priceChange?: PriceChangeValue | null;
}

export interface EntryForm {
  items: EntryItem[];
  categoryId: string;
  date: string; // YYYY-MM-DD
  description: string;
  notes: string;
}

let nextKey = 1;

/** A new item: quantity 1 pcs, price as line total (UX spec §3.2). */
export function newItem(): EntryItem {
  return { key: nextKey++, name: '', price: '', qty: '1', unit: 'pcs', basis: 'total', open: false };
}

/** Today in the household timezone as YYYY-MM-DD (SRS-TRX-003 is judged there). */
export function todayIn(timeZone: string, now = new Date()): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone, year: 'numeric', month: '2-digit', day: '2-digit' }).format(now);
}

/** Preview subtotal of one item, or null while price or quantity is not valid. */
export function itemSubtotal(it: EntryItem): number | null {
  const price = parseIDR(it.price);
  const qty = parseQty(it.qty);
  if (price === null || qty === null) return null;
  return computeItem(qty, it.basis, price).subtotal;
}

/** Preview total of the form: the sum of valid item subtotals. */
export function totalPreview(items: EntryItem[]): number {
  return items.reduce((sum, it) => sum + (itemSubtotal(it) ?? 0), 0);
}

/** Field key → error code; keys match the server's `items[i].field` paths. */
export type EntryErrors = Record<string, string>;

const MAX_PRICE = 1_000_000_000;
/** Largest item subtotal (SRS-TRX-004, OQ-14); only quantity × unit price can pass it. */
const MAX_SUBTOTAL = 1_000_000_000;

/** Client checks mirroring SRS-TRX-002..004; the server stays authoritative. */
export function validateEntry(f: EntryForm, today: string): EntryErrors {
  const e: EntryErrors = {};
  if (!f.categoryId) e.category_id = 'required';
  if (!f.date) e.transaction_date = 'required';
  else if (f.date > today) e.transaction_date = 'date_in_future';
  else if (f.date < '2000-01-01') e.transaction_date = 'date_too_old';
  if (f.items.length === 0) e.items = 'required';
  f.items.forEach((it, i) => {
    const p = `items[${i}].`;
    const name = it.name.trim();
    if (!name) e[`${p}name`] = 'required';
    else if (name.length > 200) e[`${p}name`] = 'too_long';
    const price = parseIDR(it.price);
    if (it.price.trim() === '') e[`${p}price`] = 'required';
    else if (price === null || price < 0 || price > MAX_PRICE) e[`${p}price`] = 'invalid_price';
    if (parseQty(it.qty) === null) e[`${p}quantity`] = 'invalid_quantity';
    else if (price !== null && !e[`${p}price`] && (itemSubtotal(it) ?? 0) > MAX_SUBTOTAL) e[`${p}price`] = 'subtotal_too_large';
    const unit = it.unit.trim();
    if (!unit) e[`${p}unit`] = 'required';
    else if (unit.length > 30) e[`${p}unit`] = 'too_long';
  });
  if (f.description.trim().length > 255) e.description = 'too_long';
  if (f.notes.trim().length > 2000) e.notes = 'too_long';
  return e;
}

/** Server field paths for prices (`unit_price`/`line_total`) map to the price input. */
export function formKey(serverField: string): string {
  return serverField.replace(/\.(unit_price|line_total)$/, '.price');
}

/** RecordTransactionRequest for a valid form (validateEntry returned no errors). */
export function toRequest(f: EntryForm) {
  const blank = (s: string) => (s.trim() === '' ? null : s.trim());
  return {
    category_id: f.categoryId,
    transaction_date: f.date,
    description: blank(f.description),
    notes: blank(f.notes),
    items: f.items.map((it) => {
      const price = parseIDR(it.price) as number;
      const base = { name: it.name.trim(), quantity: qtyToApi(parseQty(it.qty) as number), unit: it.unit.trim() };
      return it.basis === 'unit' ? { ...base, unit_price: price } : { ...base, line_total: price };
    }),
  };
}
