'use client';

import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react';
import { IssueNote, noteMessage, PhotoEntryPanel, stashImportText, TextEntryPanel, warningMessage, type DraftIssue, type DraftNote, type DraftWarning, type EntryDraft, type PhotoReading } from '@/features/capture';
import { ApiError } from '@/shared/api/problem';
import { formatIDR } from '@/shared/lib/money';
import { Button } from '@/shared/ui/button';
import { Field, Input } from '@/shared/ui/field';
import { Icon } from '@/shared/ui/icon';
import { Select } from '@/shared/ui/select';
import { Notice } from '@/shared/ui/notice';
import { PriceChangeBadge, usePriceChangeText } from '@/shared/ui/price-change-badge';
import { Toast } from '@/shared/ui/toast';
import { useCategories } from '../api/categories';
import { useDeleteTransaction, useRecordIncome, useRecordTransaction, type ItemSuggestion } from '../api/transactions';
import { NamePills, PricePills } from './suggestion-pills';
import { IncomeForm } from './record-income';
import { formKey, itemSubtotal, newItem, todayIn, toRequest, totalPreview, validateEntry, type EntryErrors, type EntryForm, type EntryItem } from '../model/entry';
import { applyFix, clearIssues, draftToForm } from '../model/draft';

const entryModeKey = 'lumbung.entryMode';
type Mode = 'form' | 'text' | 'photo';

function storedMode(): Mode {
  try {
    const m = window.localStorage.getItem(entryModeKey);
    return m === 'text' || m === 'photo' ? m : 'form';
  } catch {
    return 'form';
  }
}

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
  /** Offer the "Tulis atau tempel" mode (new entries only, UX spec MVP 2 §3.1). */
  allowText?: boolean;
  /** MVP 3: the Pengeluaran · Pemasukan switch (new entries only) and the income form shown instead. */
  typeSwitch?: ReactNode;
  income?: ReactNode;
}

/**
 * S-06 Form pengeluaran (US-009, US-010, US-011): over the current page (a bottom sheet
 * on phones, a dialog on wider screens; AC-009-6): name and price, category and date;
 * quantity/unit and description/notes collapsed; "Tambah item lain" adds items to the same
 * receipt (AC-010-6). The total is a BR-002 preview; the server is authoritative.
 */
