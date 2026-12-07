'use client';

import { useTranslations } from 'next-intl';
import { useState, type FormEvent } from 'react';
import { ApiError } from '@/shared/api/problem';
import { formatIDR, parseIDR } from '@/shared/lib/money';
import { Button } from '@/shared/ui/button';
import { Field, Input } from '@/shared/ui/field';
import { Notice } from '@/shared/ui/notice';
import { useBudget, useBudgetRevisions, usePutBudget, type BudgetDetail } from '../api/budgets';
import { usePeriodsAround } from '../api/periods';
import { formatPercent, formatPeriod, formatPeriodLabel, formatSegment, isMonthKey, suggestedBudget } from '../model/period';
import { PeriodNav } from './period-nav';

const statusClass: Record<string, string> = {
  closed: 'bg-surface-muted text-text-muted',
  current: 'bg-primary-soft text-primary-text',
  planned: 'bg-info-soft text-info-text',
};

/**
 * S-10 Anggaran (US-015..US-017, US-040): the budget period's budget, spending and
 * remaining; the weekly targets (untracked weeks say so); the history. Owners set or
 * change it; a new period starts from the last period's amount (AC-015-2), a transition
 * period from last amount × days ÷ 30 (BR-033 rule 3). Periods are the household's
 * (ADR-0031), labelled by month or range (BR-032 rule 2).
 */
