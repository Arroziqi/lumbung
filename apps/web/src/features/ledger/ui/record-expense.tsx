'use client';

import { useTranslations } from 'next-intl';
import { useEffect, useRef, useState, type FormEvent } from 'react';
import { ApiError } from '@/shared/api/problem';
import { formatIDR } from '@/shared/lib/money';
import { Button } from '@/shared/ui/button';
import { Field, Input } from '@/shared/ui/field';
import { Icon } from '@/shared/ui/icon';
import { Select } from '@/shared/ui/select';
import { Notice } from '@/shared/ui/notice';
import { Toast } from '@/shared/ui/toast';
import { useCategories } from '../api/categories';
import { useDeleteTransaction, useRecordTransaction, type ItemSuggestion } from '../api/transactions';
import { NamePills, PricePills } from './suggestion-pills';
import { formKey, itemSubtotal, newItem, todayIn, toRequest, totalPreview, validateEntry, type EntryErrors, type EntryForm, type EntryItem } from '../model/entry';

const lastCategoryKey = (householdId: string) => `lumbung.lastCategory.${householdId}`;

function freshForm(householdId: string, timeZone: string, categories: { id: string }[]): EntryForm {
  let last: string | null = null;
  try {
    last = window.localStorage.getItem(lastCategoryKey(householdId));
  } catch {
    // storage disabled: fall back to the first category
  }
  const categoryId = categories.some((c) => c.id === last) ? (last as string) : (categories[0]?.id ?? '');
  return { items: [newItem()], categoryId, date: todayIn(timeZone), description: '', notes: '' };
}

/** A category the form may offer: the active ones, plus the transaction's own if archived. */
interface Option {
  id: string;
  name: string;
}

interface EntrySheetProps {
  householdId: string;
  /** null = closed. */
  initial: EntryForm | null;
  title: string;
  submitLabel: string;
  timeZone: string;
  categories: Option[];
  busy: boolean;
  /** Saves the form; throws ApiError on failure. */
  onSubmit: (form: EntryForm) => Promise<void>;
  onClose: () => void;
}

/**
 * S-06 Form pengeluaran (US-009, US-010, US-011): over the current page (a bottom sheet
 * on phones, a dialog on wider screens; AC-009-6): name and price, category and date;
 * quantity/unit and description/notes collapsed; "Tambah item lain" adds items to the same
 * receipt (AC-010-6). The total is a BR-002 preview; the server is authoritative.
 */