export function EntrySheet({ householdId, initial, title, submitLabel, timeZone, categories, busy, onSubmit, onClose, allowText = false, typeSwitch, income }: EntrySheetProps) {
  const t = useTranslations('ledger.entry');
  const te = useTranslations('errors');
  const tc = useTranslations('capture');
  const changeText = usePriceChangeText();
  const [mode, setMode] = useState<Mode>('form');
  const [text, setText] = useState('');
  const [issues, setIssues] = useState<DraftIssue[]>([]);
  const [warnings, setWarnings] = useState<DraftWarning[]>([]);
  const [draftNotes, setDraftNotes] = useState<DraftNote[]>([]);
  const [draftItems, setDraftItems] = useState<number | null>(null);
  const [handoff, setHandoff] = useState<{ kind: 'messages' | 'tooMany'; count: number } | null>(null);
  /** The form was filled from a photo (US-050): shown as a notice. */
  const [fromPhoto, setFromPhoto] = useState(false);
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
    setMode(allowText && initial ? storedMode() : 'form');
    setText('');
    setIssues([]);
    setWarnings([]);
    setDraftNotes([]);
    setDraftItems(null);
    setHandoff(null);
    setFromPhoto(false);
  }, [initial, allowText]);

  const chooseMode = (m: Mode) => {
    setMode(m);
    try {
      window.localStorage.setItem(entryModeKey, m);
    } catch {
      // storage disabled: the form stays the default
    }
  };

  /** A parsed draft becomes the normal form; its issues sit on the fields (US-026, US-027). */
  const loadDrafts = (drafts: EntryDraft[]) => {
    const d = drafts[0];
    if (!d || !form) return;
    // A WhatsApp export with several messages, or more than 100 items, goes to S-19 Impor
    // with its text (BR-030 rule 3, UX spec MVP 2 §3.1).
    if (drafts.length > 1) return setHandoff({ kind: 'messages', count: drafts.length });
    if (d.issues.some((x) => x.code === 'too_many_items')) return setHandoff({ kind: 'tooMany', count: d.items.length });
    setHandoff(null);
    setForm(draftToForm(d, form));
    setIssues(d.issues);
    setWarnings(d.warnings);
    setDraftNotes(d.notes);
    setDraftItems(d.items.length);
    setErrors({});
    setFormError(null);
    setShowMore(Boolean(d.description));
    setFromPhoto(false);
    setMode('form');
  };

  /** A photo reading (US-050): its text stays for "Lihat teks", its draft fills the form. */
  const loadPhoto = (r: PhotoReading) => {
    setText(r.text ?? '');
    loadDrafts(r.drafts);
    setFromPhoto(true);
  };

  /** Nothing read from the photo, or the reader is off: write it in the text mode instead. */
  const writeInstead = (value: string) => {
    setText(value);
    setHandoff(null);
    setMode('text');
  };

  const fix = (issue: DraftIssue, value: string | null) => {
    if (!form) return;
    setForm(applyFix(form, issue, value));
    setIssues((xs) => xs.filter((x) => x !== issue));
  };
  const issuesFor = (item: number | null, field: string) => issues.filter((x) => x.item_index === item && x.field === field);
  const categoryName = (id: string) => categories.find((c) => c.id === id)?.name ?? id;
  const issueNotes = (list: DraftIssue[]) =>
    list.map((x, k) => (
      <IssueNote key={`${x.code}-${x.item_index}-${x.field}-${k}`} issue={x} onFix={(v) => fix(x, v)}
        label={x.code === 'unknown_category' ? categoryName : x.code === 'ambiguous_discount' ? (c) => form?.items[Number(c)]?.name || t('itemLabel', { n: Number(c) + 1 }) : undefined} />
    ));

  useEffect(() => {
    const d = dialog.current;
    if (!d) return;
    if (form && !d.open) d.showModal?.();
    if (!form && d.open) d.close();
  }, [form]);

  const setItem = (i: number, patch: Partial<EntryItem>) => {
    if (!form) return;
    const priced = 'price' in patch || 'unit' in patch || 'basis' in patch || 'qty' in patch;
    setForm({ ...form, items: form.items.map((it, j) => (j === i ? { ...it, ...(priced ? { priceChange: null } : {}), ...patch } : it)) });
    setIssues((xs) => clearIssues(xs, { item: i, keys: Object.keys(patch) }));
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
    if (issues.length) {
      setFormError(tc('draft.blocked', { count: issues.length }));
      return;
    }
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
          {(aria) => <Input {...aria} aria-invalid={aria['aria-invalid'] || issuesFor(i, 'name').length > 0 || undefined} autoComplete="off" placeholder={t('namePlaceholder')} value={it.name} onChange={(e) => setItem(i, { name: e.target.value })} />}
        </Field>
        {issueNotes(issuesFor(i, 'name'))}
        <NamePills householdId={householdId} name={it.name} onPick={(sug) => pickName(i, it.key, sug)} />
        <Field id={`e-price-${it.key}`} label={it.basis === 'unit' ? t('pricePerUnit', { unit: it.unit || t('unitFallback') }) : t('price')}
          help={sub !== null ? t('subtotal', { amount: formatIDR(sub) }) : t('priceHelp')} error={msg(`${p}.price`)}>
          {(aria) => <Input {...aria} aria-invalid={aria['aria-invalid'] || issuesFor(i, 'price').length > 0 || undefined} inputMode="decimal" autoComplete="off" placeholder={t('pricePlaceholder')} value={it.price} onChange={(e) => setItem(i, { price: e.target.value })} />}
        </Field>
        {issueNotes(issuesFor(i, 'price'))}
        {(it.notes?.length || it.priceChange) ? (
          <div className="flex flex-wrap items-center gap-2 text-caption text-text-muted">
            {it.priceChange ? <PriceChangeBadge change={it.priceChange.change} detail={changeText(it.priceChange)} align="start" /> : null}
            {(it.notes ?? []).map((n, k) => { const m = noteMessage(n); return <span key={k}>{tc(m.key, m.values)}</span>; })}
          </div>
        ) : null}
        <PricePills householdId={householdId} name={it.name} price={it.price} onPick={(amount) => setItem(i, { price: String(amount), basis: 'total' })} />
        <details open={it.open || issuesFor(i, 'unit').length > 0} onToggle={(e) => { const o = (e.currentTarget as HTMLDetailsElement).open; if (o !== it.open) setItem(i, { open: o }); }}>
          <summary className="cursor-pointer text-body-sm font-semibold text-primary-text">{t('qtyToggle')}</summary>
          <div className="mt-3 grid gap-3">
            <div className="grid grid-cols-2 gap-3">
              <Field id={`e-qty-${it.key}`} label={t('quantity')} error={msg(`${p}.quantity`)}>
                {(aria) => <Input {...aria} inputMode="decimal" value={it.qty} onChange={(e) => setItem(i, { qty: e.target.value })} />}
              </Field>
              <Field id={`e-unit-${it.key}`} label={t('unit')} error={msg(`${p}.unit`)}>
                {(aria) => <Input {...aria} aria-invalid={aria['aria-invalid'] || issuesFor(i, 'unit').length > 0 || undefined} list="lumbung-units" value={it.unit} onChange={(e) => setItem(i, { unit: e.target.value })} />}
              </Field>
            </div>
            {issueNotes(issuesFor(i, 'unit'))}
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
      {form && income ? (
        <div className="flex max-h-[90dvh] flex-col">
          <div className="flex items-center justify-between border-b border-border px-4 py-3">
            <h2 id="entry-title" className="text-heading">{title}</h2>
            <Button type="button" size="sm" variant="ghost" onClick={onClose}>{t('close')}</Button>
          </div>
          {typeSwitch}
          {income}
        </div>
      ) : form ? (
        <form onSubmit={submit} noValidate className="flex max-h-[90dvh] flex-col">
          <div className="flex items-center justify-between border-b border-border px-4 py-3">
            <h2 id="entry-title" className="text-heading">{title}</h2>
            <Button type="button" size="sm" variant="ghost" onClick={onClose}>{t('close')}</Button>
          </div>
          {typeSwitch}
          {allowText ? (
            <div className="border-b border-border px-4 py-2">
              <div role="group" aria-label={tc('mode.label')} className="flex rounded-sm bg-surface-muted p-1">
                {(['form', 'text', 'photo'] as const).map((m) => (
                  <button key={m} type="button" aria-pressed={mode === m} onClick={() => chooseMode(m)}
                    className="min-h-11 flex-1 rounded-xs text-body-sm text-text-muted aria-pressed:bg-surface aria-pressed:font-semibold aria-pressed:text-text aria-pressed:shadow-1 focus-visible:outline-2 focus-visible:outline-focus-ring">
                    {tc(`mode.${m}`)}
                  </button>
                ))}
              </div>
            </div>
          ) : null}
          {mode === 'text' ? (
            <div className="overflow-y-auto px-4 py-4">
              {handoff ? (
                <div className="mb-4 grid gap-2">
                  <Notice tone="info">{handoff.kind === 'messages' ? tc('text.messages', { count: handoff.count }) : tc('text.tooMany')}</Notice>
                  <Link href={`/h/${householdId}/transactions/import`} onClick={() => stashImportText(text)}
                    className="inline-flex min-h-11 w-fit items-center rounded-sm bg-primary px-4 text-body-sm font-semibold text-on-primary hover:bg-primary-hover focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus-ring">
                    {tc('text.openImport')}
                  </Link>
                </div>
              ) : null}
              <TextEntryPanel householdId={householdId} text={text} onTextChange={(v) => { setText(v); setHandoff(null); }} onDrafts={loadDrafts} />
            </div>
          ) : null}
          {mode === 'photo' ? (
            <div className="overflow-y-auto px-4 py-4">
              <PhotoEntryPanel householdId={householdId} onRead={loadPhoto} onWriteInstead={writeInstead} />
            </div>
          ) : null}
          <div className={mode !== 'form' ? 'hidden' : 'grid gap-4 overflow-y-auto px-4 py-4'}>
            {formError ? <Notice tone="danger">{formError}</Notice> : null}
            {msg('items') ? <Notice tone="danger">{msg('items')}</Notice> : null}
            {draftItems !== null ? (
              <div className="grid gap-2">
                {fromPhoto ? <Notice tone="info">{tc('photo.fromPhoto')}</Notice> : null}
                <Notice tone={issues.length ? 'warning' : 'info'}>
                  {issues.length ? tc('draft.issues', { count: issues.length }) : tc('draft.clean', { count: draftItems })}
                </Notice>
                {warnings.map((w, k) => {
                  const m = warningMessage(w);
                  return (
                    <Notice key={k} tone="warning">
                      {tc(m.key, m.values)}
                      {w.duplicate ? <> <Link className="font-semibold underline" href={`/h/${householdId}/transactions/${w.duplicate.transaction_id}`}>{tc('warnings.duplicateOpen')}</Link></> : null}
                    </Notice>
                  );
                })}
                {issueNotes(issues.filter((x) => x.item_index === null && ['line', 'columns', 'items'].includes(x.field)))}
                <button type="button" className="w-fit text-body-sm font-semibold text-primary-text hover:underline" onClick={() => setMode('text')}>{fromPhoto ? tc('photo.showText') : tc('draft.showText')}</button>
              </div>
            ) : null}
            {form.items[0] ? itemBlock(form.items[0], 0, form.items.length) : null}
            <div className="grid grid-cols-2 gap-3">
              <Field id="e-category" label={t('category')} error={msg('category_id')}>
                {(aria) => (
                  <Select
                    {...aria}
                    value={form.categoryId}
                    onValueChange={(v) => { setForm({ ...form, categoryId: v }); setIssues((xs) => clearIssues(xs, { field: 'category' })); }}
                    options={categories.map((c) => ({ value: c.id, label: c.name }))}
                  />
                )}
              </Field>
              <Field id="e-date" label={t('date')} error={msg('transaction_date')}>
                {(aria) => <Input {...aria} type="date" max={todayIn(timeZone)} value={form.date} onChange={(e) => { setForm({ ...form, date: e.target.value }); setIssues((xs) => clearIssues(xs, { field: 'date' })); }} />}
              </Field>
            </div>
            {draftNotes.filter((n) => n.code.startsWith('category_') || n.code === 'voided').map((n, k) => { const m = noteMessage(n); return <span key={k} className="-mt-2 text-caption text-text-muted">{tc(m.key, m.values)}</span>; })}
            {issueNotes([...issuesFor(null, 'category'), ...issuesFor(null, 'date')])}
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
          <div className={mode !== 'form' ? 'hidden' : 'flex items-center justify-between gap-3 border-t border-border px-4 py-3'}>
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

/** The event that opens S-06 on Pemasukan from elsewhere (S-05 "Catat pemasukan", MVP 3). */
const openIncomeEvent = 'lumbung:record-income';

/** Opens the entry sheet on Pemasukan (the "+ Catat" button listens; S-05 empty state). */
export function openIncomeEntry() {
  window.dispatchEvent(new Event(openIncomeEvent));
}

/** "+ Catat" (US-009, US-010): opens S-06 empty; after saving, a toast with "Batalkan". */
export function RecordExpenseButton({ householdId, timeZone }: { householdId: string; timeZone: string }) {
  const t = useTranslations('ledger.entry');
  const categories = useCategories(householdId);
  const record = useRecordTransaction(householdId);
  const recordIncome = useRecordIncome(householdId);
  const remove = useDeleteTransaction(householdId);
  const ti = useTranslations('ledger.income');
  const [initial, setInitial] = useState<EntryForm | null>(null);
  const [type, setType] = useState<'expense' | 'income'>('expense');
  const [toast, setToast] = useState<{ message: string; undoId?: string } | null>(null);

  useEffect(() => {
    const open = () => {
      setType('income');
      setInitial(freshForm(householdId, timeZone, categories.data ?? []));
    };
    window.addEventListener(openIncomeEvent, open);
    return () => window.removeEventListener(openIncomeEvent, open);
  }, [householdId, timeZone, categories.data]);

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

  const switcher = (
    <div className="border-b border-border px-4 py-2">
      <div role="group" aria-label={ti('typeLabel')} className="flex rounded-sm bg-surface-muted p-1">
        {(['expense', 'income'] as const).map((k) => (
          <button key={k} type="button" aria-pressed={type === k} onClick={() => setType(k)}
            className="min-h-11 flex-1 rounded-xs text-body-sm text-text-muted aria-pressed:bg-surface aria-pressed:font-semibold aria-pressed:text-text aria-pressed:shadow-1 focus-visible:outline-2 focus-visible:outline-focus-ring">
            {ti(k === 'expense' ? 'typeExpense' : 'typeIncome')}
          </button>
        ))}
      </div>
    </div>
  );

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
        onClick={() => { setType('expense'); setInitial(freshForm(householdId, timeZone, categories.data ?? [])); }}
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
        title={type === 'income' ? ti('title') : t('title')}
        submitLabel={t('save')}
        timeZone={timeZone}
        categories={categories.data ?? []}
        busy={record.isPending}
        onSubmit={save}
        onClose={() => setInitial(null)}
        allowText
        typeSwitch={switcher}
        income={type === 'income' ? (
          <IncomeForm householdId={householdId} timeZone={timeZone} busy={recordIncome.isPending}
            onSubmit={async (body) => {
              const saved = await recordIncome.mutateAsync(body);
              setInitial(null);
              setToast({ message: ti('saved', { total: formatIDR(saved.total_amount) }), undoId: saved.id });
            }} />
        ) : undefined}
      />
    </>
  );
}