export function BudgetPage({ householdId, period, isOwner }: { householdId: string; period: string; isOwner: boolean }) {
  const t = useTranslations('budgeting');
  const te = useTranslations('errors');
  const budget = useBudget(householdId, period);
  const around = usePeriodsAround(householdId, period);
  const prevKey = around.data?.prev?.period;
  const previous = useBudget(householdId, prevKey ?? '');
  const cur = around.data?.current;
  const label = cur ? formatPeriodLabel(cur) : isMonthKey(period) ? formatPeriod(period) : period;
  const revisions = useBudgetRevisions(householdId, period, Boolean(budget.data));
  const put = usePutBudget(householdId, period);
  const [editing, setEditing] = useState(false);
  const [amount, setAmount] = useState('');
  const [reason, setReason] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const base = `/h/${householdId}/budgets`;

  const startEdit = (prefill: number | undefined) => {
    setAmount(prefill !== undefined ? String(prefill) : '');
    setReason('');
    setError(null);
    setNotice(null);
    setEditing(true);
  };

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    const value = parseIDR(amount);
    if (value === null || value < 0) return setError(t('invalidAmount'));
    try {
      await put.mutateAsync({ amount: value, reason: reason.trim() || null });
      setEditing(false);
      setNotice(t('saved'));
    } catch (err) {
      const field = err instanceof ApiError ? err.fields?.[0] : undefined;
      if (field?.code === 'period_too_far') return setError(t('tooFar'));
      if (field) return setError(t('invalidAmount'));
      const code = err instanceof ApiError ? err.code : 'unknown';
      setError(te.has(code) ? te(code) : te('unknown'));
    }
  };

  const form = (
    <form className="grid gap-3" onSubmit={submit} noValidate aria-label={t('formLabel')}>
      <Field id="b-amount" label={t('amount')} help={t('amountHelp')} error={error ?? undefined}>
        {(aria) => <Input {...aria} inputMode="decimal" autoComplete="off" placeholder="2jt, 2.500.000" value={amount} onChange={(e) => { setAmount(e.target.value); setError(null); }} />}
      </Field>
      {parseIDR(amount) !== null ? <p className="text-caption text-text-muted">= {formatIDR(parseIDR(amount))}</p> : null}
      {budget.data ? (
        <Field id="b-reason" label={t('reason')}>
          {(aria) => <Input {...aria} placeholder={t('reasonPlaceholder')} value={reason} onChange={(e) => setReason(e.target.value)} />}
        </Field>
      ) : null}
      <div className="flex gap-2">
        <Button type="submit" disabled={put.isPending}>{put.isPending ? t('saving') : t('save')}</Button>
        <Button type="button" variant="secondary" onClick={() => setEditing(false)}>{t('cancel')}</Button>
      </div>
    </form>
  );

  const nav = <PeriodNav householdId={householdId} period={period} hrefOf={(k) => `${base}/${k}`} />;

  let body;
  if (budget.isPending) {
    body = <div className="h-48 animate-pulse rounded-md bg-surface-muted" aria-busy="true" aria-label={t('loading')} />;
  } else if (budget.isError) {
    body = <Notice tone="danger">{te('internal_error')}</Notice>;
  } else if (!budget.data) {
    const last = prevKey ? previous.data?.budget.amount : undefined;
    const suggestion = last !== undefined && cur?.is_transition ? suggestedBudget(last, cur.day_count) : last;
    body = (
      <section className="grid gap-3 rounded-md border border-border bg-surface p-6 shadow-1">
        <h2 className="text-heading text-text">{t('emptyTitle', { period: label })}</h2>
        <p className="text-body text-text-muted">{isOwner ? t('emptyLeadOwner') : t('emptyLeadMember')}</p>
        {isOwner ? (editing ? form : (
          <Button className="w-fit" onClick={() => startEdit(suggestion)}>
            {suggestion !== undefined ? t('setWithSuggestion', { amount: formatIDR(suggestion) }) : t('set')}
          </Button>
        )) : null}
      </section>
    );
  } else {
    body = <Detail d={budget.data} monthly={isMonthKey(budget.data.budget.period)} isOwner={isOwner} editing={editing} form={form} onEdit={() => startEdit(budget.data?.budget.amount)} />;
  }

  return (
    <>
      <h1 className="text-title text-text">{t('title')}</h1>
      {nav}
      {notice ? <Notice tone="success">{notice}</Notice> : null}
      {body}
      {budget.data ? (
        <section className="grid gap-2 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6" aria-labelledby="history-title">
          <h2 id="history-title" className="text-heading text-text">{t('historyTitle')}</h2>
          <ul className="grid divide-y divide-border">
            {(revisions.data ?? []).map((r) => (
              <li key={r.revision_number} className="grid py-2">
                <span className="text-label text-text">{formatIDR(r.amount)}</span>
                <span className="text-caption text-text-muted">
                  {t('revisionMeta', { n: r.revision_number, name: r.changed_by.full_name.split(' ')[0] ?? '', date: new Date(r.created_at).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' }) })}
                  {r.reason ? ` · “${r.reason}”` : ''}
                </span>
              </li>
            ))}
          </ul>
        </section>
      ) : null}
    </>
  );
}

function Detail({ d, monthly, isOwner, editing, form, onEdit }: { d: BudgetDetail; monthly: boolean; isOwner: boolean; editing: boolean; form: React.ReactNode; onEdit: () => void }) {
  const t = useTranslations('budgeting');
  const over = d.remaining_amount < 0;
  const pct = d.utilization_percent;
  const totalTarget = d.segments.reduce((s, x) => s + (x.target_amount ?? 0), 0);
  return (
    <>
      <section className="grid gap-3 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6" aria-labelledby="budget-title">
        <div className="flex items-center justify-between gap-2">
          <h2 id="budget-title" className="text-heading text-text">{t(monthly ? 'monthly' : 'periodBudget')}</h2>
          {isOwner && !editing ? <Button size="sm" variant="secondary" onClick={onEdit}>{t('change')}</Button> : null}
        </div>
        {editing ? form : null}
        <p className="text-title text-text" aria-label={t('amountShown')}>{formatIDR(d.budget.amount)}</p>
        <div className="h-2 overflow-hidden rounded-full bg-surface-muted" role="progressbar" aria-label={t('used')} aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.min(100, pct ?? 0)}>
          <span className={`block h-full ${over ? 'bg-danger-text' : 'bg-primary'}`} style={{ width: `${Math.min(100, pct ?? (d.actual_amount > 0 ? 100 : 0))}%` }} />
        </div>
        <div className="flex justify-between gap-2 text-body-sm">
          <span>{t('used')}: <strong>{formatIDR(d.actual_amount)}{pct !== null ? ` (${formatPercent(pct)}%)` : ''}</strong></span>
          <span className={over ? 'font-semibold text-danger-text' : ''}>{over ? t('over') : t('left')}: <strong>{formatIDR(Math.abs(d.remaining_amount))}</strong></span>
        </div>
      </section>
      <section className="grid gap-2 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6" aria-labelledby="weeks-title">
        <h2 id="weeks-title" className="text-heading text-text">{t('weeksTitle')}</h2>
        <p className="text-caption text-text-muted">{t('weeksLead')}</p>
        <table className="w-full text-body-sm">
          <thead>
            <tr className="border-b border-border text-left text-caption text-text-muted">
              <th className="py-2 font-semibold">{t('week')}</th>
              <th className="py-2 text-right font-semibold">{t('target')}</th>
              <th className="py-2 text-right font-semibold">{t('actual')}</th>
              <th className="py-2 pl-2 font-semibold">{t('status')}</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border">
            {d.segments.map((s) => {
              const overTarget = s.target_amount !== null && s.status !== 'planned' && (s.actual_amount ?? 0) > s.target_amount;
              return (
                <tr key={s.segment_start} className={s.status === 'current' ? 'bg-primary-soft/40' : undefined}>
                  <td className="py-2">
                    {formatSegment(s.segment_start, s.segment_end)}
                    <span className="block text-caption text-text-muted">{t('days', { count: s.day_count })}</span>
                  </td>
                  <td className="py-2 text-right">{s.target_amount === null ? <span className="text-text-muted">{t('untracked')}</span> : formatIDR(s.target_amount)}</td>
                  <td className="py-2 text-right">
                    {s.status === 'planned' ? <span className="text-text-muted">—</span> : formatIDR(s.actual_amount ?? 0)}
                    {overTarget ? <span className="block text-caption font-semibold text-danger-text">{t('overTarget')}</span> : null}
                  </td>
                  <td className="py-2 pl-2">
                    <span className={`rounded-full px-2 py-0.5 text-caption font-semibold ${statusClass[s.status]}`}>{t(`statuses.${s.status}`)}</span>
                  </td>
                </tr>
              );
            })}
          </tbody>
          <tfoot>
            <tr className="border-t border-border">
              <td className="py-2 font-semibold">{t('totalTarget')}</td>
              <td className="py-2 text-right font-semibold" aria-label={t('totalTarget')}>{formatIDR(totalTarget)}</td>
              <td colSpan={2} />
            </tr>
          </tfoot>
        </table>
      </section>
    </>
  );
}
