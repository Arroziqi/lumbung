'use client';

import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { useDeferredValue, useEffect, useState } from 'react';
import { formatIDR } from '@/shared/lib/money';
import { Button } from '@/shared/ui/button';
import { Field, Input } from '@/shared/ui/field';
import { Select } from '@/shared/ui/select';
import { Notice } from '@/shared/ui/notice';
import { PriceChangeBadge, usePriceChangeText } from '@/shared/ui/price-change-badge';
import { Toast } from '@/shared/ui/toast';
import { useCategories } from '../api/categories';
import { useTransactions, type Transaction } from '../api/transactions';
import { todayIn } from '../model/entry';
import { changedItems, formatDay, formatPeriod, formatShortDate, rangeDates, transactionTitle, type Range } from '../model/history';
import { CategoryIcon } from './category-icon';

/**
 * S-08 Transaksi (US-013): search, type (MVP 3), period (all, this month, last month, custom), category;
 * the range total; the list grouped by month, then day, with totals computed by the
 * server (AC-013-1..4). "Muat lagi" loads the next 20.
 */
export function HistoryPage({ householdId, timeZone }: { householdId: string; timeZone: string }) {
  const t = useTranslations('ledger.history');
  const te = useTranslations('errors');
  const [type, setType] = useState<'' | 'expense' | 'income'>('');
  const categories = useCategories(householdId, true, type || 'all');
  const [q, setQ] = useState('');
  const [range, setRange] = useState<Range>('all');
  const [custom, setCustom] = useState({ from: '', to: '' });
  const [categoryId, setCategoryId] = useState('');
  const [toast, setToast] = useState<string | null>(null);
  const today = todayIn(timeZone);

  useEffect(() => {
    // S-09 comes back with ?deleted=1 after a delete (AC-012-1).
    const url = new URL(window.location.href);
    if (url.searchParams.get('deleted') === '1') {
      setToast(t('deleted')); // eslint-disable-line react-hooks/set-state-in-effect -- one-time message from the URL
      url.searchParams.delete('deleted');
      window.history.replaceState(null, '', url.pathname + url.search);
    }
    // S-19 comes back with the imported count and date range (UX spec MVP 2 §3.3).
    const imported = url.searchParams.get('imported');
    const from = url.searchParams.get('from');
    const to = url.searchParams.get('to');
    if (imported && from && to) {
      setToast(t('imported', { count: Number(imported) }));
      setRange('custom');
      setCustom({ from, to });
      for (const k of ['imported', 'from', 'to']) url.searchParams.delete(k);
      window.history.replaceState(null, '', url.pathname + url.search);
    }
    // S-05 "Pemasukan & sisa" links here with ?type=income (MVP 3).
    const kind = url.searchParams.get('type');
    if (kind === 'income' || kind === 'expense') {
      setType(kind);
      url.searchParams.delete('type');
      window.history.replaceState(null, '', url.pathname + url.search);
    }
  }, [t]);
  const badRange = range === 'custom' && custom.from && custom.to && custom.from > custom.to;
  const query = useDeferredValue(q);
  const list = useTransactions(householdId, badRange ? { from: '2000-01-02', to: '2000-01-01' } : { ...rangeDates(range, today, custom), categoryId, q: query, type: type || undefined });

  const pages = list.data?.pages ?? [];
  const rows: Transaction[] = pages.flatMap((p) => p.data);
  const first = pages[0];
  const dayTotal = new Map(pages.flatMap((p) => p.summary.days).map((d) => [d.date, d.total_amount]));
  const month = new Map(pages.flatMap((p) => p.summary.months).map((m) => [m.period, m]));
  const filtered = q.trim() !== '' || range !== 'all' || categoryId !== '' || type !== '';

  const groups: { period: string; days: { date: string; items: Transaction[] }[] }[] = [];
  for (const r of rows) {
    const period = r.transaction_date.slice(0, 7);
    let g = groups.at(-1);
    if (!g || g.period !== period) groups.push((g = { period, days: [] }));
    let d = g.days.at(-1);
    if (!d || d.date !== r.transaction_date) g.days.push((d = { date: r.transaction_date, items: [] }));
    d.items.push(r);
  }

  let body;
  if (list.isPending) {
    body = <div className="h-48 animate-pulse rounded-md bg-surface-muted" aria-busy="true" aria-label={t('loading')} />;
  } else if (list.isError) {
    body = (
      <div className="grid gap-3">
        <Notice tone="danger">{te('internal_error')}</Notice>
        <Button variant="secondary" onClick={() => void list.refetch()}>{t('retry')}</Button>
      </div>
    );
  } else if (rows.length === 0) {
    body = (
      <section className="grid justify-items-center gap-2 rounded-md border border-border bg-surface p-8 text-center shadow-1">
        <h2 className="text-heading text-text">{filtered ? t('noMatchTitle') : t('emptyTitle')}</h2>
        <p className="max-w-sm text-body text-text-muted">{filtered ? t('noMatchLead') : t('emptyLead')}</p>
        {filtered ? <Button variant="secondary" onClick={() => { setQ(''); setRange('all'); setCategoryId(''); setType(''); setCustom({ from: '', to: '' }); }}>{t('clear')}</Button> : null}
      </section>
    );
  } else {
    body = (
      <section className="rounded-md border border-border bg-surface shadow-1" aria-label={t('listLabel')}>
        {groups.map((g) => {
          const m = month.get(g.period);
          return (
            <div key={g.period}>
              <h2 className="flex justify-between gap-2 border-b border-border bg-surface-muted px-4 py-2 text-label text-text">
                <span>{formatPeriod(g.period)}</span>
                {m ? <span>{t('monthSummary', { total: formatIDR(m.total_amount), count: m.count })}</span> : null}
              </h2>
              {g.days.map((d) => (
                <div key={d.date}>
                  <h3 className="flex justify-between gap-2 px-4 pb-1 pt-3 text-caption font-semibold text-text-muted">
                    <span>{formatDay(d.date)}</span>
                    <span>{formatIDR(dayTotal.get(d.date) ?? 0)}</span>
                  </h3>
                  <ul className="divide-y divide-border">
                    {d.items.map((r) => {
                      const income = r.type === 'income';
                      return (
                      <li key={r.id}>
                        <Link href={`/h/${householdId}/transactions/${r.id}`} className="flex items-center gap-3 px-4 py-3 hover:bg-surface-muted">
                          <CategoryIcon icon={r.category.icon} color={r.category.color} />
                          <span className="grid min-w-0 flex-1">
                            <span className="truncate text-label text-text">{transactionTitle(r) || r.category.name}</span>
                            <span className="truncate text-caption text-text-muted">
                              {[income ? t('incomeMark') : null, r.category.name, r.items.length > 1 ? t('itemCount', { count: r.items.length }) : null, r.created_by.full_name.split(' ')[0]].filter(Boolean).join(' · ')}
                            </span>
                          </span>
                          <RowBadge items={r.items} />
                          {income
                            ? <span className="shrink-0 text-label text-income-text">+{formatIDR(r.total_amount)}</span>
                            : <span className="shrink-0 text-label text-text">{formatIDR(r.total_amount)}</span>}
                        </Link>
                      </li>
                      );
                    })}
                  </ul>
                </div>
              ))}
            </div>
          );
        })}
        {list.hasNextPage ? (
          <div className="border-t border-border p-3">
            <Button variant="secondary" className="w-full" onClick={() => void list.fetchNextPage()} disabled={list.isFetchingNextPage}>
              {list.isFetchingNextPage ? t('loadingMore') : t('loadMore')}
            </Button>
          </div>
        ) : null}
      </section>
    );
  }

  return (
    <>
      <div className="flex items-start justify-between gap-3">
        <div className="grid gap-1">
          <h1 className="text-title text-text">{t('title')}</h1>
          <p className="text-body-sm text-text-muted">{t('lead')}</p>
        </div>
        <Link href={`/h/${householdId}/transactions/import`}
          className="inline-flex min-h-11 shrink-0 items-center gap-2 rounded-sm border border-border-strong bg-surface px-4 text-body-sm font-semibold text-text hover:bg-surface-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus-ring">
          {t('import')}
        </Link>
      </div>
      <section className="grid gap-3 rounded-md border border-border bg-surface p-4 shadow-1" aria-label={t('filtersLabel')}>
        <Input type="search" aria-label={t('search')} placeholder={t('searchPlaceholder')} value={q} onChange={(e) => setQ(e.target.value)} />
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
          <Field id="f-type" label={t('type')}>
            {(aria) => (
              <Select
                {...aria}
                value={type}
                onValueChange={(v) => { setType(v as '' | 'expense' | 'income'); setCategoryId(''); }}
                options={[
                  { value: '', label: t('typeAll') },
                  { value: 'expense', label: t('typeExpense') },
                  { value: 'income', label: t('typeIncome') },
                ]}
              />
            )}
          </Field>
          <Field id="f-range" label={t('period')}>
            {(aria) => (
              <Select
                {...aria}
                value={range}
                onValueChange={(v) => setRange(v as Range)}
                options={[
                  { value: 'all', label: t('rangeAll') },
                  { value: 'this-month', label: t('rangeThisMonth') },
                  { value: 'last-month', label: t('rangeLastMonth') },
                  { value: 'custom', label: t('rangeCustom') },
                ]}
              />
            )}
          </Field>
          <Field id="f-category" label={t('category')}>
            {(aria) => (
              <Select
                {...aria}
                value={categoryId}
                onValueChange={setCategoryId}
                options={[
                  { value: '', label: t('allCategories') },
                  ...(categories.data ?? []).map((c) => ({ value: c.id, label: c.archived_at ? t('archivedOption', { name: c.name }) : c.name })),
                ]}
              />
            )}
          </Field>
        </div>
        {range === 'custom' ? (
          <div className="grid grid-cols-2 gap-3">
            <Field id="f-from" label={t('from')} error={badRange ? t('badRange') : undefined}>
              {(aria) => <Input {...aria} type="date" max={today} value={custom.from} onChange={(e) => setCustom({ ...custom, from: e.target.value })} />}
            </Field>
            <Field id="f-to" label={t('to')}>
              {(aria) => <Input {...aria} type="date" max={today} value={custom.to} onChange={(e) => setCustom({ ...custom, to: e.target.value })} />}
            </Field>
          </div>
        ) : null}
        {first && first.meta.total_items > 0 ? (
          <p className="flex justify-between gap-2 rounded-sm bg-surface-muted px-3 py-2 text-body-sm" aria-label={t('rangeTotalLabel')}>
            <span>{range === 'all' ? t('countAll', { count: first.meta.total_items }) : t('countRange', { count: first.meta.total_items, from: formatShortDate(rangeDates(range, today, custom).from ?? rows.at(-1)?.transaction_date ?? today), to: formatShortDate(rangeDates(range, today, custom).to ?? today) })}</span>
            <span className="flex flex-wrap justify-end gap-x-3">
              {type !== 'income' ? <strong>{formatIDR(first.summary.total_amount)}</strong> : null}
              {first.summary.income_amount > 0 ? <strong className="text-income-text" aria-label={t('incomeTotal')}>+{formatIDR(first.summary.income_amount)}</strong> : null}
            </span>
          </p>
        ) : null}
      </section>
      {body}
      <Toast message={toast} onClose={() => setToast(null)} />
    </>
  );
}

/** BR-031 rule 4: the item with the largest change, "+N" for the others, all in the details. */
function RowBadge({ items }: { items: Transaction['items'] }) {
  const changeText = usePriceChangeText();
  const changed = changedItems(items);
  const top = changed[0];
  if (!top) return null;
  const detail = changed.map((c) => changeText(c.pc, c.name)).join(' · ');
  return <PriceChangeBadge change={top.pc.change} extra={changed.length - 1} detail={detail} focusable={false} />;
}