export function EntrySheet({ householdId, initial, title, submitLabel, timeZone, categories, busy, onSubmit, onClose }: EntrySheetProps) {
  const t = useTranslations('ledger.entry');
  const te = useTranslations('errors');
  const dialog = useRef<HTMLDialogElement>(null);
  const [form, setForm] = useState<EntryForm | null>(initial);
  const [errors, setErrors] = useState<EntryErrors>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [showMore, setShowMore] = useState(false);

  useEffect(() => {
    setForm(initial); // eslint-disable-line react-hooks/set-state-in-effect -- a new opening starts from the given form
    setErrors({});
    setFormError(null);
    setShowMore(Boolean(initial && (initial.description || initial.notes)));
  }, [initial]);

  useEffect(() => {
    const d = dialog.current;
    if (!d) return;
    if (form && !d.open) d.showModal?.();
    if (!form && d.open) d.close();
  }, [form]);

  const setItem = (i: number, patch: Partial<EntryItem>) => {
    if (!form) return;
    setForm({ ...form, items: form.items.map((it, j) => (j === i ? { ...it, ...patch } : it)) });
    setErrors((e) => {
      const next = { ...e };
      for (const k of Object.keys(patch)) delete next[`items[${i}].${k === 'qty' ? 'quantity' : k}`];
      return next;
    });
  };

  /** AC-009-5: fill the name; for the first item use its usual category; go to the price. */
  const pickName = (i: number, key: number, sug: ItemSuggestion) => {
    if (!form) return;
    setForm({
      ...form,
      categoryId: i === 0 && sug.category ? sug.category.id : form.categoryId,
      items: form.items.map((it, j) => (j === i ? { ...it, name: sug.name } : it)),
    });
    setErrors((e) => {
      const next = { ...e };
      delete next[`items[${i}].name`];
      return next;
    });
    window.setTimeout(() => document.getElementById(`e-price-${key}`)?.focus(), 0);
  };

  const msg = (key: string) => {
    const code = errors[key];
    if (!code) return undefined;
    return t.has(`errors.${code}`) ? t(`errors.${code}`) : t('errors.invalid');
  };

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    if (!form) return;
    setFormError(null);
    const found = validateEntry(form, todayIn(timeZone));
    setErrors(found);
    if (Object.keys(found).length) return;
    try {
      await onSubmit(form);
    } catch (err) {
      const fields = err instanceof ApiError ? (err.fields ?? []) : [];
      if (fields.length) {
        setErrors(Object.fromEntries(fields.map((f) => [formKey(f.field), f.code])));
        return;
      }
      const code = err instanceof ApiError ? err.code : 'unknown';
      setFormError(te.has(code) ? te(code) : te('unknown'));
    }
  };

  const total = form ? totalPreview(form.items) : 0;
  const itemBlock = (it: EntryItem, i: number, count: number) => {
    const sub = itemSubtotal(it);
    const p = `items[${i}]`;
    return (
      <div key={it.key} className={count > 1 ? 'grid gap-3 rounded-md border border-border p-3' : 'grid gap-3'} role="group" aria-label={t('itemLabel', { n: i + 1 })}>
        {count > 1 ? (
          <div className="flex items-center justify-between">
            <strong className="text-label text-text">{t('itemLabel', { n: i + 1 })}</strong>
            <Button type="button" size="sm" variant="ghost" onClick={() => setForm({ ...(form as EntryForm), items: (form as EntryForm).items.filter((_, j) => j !== i) })}>
              {t('removeItem', { n: i + 1 })}
            </Button>
          </div>
        ) : null}
        <Field id={`e-name-${it.key}`} label={t('name')} error={msg(`${p}.name`)}>
          {(aria) => <Input {...aria} autoComplete="off" placeholder={t('namePlaceholder')} value={it.name} onChange={(e) => setItem(i, { name: e.target.value })} />}
        </Field>
        <NamePills householdId={householdId} name={it.name} onPick={(sug) => pickName(i, it.key, sug)} />
        <Field id={`e-price-${it.key}`} label={it.basis === 'unit' ? t('pricePerUnit', { unit: it.unit || t('unitFallback') }) : t('price')}
          help={sub !== null ? t('subtotal', { amount: formatIDR(sub) }) : t('priceHelp')} error={msg(`${p}.price`)}>
          {(aria) => <Input {...aria} inputMode="decimal" autoComplete="off" placeholder={t('pricePlaceholder')} value={it.price} onChange={(e) => setItem(i, { price: e.target.value })} />}
        </Field>
        <PricePills householdId={householdId} name={it.name} price={it.price} onPick={(amount) => setItem(i, { price: String(amount), basis: 'total' })} />
        <details open={it.open} onToggle={(e) => { const o = (e.currentTarget as HTMLDetailsElement).open; if (o !== it.open) setItem(i, { open: o }); }}>
          <summary className="cursor-pointer text-body-sm font-semibold text-primary-text">{t('qtyToggle')}</summary>
          <div className="mt-3 grid gap-3">
            <div className="grid grid-cols-2 gap-3">
              <Field id={`e-qty-${it.key}`} label={t('quantity')} error={msg(`${p}.quantity`)}>
                {(aria) => <Input {...aria} inputMode="decimal" value={it.qty} onChange={(e) => setItem(i, { qty: e.target.value })} />}
              </Field>
              <Field id={`e-unit-${it.key}`} label={t('unit')} error={msg(`${p}.unit`)}>
                {(aria) => <Input {...aria} list="lumbung-units" value={it.unit} onChange={(e) => setItem(i, { unit: e.target.value })} />}
              </Field>
            </div>
            <fieldset className="grid gap-1.5">
              <legend className="text-label text-text">{t('basisLabel')}</legend>
              <div className="flex gap-2">
                {(['total', 'unit'] as const).map((b) => (
                  <Button key={b} type="button" size="sm" variant={it.basis === b ? 'primary' : 'secondary'} aria-pressed={it.basis === b} onClick={() => setItem(i, { basis: b })}>
                    {t(b === 'total' ? 'basisTotal' : 'basisUnit')}
                  </Button>
                ))}
              </div>
            </fieldset>
          </div>
        </details>
      </div>
    );
  };

  return (
    <dialog
      ref={dialog}
      aria-labelledby="entry-title"
      onCancel={(e) => { e.preventDefault(); onClose(); }}
      className="m-auto w-[min(34rem,calc(100%-2rem))] rounded-md border border-border bg-surface p-0 text-text shadow-1 backdrop:bg-scrim max-sm:mb-0 max-sm:w-full max-sm:max-w-none max-sm:rounded-b-none"
    >
      {form ? (
        <form onSubmit={submit} noValidate className="flex max-h-[90dvh] flex-col">
          <div className="flex items-center justify-between border-b border-border px-4 py-3">
            <h2 id="entry-title" className="text-heading">{title}</h2>
            <Button type="button" size="sm" variant="ghost" onClick={onClose}>{t('close')}</Button>
          </div>
          <div className="grid gap-4 overflow-y-auto px-4 py-4">
            {formError ? <Notice tone="danger">{formError}</Notice> : null}
            {msg('items') ? <Notice tone="danger">{msg('items')}</Notice> : null}
            {form.items[0] ? itemBlock(form.items[0], 0, form.items.length) : null}
            <div className="grid grid-cols-2 gap-3">
              <Field id="e-category" label={t('category')} error={msg('category_id')}>
                {(aria) => (
                  <Select
                    {...aria}
                    value={form.categoryId}
                    onValueChange={(v) => setForm({ ...form, categoryId: v })}
                    options={categories.map((c) => ({ value: c.id, label: c.name }))}
                  />
                )}
              </Field>
              <Field id="e-date" label={t('date')} error={msg('transaction_date')}>
                {(aria) => <Input {...aria} type="date" max={todayIn(timeZone)} value={form.date} onChange={(e) => setForm({ ...form, date: e.target.value })} />}
              </Field>
            </div>
            {form.items.slice(1).map((it, j) => itemBlock(it, j + 1, form.items.length))}
            <Button type="button" variant="ghost" onClick={() => setForm({ ...form, items: [...form.items, newItem()] })}>{t('addItem')}</Button>
            <details open={showMore} onToggle={(e) => setShowMore((e.currentTarget as HTMLDetailsElement).open)}>
              <summary className="cursor-pointer text-body-sm font-semibold text-primary-text">{t('moreToggle')}</summary>
              <div className="mt-3 grid gap-3">
                <Field id="e-desc" label={t('description')} error={msg('description')}>
                  {(aria) => <Input {...aria} placeholder={t('descriptionPlaceholder')} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />}
                </Field>
                <Field id="e-notes" label={t('notes')} error={msg('notes')}>
                  {(aria) => (
                    <textarea {...aria} rows={3} value={form.notes} onChange={(e) => setForm({ ...form, notes: e.target.value })}
                      className="w-full rounded-[var(--lb-control-radius)] border-[length:var(--lb-control-border-width)] border-[var(--lb-control-border-color)] bg-[var(--lb-control-bg)] px-[var(--lb-control-padding-x)] py-2 text-[length:var(--lb-control-font-size)] text-text focus:border-[var(--lb-control-border-color-focus)] focus:outline-none" />
                  )}
                </Field>
              </div>
            </details>
          </div>
          <div className="flex items-center justify-between gap-3 border-t border-border px-4 py-3">
            <div>
              <div className="text-caption text-text-muted">{form.items.length > 1 ? t('totalItems', { count: form.items.length }) : t('total')}</div>
              <output aria-label={t('total')} className="text-title text-text">{formatIDR(total)}</output>
            </div>
            <Button type="submit" disabled={busy}>{busy ? t('saving') : submitLabel}</Button>
          </div>
          <datalist id="lumbung-units">
            {['pcs', 'kg', 'gram', 'liter', 'bungkus', 'ikat', 'buah', 'botol'].map((u) => <option key={u} value={u} />)}
          </datalist>
        </form>
      ) : null}
    </dialog>
  );
}

