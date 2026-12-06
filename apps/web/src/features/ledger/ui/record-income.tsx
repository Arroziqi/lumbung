'use client';

import { useTranslations } from 'next-intl';
import { useState, type FormEvent } from 'react';
import { ApiError } from '@/shared/api/problem';
import { formatIDR, parseIDR } from '@/shared/lib/money';
import { Button } from '@/shared/ui/button';
import { Field, Input } from '@/shared/ui/field';
import { Notice } from '@/shared/ui/notice';
import { Select } from '@/shared/ui/select';
import { useCategories } from '../api/categories';
import { todayIn } from '../model/entry';

const maxIncome = 100_000_000_000;

/**
 * S-06 income form (MVP 3, US-038, SRS-INC-001): amount, income category, date and an
 * optional note. Income has no items and never counts as spending (SRS-INC-004).
 */
export interface IncomeBody {
  amount: number;
  category_id: string;
  transaction_date: string;
  description: string | null;
}

interface IncomeFormProps {
  householdId: string;
  timeZone: string;
  /** Editing (S-09): the transaction's values; new entries start empty. */
  initial?: { amount: number; categoryId: string; date: string; note: string };
  submitLabel?: string;
  busy: boolean;
  /** Saves; throws ApiError on failure. */
  onSubmit: (body: IncomeBody) => Promise<void>;
}

export function IncomeForm({ householdId, timeZone, initial, submitLabel, busy, onSubmit }: IncomeFormProps) {
  const t = useTranslations('ledger.income');
  const te = useTranslations('errors');
  const tf = useTranslations('ledger.entry.errors');
  const categories = useCategories(householdId, false, 'income');
  const today = todayIn(timeZone);
  const [amount, setAmount] = useState(initial ? String(initial.amount) : '');
  const [categoryId, setCategoryId] = useState(initial?.categoryId ?? '');
  const [date, setDate] = useState(initial?.date ?? today);
  const [note, setNote] = useState(initial?.note ?? '');
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);
  const category = categoryId || categories.data?.[0]?.id || '';
  const parsed = parseIDR(amount);

  const clear = (key: string) => setErrors((e) => {
    const next = { ...e };
    delete next[key];
    return next;
  });

  const msg = (key: string) => {
    const code = errors[key];
    if (!code) return undefined;
    return tf.has(code) ? tf(code) : tf('invalid');
  };

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setFormError(null);
    const found: Record<string, string> = {};
    if (!amount.trim()) found.amount = 'required';
    else if (parsed === null) found.amount = 'invalid_price';
    else if (parsed < 1 || parsed > maxIncome) found.amount = 'out_of_range';
    if (!category) found.category_id = 'required';
    if (!date) found.transaction_date = 'required';
    else if (date > today) found.transaction_date = 'date_in_future';
    setErrors(found);
    if (Object.keys(found).length) return;
    try {
      await onSubmit({ amount: parsed as number, category_id: category, transaction_date: date, description: note.trim() || null });
    } catch (err) {
      const fields = err instanceof ApiError ? (err.fields ?? []) : [];
      if (fields.length) {
        setErrors(Object.fromEntries(fields.map((f) => [f.field, f.code])));
        return;
      }
      const code = err instanceof ApiError ? err.code : 'unknown';
      setFormError(te.has(code) ? te(code) : te('unknown'));
    }
  };

  return (
    <form onSubmit={submit} noValidate className="grid gap-4 overflow-y-auto px-4 py-4">
      {formError ? <Notice tone="danger">{formError}</Notice> : null}
      <Field id="i-amount" label={t('amount')} help={parsed !== null && parsed > 0 ? `= ${formatIDR(parsed)}` : t('amountHelp')} error={msg('amount')}>
        {(aria) => <Input {...aria} inputMode="decimal" autoComplete="off" placeholder={t('amountPlaceholder')} value={amount} onChange={(e) => { setAmount(e.target.value); clear('amount'); }} />}
      </Field>
      <Field id="i-category" label={t('category')} error={msg('category_id')}>
        {(aria) => (
          <Select {...aria} value={category} onValueChange={(v) => { setCategoryId(v); clear('category_id'); }}
            options={(categories.data ?? []).map((c) => ({ value: c.id, label: c.name }))} />
        )}
      </Field>
      <Field id="i-date" label={t('date')} error={msg('transaction_date')}>
        {(aria) => <Input {...aria} type="date" max={today} value={date} onChange={(e) => { setDate(e.target.value); clear('transaction_date'); }} />}
      </Field>
      <Field id="i-note" label={t('note')} error={msg('description')}>
        {(aria) => <Input {...aria} value={note} onChange={(e) => { setNote(e.target.value); clear('description'); }} />}
      </Field>
      <p className="m-0 text-caption text-text-muted">{t('hint')}</p>
      <Button type="submit" disabled={busy || categories.isPending}>{busy ? t('saving') : (submitLabel ?? t('save'))}</Button>
    </form>
  );
}
