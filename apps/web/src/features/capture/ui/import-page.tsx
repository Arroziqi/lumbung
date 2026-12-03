'use client';

import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { useEffect, useMemo, useRef, useState } from 'react';
import { ApiError } from '@/shared/api/problem';
import { formatIDR } from '@/shared/lib/money';
import { cn } from '@/shared/lib/cn';
import { Button } from '@/shared/ui/button';
import { Field, Input } from '@/shared/ui/field';
import { Icon } from '@/shared/ui/icon';
import { Notice } from '@/shared/ui/notice';
import { Select } from '@/shared/ui/select';
import type { DraftIssue } from '../api/parse';
import {
  useConfirmImport,
  useImportCategories,
  useImportSheet,
  usePreviewImport,
  useStartImport,
  type CategoryOption,
  type Import,
  type ImportGroup,
  type ImportPreview,
} from '../api/imports';
import {
  canJoinAbove,
  columnTitle,
  emptyEdits,
  fixColumn,
  groupIssues,
  initialMapping,
  issueRows,
  joinAbove,
  mappingColumns,
  mappingProblem,
  setFix,
  split,
  takeImportText,
  toggleSkip,
  toRequest,
  type Edits,
} from '../model/import';
import { issueMessage } from '../model/messages';

type Step = 'source' | 'columns' | 'check';

