'use client';

import { useTranslations } from 'next-intl';
import { useState, type FormEvent } from 'react';
import { ApiError } from '@/shared/api/problem';
import { Button } from '@/shared/ui/button';
import { ConfirmDialog } from '@/shared/ui/confirm-dialog';
import { Field, Input } from '@/shared/ui/field';
import { Notice } from '@/shared/ui/notice';
import { useArchiveCategory, useCategories, useCreateCategory, useRenameCategory, type Category, type CategoryKind } from '../api/categories';
import { categoryNameSchema } from '../model/schemas';
import { CategoryIcon } from './category-icon';

/**
 * S-14 Kategori (US-014). Everyone sees active and archived categories; owners add,
 * rename and archive (OQ-06, AC-014-1..4). Archived ones stay on old transactions.
 * MVP 3: tabs Pengeluaran · Pemasukan (SRS-INC-002, UX spec MVP 3 §2).
 */
export function CategoriesPage({ householdId, isOwner }: { householdId: string; isOwner: boolean }) {
  const t = useTranslations('ledger.categories');
  const te = useTranslations('errors');
  const [kind, setKind] = useState<CategoryKind>('expense');
  const list = useCategories(householdId, true, kind);
  const create = useCreateCategory(householdId);
  const rename = useRenameCategory(householdId);
  const archive = useArchiveCategory(householdId);
  const [name, setName] = useState('');
  const [nameError, setNameError] = useState<string | null>(null);
  const [editing, setEditing] = useState<{ id: string; name: string; error: string | null } | null>(null);
  const [toArchive, setToArchive] = useState<Category | null>(null);
  const [notice, setNotice] = useState<{ tone: 'success' | 'danger'; text: string } | null>(null);

  const fieldMessage = (code?: string) => (code && t.has(`fieldErrors.${code}`) ? t(`fieldErrors.${code}`) : t('fieldErrors.invalid'));
  const errorText = (e: unknown) => {
    const code = e instanceof ApiError ? e.code : 'unknown';
    return te.has(code) ? te(code) : te('unknown');
  };

  const add = async (e: FormEvent) => {
    e.preventDefault();
    setNotice(null);
    const parsed = categoryNameSchema.safeParse(name);
    if (!parsed.success) return setNameError(fieldMessage(parsed.error.issues[0]?.message));
    try {
      const c = await create.mutateAsync({ name: parsed.data, kind });
      setName('');
      setNotice({ tone: 'success', text: t('added', { name: c.name }) });
    } catch (err) {
      const field = err instanceof ApiError ? err.fields?.find((f) => f.field === 'name') : undefined;
      if (field) return setNameError(fieldMessage(field.code));
      if (err instanceof ApiError && err.code === 'category_name_taken') return setNameError(te('category_name_taken'));
      setNotice({ tone: 'danger', text: errorText(err) });
    }
  };

  const saveRename = async (e: FormEvent) => {
    e.preventDefault();
    if (!editing) return;
    const parsed = categoryNameSchema.safeParse(editing.name);
    if (!parsed.success) return setEditing({ ...editing, error: fieldMessage(parsed.error.issues[0]?.message) });
    try {
      await rename.mutateAsync({ id: editing.id, name: parsed.data });
      setEditing(null);
      setNotice({ tone: 'success', text: t('renamed') });
    } catch (err) {
      setEditing({ ...editing, error: err instanceof ApiError && err.code === 'category_name_taken' ? te('category_name_taken') : errorText(err) });
    }
  };

  const doArchive = async () => {
    if (!toArchive) return;
    try {
      await archive.mutateAsync(toArchive.id);
      setNotice({ tone: 'success', text: t('archived', { name: toArchive.name }) });
    } catch (err) {
      setNotice({ tone: 'danger', text: errorText(err) });
    } finally {
      setToArchive(null);
    }
  };

  const row = (c: Category) => {
    const meta = c.archived_at ? t('metaArchived') : c.is_default ? t('metaDefault') : t('metaCustom');
    if (editing?.id === c.id) {
      return (
        <li key={c.id} className="py-3">
          <form className="flex flex-wrap items-start gap-2" onSubmit={saveRename} noValidate>
            <CategoryIcon icon={c.icon} color={c.color} />
            <div className="min-w-0 flex-1 basis-48">
              <Field id={`rename-${c.id}`} label={t('renameLabel', { name: c.name })} error={editing.error ?? undefined}>
                {(aria) => <Input {...aria} autoFocus value={editing.name} onChange={(e) => setEditing({ ...editing, name: e.target.value, error: null })} />}
              </Field>
            </div>
            <div className="flex gap-2 sm:mt-6">
              <Button size="sm" type="submit" disabled={rename.isPending}>{t('save')}</Button>
              <Button size="sm" variant="secondary" type="button" onClick={() => setEditing(null)}>{t('cancel')}</Button>
            </div>
          </form>
        </li>
      );
    }
    return (
      <li key={c.id} className="flex items-center gap-3 py-3">
        <CategoryIcon icon={c.icon} color={c.color} className={c.archived_at ? 'opacity-60' : undefined} />
        <span className="grid min-w-0 flex-1">
          <span className="truncate text-label text-text">{c.name}</span>
          <span className="text-caption text-text-muted">{meta}</span>
        </span>
        {isOwner && !c.archived_at ? (
          <span className="flex shrink-0 gap-1">
            <Button size="sm" variant="ghost" onClick={() => { setNotice(null); setEditing({ id: c.id, name: c.name, error: null }); }} aria-label={t('renameFor', { name: c.name })}>
              {t('rename')}
            </Button>
            <Button size="sm" variant="danger" onClick={() => setToArchive(c)} aria-label={t('archiveFor', { name: c.name })}>
              {t('archive')}
            </Button>
          </span>
        ) : null}
      </li>
    );
  };

  let body;
  if (list.isPending) {
    body = <div className="h-40 animate-pulse rounded-md bg-surface-muted" aria-busy="true" aria-label={t('loading')} />;
  } else if (list.isError) {
    body = (
      <div className="grid gap-3">
        <Notice tone="danger">{te('internal_error')}</Notice>
        <Button variant="secondary" onClick={() => void list.refetch()}>{t('retry')}</Button>
      </div>
    );
  } else {
    const active = list.data.filter((c) => !c.archived_at);
    const archived = list.data.filter((c) => c.archived_at);
    body = (
      <>
        <section className="grid gap-2 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6" aria-labelledby="active-title">
          <h2 id="active-title" className="text-heading text-text">{t('activeTitle', { count: active.length })}</h2>
          {isOwner ? (
            <form className="grid gap-2 sm:grid-cols-[1fr_auto] sm:items-end" onSubmit={add} noValidate>
              <Field id="new-category" label={t('newLabel')} error={nameError ?? undefined}>
                {(aria) => <Input {...aria} placeholder={t('newPlaceholder')} value={name} onChange={(e) => { setName(e.target.value); setNameError(null); }} />}
              </Field>
              <Button type="submit" disabled={create.isPending} className={nameError ? 'sm:mb-6' : undefined}>{t('add')}</Button>
            </form>
          ) : null}
          <ul className="grid divide-y divide-border">{active.map(row)}</ul>
        </section>
        <section className="grid gap-2 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6" aria-labelledby="archived-title">
          <h2 id="archived-title" className="text-heading text-text">{t('archivedTitle')}</h2>
          {archived.length ? <ul className="grid divide-y divide-border">{archived.map(row)}</ul> : <p className="text-body-sm text-text-muted">{t('noneArchived')}</p>}
        </section>
      </>
    );
  }

  return (
    <>
      <h1 className="text-title text-text">{t('title')}</h1>
      <div role="group" aria-label={t('kindLabel')} className="flex w-fit rounded-sm bg-surface-muted p-1">
        {(['expense', 'income'] as const).map((k) => (
          <button key={k} type="button" aria-pressed={kind === k} onClick={() => { setKind(k); setEditing(null); setNotice(null); }}
            className="min-h-11 rounded-xs px-4 text-body-sm text-text-muted aria-pressed:bg-surface aria-pressed:font-semibold aria-pressed:text-text aria-pressed:shadow-1 focus-visible:outline-2 focus-visible:outline-focus-ring">
            {t(k === 'expense' ? 'kindExpense' : 'kindIncome')}
          </button>
        ))}
      </div>
      {isOwner ? null : <Notice tone="info">{t('ownerOnly')}</Notice>}
      {notice ? <Notice tone={notice.tone}>{notice.text}</Notice> : null}
      {body}
      <ConfirmDialog
        open={toArchive !== null}
        title={toArchive ? t('confirmTitle', { name: toArchive.name }) : ''}
        confirmLabel={t('archive')}
        cancelLabel={t('cancel')}
        busy={archive.isPending}
        onConfirm={() => void doArchive()}
        onCancel={() => setToArchive(null)}
      >
        {t('confirmText')}
      </ConfirmDialog>
    </>
  );
}
