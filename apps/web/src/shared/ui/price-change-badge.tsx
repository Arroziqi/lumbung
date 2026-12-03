'use client';

import { useTranslations } from 'next-intl';
import { cn } from '@/shared/lib/cn';
import { compactIDR, formatIDR } from '@/shared/lib/money';

/**
 * PriceChangeBadge atom (UX spec MVP 2 §3.5, BR-031): an arrow and a compact amount,
 * warning tone for a rise and positive tone for a drop; the arrow and the words carry the
 * meaning, never color alone. `detail` is the full text: shown on hover and keyboard focus,
 * and the badge's accessible name. Inside a link set `focusable={false}`: the link is the
 * focus target and the text stays readable through `sr-only`.
 */
export function PriceChangeBadge({
  change,
  detail,
  extra = 0,
  focusable = true,
  align = 'end',
  className,
}: {
  /** New unit price − previous unit price; never 0. */
  change: number;
  detail: string;
  /** Other changed items on the same row (BR-031 rule 4). */
  extra?: number;
  focusable?: boolean;
  /** Tooltip edge: 'end' grows to the left (badges on the right), 'start' to the right. */
  align?: 'start' | 'end';
  className?: string;
}) {
  const up = change > 0;
  return (
    <span className={cn('group relative inline-flex shrink-0', className)}>
      <span
        tabIndex={focusable ? 0 : undefined}
        role={focusable ? 'img' : undefined}
        aria-label={focusable ? detail : undefined}
        className={cn(
          'inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-caption font-semibold tabular-nums',
          'focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus-ring',
          up ? 'bg-warning-soft text-warning-text' : 'bg-primary-soft text-primary-text',
        )}
      >
        <span aria-hidden="true">{up ? '↑' : '↓'}{compactIDR(change)}</span>
        {extra > 0 ? <span aria-hidden="true" className="font-medium">+{extra}</span> : null}
        {focusable ? null : <span className="sr-only">{detail}</span>}
      </span>
      <span
        aria-hidden="true"
        className={cn(
          'pointer-events-none absolute bottom-full z-20 mb-1 hidden w-max max-w-64 rounded-sm bg-text px-2 py-1 text-caption font-medium text-surface shadow-2',
          align === 'end' ? 'right-0' : 'left-0',
          'group-hover:block',
          focusable && 'group-focus-within:block',
        )}
      >
        {detail}
      </span>
    </span>
  );
}

const shortDate = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', timeZone: 'UTC' });

/** "12 Nov" for a YYYY-MM-DD date. */
export function formatShortDate(date: string): string {
  return shortDate.format(new Date(`${date}T00:00:00Z`)).replace('.', '');
}

/** The contract's PriceChange (BR-031). */
export interface PriceChangeValue {
  previous_unit_price: number;
  previous_date: string;
  change: number;
}

/** "Naik Rp1.000 dari Rp25.000 (12 Nov)" / "Turun …" (UX spec MVP 2 §3.5). */
export function usePriceChangeText() {
  const t = useTranslations('priceChange');
  return (pc: PriceChangeValue, name?: string) => {
    const text = t(pc.change > 0 ? 'up' : 'down', {
      amount: formatIDR(Math.abs(pc.change)),
      previous: formatIDR(pc.previous_unit_price),
      date: formatShortDate(pc.previous_date),
    });
    return name ? t('named', { name, text }) : text;
  };
}