const dateFmt = new Intl.DateTimeFormat('id-ID', { weekday: 'short', day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' });
const shortFmt = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' });
const fmtDay = (d: string) => dateFmt.format(new Date(`${d}T00:00:00Z`));
const fmtShort = (iso: string) => shortFmt.format(new Date(iso));
const todayIn = (timeZone: string) =>
  new Intl.DateTimeFormat('en-CA', { timeZone, year: 'numeric', month: '2-digit', day: '2-digit' }).format(new Date());
const qtyText = (q: string) => q.replace('.', ',');

/**
 * S-19 Impor (UX spec MVP 2 §3.3, US-032..US-034): 1 Sumber (file or paste, default
 * date), 2 Kolom (mapping), 3 Periksa (groups, issues, totals, duplicate warning,
 * fix/skip/join/split, "Simpan semua"). The server builds every preview; nothing is
 * recorded before "Simpan semua".
 */
export function ImportPage({ householdId, timeZone }: { householdId: string; timeZone: string }) {
  const t = useTranslations('capture.import');
  const router = useRouter();
  const today = todayIn(timeZone);
  const [step, setStep] = useState<Step>('source');
  const [file, setFile] = useState<File | null>(null);
  const [text, setText] = useState('');
  const [defaultDate, setDefaultDate] = useState(today);
  const [error, setError] = useState<string | null>(null);
  const [im, setIm] = useState<Import | null>(null);
  const [sheet, setSheet] = useState(0);
  const [mapping, setMapping] = useState<string[]>([]);
  const [edits, setEdits] = useState<Edits>(emptyEdits);
  const [preview, setPreview] = useState<ImportPreview | null>(null);
  const key = useRef<string | null>(null);

  const start = useStartImport(householdId);
  const sheetOf = useImportSheet(householdId);
  const previewOf = usePreviewImport(householdId);
  const confirm = useConfirmImport(householdId);
  const categories = useImportCategories(householdId);

  useEffect(() => {
    const handed = takeImportText(); // S-06 hands over a WhatsApp export (BR-030 rule 3)
    if (handed) setText(handed); // eslint-disable-line react-hooks/set-state-in-effect -- one-time hand-over from S-06
  }, []);

  const whatsapp = im?.kind === 'whatsapp';
  const message = (err: unknown) => {
    if (err instanceof ApiError) {
      if (err.status === 404) return t('errors.expired');
      const code = err.fields?.[0]?.code ?? err.code;
      if (t.has(`errors.${code}`)) return t(`errors.${code}`);
    }
    return t('errors.unknown');
  };

  const runPreview = (next: Edits, target: Import = im as Import, map: string[] = mapping, s: number = sheet) => {
    setError(null);
    previewOf.mutate(
      { id: target.id, body: toRequest({ sheet: s, mapping: target.kind === 'whatsapp' ? null : map, defaultDate }, next) },
      {
        onSuccess: (p) => {
          setEdits(next);
          setPreview(p);
          setStep('check');
          key.current = null; // a new preview is a new confirmation attempt
        },
        onError: (err) => {
          setError(message(err));
          if (err instanceof ApiError && err.status === 404) setStep('source');
        },
      },
    );
  };

  const next = () => {
    setError(null);
    if (!file && !text.trim()) return setError(t('source.empty'));
    start.mutate(file ? { file } : { text }, {
      onSuccess: (created) => {
        setIm(created);
        setSheet(created.sheet);
        const map = initialMapping(created.columns);
        setMapping(map);
        setEdits(emptyEdits);
        if (created.kind === 'whatsapp') runPreview(emptyEdits, created, map, created.sheet);
        else setStep('columns');
      },
      onError: (err) => setError(message(err)),
    });
  };

  const pickSheet = (s: number) => {
    if (!im) return;
    setError(null);
    sheetOf.mutate({ id: im.id, sheet: s }, {
      onSuccess: (v) => {
        setIm(v);
        setSheet(v.sheet);
        setMapping(initialMapping(v.columns));
      },
      onError: (err) => setError(message(err)),
    });
  };

  const save = () => {
    if (!im) return;
    key.current ??= crypto.randomUUID();
    setError(null);
    confirm.mutate(
      { id: im.id, key: key.current, body: toRequest({ sheet, mapping: whatsapp ? null : mapping, defaultDate }, edits) },
      {
        onSuccess: (r) => {
          const q = new URLSearchParams({ imported: String(r.transaction_count), from: r.date_from, to: r.date_to });
          router.push(`/h/${householdId}/transactions?${q.toString()}`);
        },
        onError: (err) => setError(message(err)),
      },
    );
  };

  const steps: [Step, string][] = [['source', t('steps.source')], ['columns', t('steps.columns')], ['check', t('steps.check')]];
  const at = steps.findIndex(([s]) => s === step);

  return (
    <>
      <div className="grid gap-1">
        <h1 className="text-title text-text">{t('title')}</h1>
        <p className="text-body-sm text-text-muted">{t('lead')}</p>
      </div>
      <ol aria-label={t('steps.label')} className="flex flex-wrap gap-x-4 gap-y-2 text-body-sm">
        {steps.map(([s, label], i) => (
          <li key={s} aria-current={i === at ? 'step' : undefined}
            className={cn('flex items-center gap-2', i === at ? 'font-semibold text-text' : 'text-text-muted')}>
            <span className={cn('inline-flex size-6 items-center justify-center rounded-full text-caption',
              i < at ? 'bg-primary text-on-primary' : i === at ? 'border-2 border-primary text-primary-text' : 'border border-border-strong')}>
              {i < at ? <Icon name="check" size="sm" /> : i + 1}
            </span>
            {label}
          </li>
        ))}
      </ol>

      {step === 'source' ? (
        <section className="grid gap-4 rounded-md border border-border bg-surface p-4 shadow-1">
          <Field id="im-file" label={t('source.file')} help={file ? t('source.chosen', { name: file.name }) : t('source.fileHelp')}>
            {(aria) => (
              <Input {...aria} type="file" accept=".csv,.xlsx,text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
                onChange={(e) => setFile(e.target.files?.[0] ?? null)} className="py-2" />
            )}
          </Field>
          <div className="grid gap-1.5">
            <label htmlFor="im-text" className="text-label text-text">{t('source.paste')}</label>
            <textarea id="im-text" rows={6} value={text} onChange={(e) => setText(e.target.value)} placeholder={t('source.pastePlaceholder')}
              className="min-h-36 w-full rounded-[var(--lb-control-radius)] border-[length:var(--lb-control-border-width)] border-[var(--lb-control-border-color)] bg-[var(--lb-control-bg)] px-[var(--lb-control-padding-x)] py-2 font-mono text-body-sm text-text focus:border-[var(--lb-control-border-color-focus)] focus:outline-none" />
          </div>
          <Field id="im-date" label={t('source.defaultDate')}>
            {(aria) => <Input {...aria} type="date" max={today} value={defaultDate} onChange={(e) => setDefaultDate(e.target.value)} />}
          </Field>
          {error ? <Notice tone="danger">{error}</Notice> : null}
          <div className="flex justify-end border-t border-border pt-3">
            <Button type="button" onClick={next} disabled={start.isPending || previewOf.isPending}>
              {start.isPending || previewOf.isPending ? t('source.reading') : t('source.next')}
            </Button>
          </div>
        </section>
      ) : null}

      {step === 'columns' && im ? (
        <ColumnsStep im={im} sheet={sheet} mapping={mapping} busy={previewOf.isPending || sheetOf.isPending} error={error}
          onSheet={pickSheet} onMapping={setMapping} onBack={() => { setError(null); setStep('source'); }}
          onCheck={() => runPreview(emptyEdits)} />
      ) : null}

      {step === 'check' && im && preview ? (
        <CheckStep preview={preview} whatsapp={whatsapp} mapping={whatsapp ? null : mapping} edits={edits}
          categories={categories.data ?? []} busy={previewOf.isPending} saving={confirm.isPending} error={error}
          onEdit={(e) => runPreview(e)} onSave={save}
          onBack={() => { setError(null); setStep(whatsapp ? 'source' : 'columns'); }} />
      ) : null}
    </>
  );
}

function ColumnsStep({ im, sheet, mapping, busy, error, onSheet, onMapping, onBack, onCheck }: {
  im: Import; sheet: number; mapping: string[]; busy: boolean; error: string | null;
  onSheet: (s: number) => void; onMapping: (m: string[]) => void; onBack: () => void; onCheck: () => void;
}) {
  const t = useTranslations('capture.import.columns');
  const tc = useTranslations('capture.columns');
  const problem = mappingProblem(mapping);
  const [tried, setTried] = useState(false);
  const options = mappingColumns.map((c) => ({ value: c, label: tc(c) }));
  return (
    <section className="grid gap-4 rounded-md border border-border bg-surface p-4 shadow-1">
      {im.sheets.length > 1 ? (
        <Field id="im-sheet" label={t('sheet')}>
          {(aria) => <Select {...aria} value={String(sheet)} onValueChange={(v) => onSheet(Number(v))} options={im.sheets.map((s, i) => ({ value: String(i), label: s }))} disabled={busy} />}
        </Field>
      ) : null}
      <p className="text-body-sm text-text">{t('lead')}</p>
      {im.mapping_guessed ? <Notice tone="warning">{t('guessed')}</Notice> : null}
      <div className="overflow-x-auto">
        <table className="w-full text-left text-body-sm">
          <thead>
            <tr className="border-b border-border text-caption text-text-muted">
              <th scope="col" className="py-2 pr-3 font-semibold">{t('fileColumn')}</th>
              <th scope="col" className="py-2 font-semibold">{t('contents')}</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border">
            {im.columns.map((c, i) => {
              const title = columnTitle(c, (letter) => t('untitled', { letter }));
              return (
                <tr key={c.index}>
                  <td className="py-2 pr-3 align-top">
                    <strong className="block text-text">{title}</strong>
                    <span className="block text-caption text-text-muted">{c.samples.length ? c.samples.join(' · ') : t('noSamples')}</span>
                  </td>
                  <td className="w-48 py-2 align-top sm:w-56">
                    <Select aria-label={t('selectLabel', { column: title })} value={mapping[i] ?? 'skip'} options={options}
                      onValueChange={(v) => onMapping(mapping.map((m, j) => (j === i ? v : m)))} />
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
      {tried && problem ? <Notice tone="danger">{t(problem)}</Notice> : null}
      {error ? <Notice tone="danger">{error}</Notice> : null}
      <div className="flex justify-between gap-3 border-t border-border pt-3">
        <Button type="button" variant="ghost" onClick={onBack}>{t('back')}</Button>
        <Button type="button" disabled={busy} onClick={() => { setTried(true); if (!problem) onCheck(); }}>{t('check')}</Button>
      </div>
    </section>
  );
}

function CheckStep({ preview, whatsapp, mapping, edits, categories, busy, saving, error, onEdit, onSave, onBack }: {
  preview: ImportPreview; whatsapp: boolean; mapping: string[] | null; edits: Edits; categories: CategoryOption[];
  busy: boolean; saving: boolean; error: string | null;
  onEdit: (e: Edits) => void; onSave: () => void; onBack: () => void;
}) {
  const t = useTranslations('capture.import.check');
  const dup = preview.import.duplicate;
  const rows = preview.row_count - preview.skipped_row_count;
  const blocked = preview.issue_row_count > 0;
  const skippedRows = useMemo(() => new Set(edits.skip), [edits.skip]);
  return (
    <div className="grid gap-3 pb-28 max-lg:pb-48" aria-busy={busy}>
      {dup ? <Notice tone="warning">{t('duplicate', { date: fmtShort(dup.confirmed_at), rows: dup.row_count })}</Notice> : null}
      <p className="flex flex-wrap justify-between gap-2 rounded-sm bg-surface-muted px-3 py-2 text-body-sm" aria-live="polite">
        <span>
          {t('summary', { rows, count: preview.transaction_count })}
          {preview.skipped_row_count ? ` · ${t('skipped', { count: preview.skipped_row_count })}` : ''}
          {blocked ? <> · <strong>{t("issues", { count: preview.issue_row_count })}</strong></> : null}
        </span>
        <strong>{formatIDR(preview.total_amount)}</strong>
      </p>
      {error ? <Notice tone="danger">{error}</Notice> : null}
      {preview.groups.map((g, i) => (
        <GroupCard key={g.rows.join('-')} group={g} canJoin={!whatsapp && canJoinAbove(preview.groups, i)} canSplit={!whatsapp && g.rows.length > 1}
          whatsapp={whatsapp} mapping={mapping} categories={categories} busy={busy}
          onSkip={(row) => onEdit(toggleSkip(edits, row))}
          onFix={(rows, column, value) => onEdit(setFix(edits, rows, column, value))}
          onJoin={() => { const above = preview.groups[i - 1]; if (above) onEdit(joinAbove(edits, above, g)); }}
          onSplit={() => onEdit(split(edits, g))} />
      ))}
      {edits.skip.length ? (
        <section className="grid gap-2 rounded-md border border-dashed border-border-strong p-3">
          {[...skippedRows].sort((a, b) => a - b).map((r) => (
            <div key={r} className="flex items-center justify-between gap-2 text-body-sm text-text-muted">
              <span>{t('row', { row: r })} · {t('skip')}</span>
              <Button type="button" size="sm" variant="ghost" disabled={busy} onClick={() => onEdit(toggleSkip(edits, r))}>{t('use')}</Button>
            </div>
          ))}
        </section>
      ) : null}
      {/* Sticky footer (UX spec S-19): above the phone navigation, clear of the + Catat button. */}
      <div className="fixed inset-x-0 bottom-0 z-20 border-t border-border bg-surface px-4 py-3 shadow-2 max-lg:bottom-[calc(var(--lb-nav-bottom-height)+env(safe-area-inset-bottom))] max-lg:pr-[calc(var(--lb-nav-fab-size)+2rem)]">
        <div className="mx-auto flex max-w-3xl items-center justify-between gap-3">
          <Button type="button" variant="ghost" onClick={onBack}>{t('back')}</Button>
          <div className="flex items-center gap-3">
            <span className="text-body-sm max-sm:hidden">{t('total')} <strong>{formatIDR(preview.total_amount)}</strong></span>
            <Button type="button" onClick={onSave} disabled={blocked || busy || saving || preview.transaction_count === 0}
              aria-describedby={blocked ? 'im-blocked' : undefined}>
              {saving ? t('saving') : t('save')}
            </Button>
          </div>
        </div>
        {blocked ? <p id="im-blocked" className="mx-auto mt-1 max-w-3xl text-right text-caption text-text-muted">{t('blocked')}</p> : null}
      </div>
    </div>
  );
}

function GroupCard({ group, canJoin, canSplit, whatsapp, mapping, categories, busy, onSkip, onFix, onJoin, onSplit }: {
  group: ImportGroup; canJoin: boolean; canSplit: boolean; whatsapp: boolean; mapping: string[] | null; categories: CategoryOption[]; busy: boolean;
  onSkip: (row: number) => void; onFix: (rows: number[], column: string, value: string) => void; onJoin: () => void; onSplit: () => void;
}) {
  const t = useTranslations('capture.import.check');
  const d = group.draft;
  const issues = groupIssues(group);
  const category = categories.find((c) => c.id === d.category_id)?.name ?? t('noCategory');
  const title = `${fmtDay(d.transaction_date)}${d.description ? ` · ${d.description}` : ''}`;
  return (
    <section aria-label={t('groupLabel', { date: title })} className="rounded-md border border-border bg-surface shadow-1">
      <header className="flex items-start justify-between gap-3 border-b border-border px-4 py-3">
        <div>
          <h2 className="text-heading text-text">{title}</h2>
          <span className="text-caption text-text-muted">{category} · {t('items', { count: d.items.length })}</span>
        </div>
        <strong className="text-body">{formatIDR(d.total_amount)}</strong>
      </header>
      {issues.group.length ? (
        <div className="grid gap-2 px-4 pt-3">
          {issues.group.map((x, k) => (
            <FixNote key={`${x.code}-${k}`} issue={x} column={fixColumn(x, mapping, whatsapp)} rows={issueRows(x, group)} categories={categories} busy={busy} onFix={onFix} />
          ))}
        </div>
      ) : null}
      <ul className="divide-y divide-border">
        {d.items.map((it, k) => {
          const row = group.item_rows[k] ?? 0;
          return (
            <li key={`${row}-${k}`} className="grid gap-2 px-4 py-3">
              <div className="flex items-start justify-between gap-3">
                <div className="min-w-0">
                  <span className="block truncate text-body text-text">{it.name || t('noName')}</span>
                  <span className="block text-caption text-text-muted">
                    {whatsapp ? '' : `${t('row', { row })} · `}{qtyText(it.quantity)} {it.unit}{it.price_basis === 'unit' && it.price !== null ? ` × ${formatIDR(it.price)}` : ''}
                  </span>
                </div>
                <div className="flex items-center gap-2">
                  <span className="text-body font-semibold">{it.subtotal !== null ? formatIDR(it.subtotal) : '—'}</span>
                  <Button type="button" size="sm" variant="ghost" disabled={busy} onClick={() => onSkip(row)}>{t('skip')}</Button>
                </div>
              </div>
              {(issues.byItem.get(k) ?? []).map((x, j) => (
                <FixNote key={`${x.code}-${j}`} issue={x} column={fixColumn(x, mapping, whatsapp)} rows={[row]} categories={categories} busy={busy} onFix={onFix} />
              ))}
            </li>
          );
        })}
      </ul>
      {canJoin || canSplit ? (
        <div className="flex gap-2 border-t border-border px-4 py-2">
          {canJoin ? <Button type="button" size="sm" variant="secondary" disabled={busy} onClick={onJoin}>{t('join')}</Button> : null}
          {canSplit ? <Button type="button" size="sm" variant="secondary" disabled={busy} onClick={onSplit}>{t('split')}</Button> : null}
        </div>
      ) : null}
    </section>
  );
}

/** An issue with its fix (UX spec MVP 2 §3.3: issues shown like S-06, fixed in place). */
function FixNote({ issue, column, rows, categories, busy, onFix }: {
  issue: DraftIssue; column: string | null; rows: number[]; categories: CategoryOption[]; busy: boolean;
  onFix: (rows: number[], column: string, value: string) => void;
}) {
  const t = useTranslations('capture');
  const tt = useTranslations('capture.import.check');
  const m = issueMessage(issue, (c) => (t.has(`columns.${c}`) ? t(`columns.${c}`) : c));
  const [value, setValue] = useState('');
  const id = `fix-${issue.code}-${rows.join('-')}`;
  return (
    <div role="status" className="flex items-start gap-2 rounded-sm bg-warning-soft px-3 py-2 text-body-sm text-warning-text">
      <Icon name="alert" className="mt-0.5 shrink-0" />
      <div className="grid w-full gap-2">
        <span>{t(m.key, m.values)}</span>
        {column === 'category' ? (
          <Select aria-label={tt('category')} value="" placeholder={tt('pickCategory')} disabled={busy}
            options={categories.map((c) => ({ value: c.name, label: c.name }))} onValueChange={(v) => onFix(rows, 'category', v)} />
        ) : column ? (
          <form className="flex gap-2" onSubmit={(e) => { e.preventDefault(); if (value.trim()) onFix(rows, column, value.trim()); }}>
            <label htmlFor={id} className="sr-only">{tt('fixLabel', { column: t(`columns.${column}`) })}</label>
            <Input id={id} type={column === 'date' ? 'date' : 'text'} inputMode={column === 'unit_price' || column === 'line_total' ? 'numeric' : undefined}
              value={value} onChange={(e) => setValue(e.target.value)} placeholder={t(`columns.${column}`)} className="bg-surface" />
            <Button type="submit" size="sm" variant="secondary" disabled={busy || !value.trim()}>{tt('apply')}</Button>
          </form>
        ) : (
          <span className="text-caption">{tt('onlySkip')}</span>
        )}
      </div>
    </div>
  );
}