/** "+ Catat" (US-009, US-010): opens S-06 empty; after saving, a toast with "Batalkan". */
export function RecordExpenseButton({ householdId, timeZone }: { householdId: string; timeZone: string }) {
  const t = useTranslations('ledger.entry');
  const categories = useCategories(householdId);
  const record = useRecordTransaction(householdId);
  const remove = useDeleteTransaction(householdId);
  const [initial, setInitial] = useState<EntryForm | null>(null);
  const [toast, setToast] = useState<{ message: string; undoId?: string } | null>(null);

  const save = async (form: EntryForm) => {
    const saved = await record.mutateAsync(toRequest(form));
    try {
      window.localStorage.setItem(lastCategoryKey(householdId), form.categoryId);
    } catch {
      // storage disabled: the default is the first category next time
    }
    setInitial(null);
    setToast({ message: t('saved', { total: formatIDR(saved.total_amount) }), undoId: saved.id });
  };

  const undo = (id: string) => {
    remove.mutate(id, {
      onSuccess: () => setToast({ message: t('undone') }),
      onError: () => setToast({ message: t('undoFailed') }),
    });
  };

  return (
    <>
      {/* Phones and tablets (< lg): a floating round button above the bottom bar (M6); desktops: in the header. */}
      <Button
        size="sm"
        className="max-lg:fixed max-lg:right-4 max-lg:bottom-[calc(var(--lb-nav-bottom-height)+env(safe-area-inset-bottom)+1rem)] max-lg:z-30 max-lg:size-[var(--lb-nav-fab-size)] max-lg:rounded-full max-lg:p-0 max-lg:shadow-2"
        onClick={() => setInitial(freshForm(householdId, timeZone, categories.data ?? []))}
        disabled={categories.isPending}
      >
        <Icon name="plus" size="lg" className="lg:hidden" />
        <span className="max-lg:sr-only">{t('open')}</span>
      </Button>
      <Toast
        message={toast?.message ?? null}
        action={toast?.undoId ? { label: t('undo'), onClick: () => undo(toast.undoId as string) } : undefined}
        onClose={() => setToast(null)}
      />
      <EntrySheet
        householdId={householdId}
        initial={initial}
        title={t('title')}
        submitLabel={t('save')}
        timeZone={timeZone}
        categories={categories.data ?? []}
        busy={record.isPending}
        onSubmit={save}
        onClose={() => setInitial(null)}
      />
    </>
  );
}
