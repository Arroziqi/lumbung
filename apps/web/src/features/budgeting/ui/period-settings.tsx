'use client';

import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { useState } from 'react';
import { ApiError } from '@/shared/api/problem';
import { formatIDR } from '@/shared/lib/money';
import { Button } from '@/shared/ui/button';
import { Field } from '@/shared/ui/field';
import { Notice } from '@/shared/ui/notice';
import { Select } from '@/shared/ui/select';
import { useCancelPeriodChange, useChangeStartDay, usePeriodSettings } from '../api/periods';
import { addDays, formatPeriodLabel, formatRange } from '../model/period';

const fullDate = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' });
const days = Array.from({ length: 28 }, (_, i) => String(i + 1));

/**
 * S-22 Periode anggaran (US-040, SRS-PER-001, 002; a section of S-15): the start day 1–28.
 * Only the owner changes it; a change applies after the current period, with a
 * transition period and its suggested budget (BR-033). Members see it read-only.
 */
export function PeriodSettings({ householdId, isOwner }: { householdId: string; isOwner: boolean }) {
  const t = useTranslations('budgeting.period');
  const te = useTranslations('errors');
  const q = usePeriodSettings(householdId);
  const change = useChangeStartDay(householdId);
  const cancel = useCancelPeriodChange(householdId);
  const [chosen, setChosen] = useState<string | null>(null);
  const [notice, setNotice] = useState<{ tone: 'success' | 'danger'; text: string } | null>(null);

  if (q.isPending) return <div className="h-40 animate-pulse rounded-md bg-surface-muted" aria-busy="true" aria-label={t('loading')} />;
  if (q.isError) return <Notice tone="danger">{te('internal_error')}</Notice>;
  const s = q.data;
  const pending = s.pending_change;
  const scheduled = String(pending?.start_day ?? s.start_day);
  const value = chosen ?? scheduled;
  const fail = (e: unknown) => {
    const code = e instanceof ApiError ? e.code : 'unknown';
    setNotice({ tone: 'danger', text: te.has(code) ? te(code) : te('unknown') });
  };
  const save = async () => {
    setNotice(null);
    try {
      const d = await change.mutateAsync(Number(value));
      setChosen(null);
      setNotice({ tone: 'success', text: d.pending_change ? t('scheduled') : t('unchanged', { day: d.start_day }) });
    } catch (e) {
      fail(e);
    }
  };
  const doCancel = async () => {
    setNotice(null);
    try {
      await cancel.mutateAsync();
      setChosen(null);
      setNotice({ tone: 'success', text: t('cancelled') });
    } catch (e) {
      fail(e);
    }
  };

  return (
    <section className="grid gap-4 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6" aria-labelledby="period-title">
      <h2 id="period-title" className="text-heading text-text">{t('title')}</h2>
      {notice ? <Notice tone={notice.tone}>{notice.text}</Notice> : null}
      <p className="text-body-sm text-text">
        {t('current', { label: formatPeriodLabel(s.current_period) })}
        {s.current_period.is_transition ? <span className="ml-2 rounded-full bg-info-soft px-2 py-0.5 text-caption font-semibold text-info-text">{t('transitionBadge', { days: s.current_period.day_count })}</span> : null}
      </p>
      <Field id="period-start-day" label={t('startDay')} help={t('startDayHelp')}>
        {(aria) => (
          <Select {...aria} disabled={!isOwner} value={value} onValueChange={setChosen} options={days.map((d) => ({ value: d, label: d }))} />
        )}
      </Field>
      {pending ? (
        <Notice tone="info">
          <strong>{t('effective', { date: fullDate.format(new Date(`${addDays(pending.effective_from, -1)}T00:00:00Z`)) })}</strong>{' '}
          {pending.transition_period
            ? t('transition', {
                range: formatRange(pending.transition_period.start, pending.transition_period.end),
                days: pending.transition_period.day_count,
                day: pending.start_day,
              })
            : t('noTransition', { day: pending.start_day })}
          {pending.transition_period && pending.suggested_amount !== null ? ` ${t('suggested', { amount: formatIDR(pending.suggested_amount) })}` : ''}
        </Notice>
      ) : null}
      {isOwner ? (
        <div className="flex flex-wrap gap-2">
          {value !== scheduled ? (
            <Button onClick={() => void save()} disabled={change.isPending}>{change.isPending ? t('saving') : t('save')}</Button>
          ) : null}
          {pending ? (
            <Button variant="secondary" onClick={() => void doCancel()} disabled={cancel.isPending}>{t('cancel')}</Button>
          ) : null}
          {pending?.transition_period ? (
            <Link className="inline-flex min-h-11 items-center rounded-sm px-4 text-label text-primary-text hover:bg-surface-muted" href={`/h/${householdId}/budgets/${pending.transition_period.period}`}>
              {t('setTransitionBudget')}
            </Link>
          ) : null}
        </div>
      ) : (
        <p className="text-caption text-text-muted">{t('ownerOnly')}</p>
      )}
    </section>
  );
}
