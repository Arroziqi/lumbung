'use client';

import { useTranslations } from 'next-intl';
import { useDeferredValue } from 'react';
import { formatIDR } from '@/shared/lib/money';
import { useItemSuggestions, type ItemSuggestion } from '../api/transactions';

const same = (a: string, b: string) => a.trim().replace(/\s+/g, ' ').toLowerCase() === b.trim().replace(/\s+/g, ' ').toLowerCase();

function Pills({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div role="group" aria-label={label} className="-mx-1 flex gap-2 overflow-x-auto px-1 pb-1 [scrollbar-width:thin]">
      {children}
    </div>
  );
}

const pill = 'shrink-0 whitespace-nowrap rounded-full border border-border-strong bg-surface px-3 py-1 text-body-sm text-text hover:bg-surface-muted';

/**
 * Name pills under "Nama barang" (UX spec §3.2): up to 5, while the name is not an exact
 * match; prefix matches first, then frequency, then recency (server, SRS-TRX-014).
 */
export function NamePills({ householdId, name, onPick }: { householdId: string; name: string; onPick: (s: ItemSuggestion) => void }) {
  const t = useTranslations('ledger.entry');
  const q = useDeferredValue(name);
  const s = useItemSuggestions(householdId, q);
  const items = s.data?.data ?? [];
  if (!items.length || items.some((x) => same(x.name, name))) return null;
  return (
    <Pills label={t('nameSuggestions')}>
      {items.map((x) => (
        <button key={x.name} type="button" className={pill} onClick={() => onPick(x)}>{x.name}</button>
      ))}
    </Pills>
  );
}

/**
 * Price pills under "Harga" while it is empty: the item's most frequent line totals, or
 * the household's when the item is new (AC-009-5).
 */
export function PricePills({ householdId, name, price, onPick }: { householdId: string; name: string; price: string; onPick: (amount: number) => void }) {
  const t = useTranslations('ledger.entry');
  const q = useDeferredValue(name);
  const s = useItemSuggestions(householdId, q);
  if (price.trim() !== '' || !s.data) return null;
  const exact = s.data.data.find((x) => same(x.name, name));
  const amounts = (exact ? exact.common_line_totals : s.data.common_line_totals).slice(0, 3);
  if (!amounts.length) return null;
  return (
    <Pills label={t('priceSuggestions')}>
      {amounts.map((a) => (
        <button key={a} type="button" className={pill} onClick={() => onPick(a)}>{formatIDR(a)}</button>
      ))}
    </Pills>
  );
}
