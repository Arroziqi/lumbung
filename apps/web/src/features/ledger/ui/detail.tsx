'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { useState } from 'react';
import { ApiError } from '@/shared/api/problem';
import { formatIDR } from '@/shared/lib/money';
import { Avatar } from '@/shared/ui/avatar';
import { Button } from '@/shared/ui/button';
import { ConfirmDialog } from '@/shared/ui/confirm-dialog';
import { Notice } from '@/shared/ui/notice';
import { PriceChangeBadge, usePriceChangeText } from '@/shared/ui/price-change-badge';
import { Toast } from '@/shared/ui/toast';
import { useCategories } from '../api/categories';
import { useDeleteTransaction, useTransaction, useUpdateTransaction } from '../api/transactions';
import { toRequest, type EntryForm } from '../model/entry';
import { formatDay, formatQuantity, formFromTransaction, transactionTitle } from '../model/history';
import { CategoryIcon } from './category-icon';
import { EntrySheet } from './record-expense';
import { IncomeForm, type IncomeBody } from './record-income';

/**
 * S-09 Detail transaksi (US-011, US-012): items, total, author (income: the amount, MVP 3); the creator or an owner
 * edits (S-06 prefilled) or deletes. A stale edit shows "Data sudah diubah…" (AC-011-2).
 */
export function TransactionDetail({ householdId, timeZone, transactionId }: { householdId: string; timeZone: string; transactionId: string }) {
  const t = useTranslations('ledger.detail');
  const changeText = usePriceChangeText();
  const te = useTranslations('errors');
  const router = useRouter();
  const tx = useTransaction(householdId, transactionId);
  const categories = useCategories(householdId);
  const update = useUpdateTransaction(householdId);
  const remove = useDeleteTransaction(householdId);
  const [editing, setEditing] = useState<EntryForm | null>(null);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [notice, setNotice] = useState<string | null>(null);
  const [toast, setToast] = useState<string | null>(null);
  const back = `/h/${householdId}/transactions`;

  if (tx.isPending) return <div className="h-48 animate-pulse rounded-md bg-surface-muted" aria-busy="true" aria-label={t('loading')} />;
  if (tx.isError || !tx.data) {
    const notFound = tx.error instanceof ApiError && tx.error.code === 'not_found';
    return (
      <section className="grid justify-items-center gap-3 rounded-md border border-border bg-surface p-8 text-center shadow-1">
        <h1 className="text-heading text-text">{notFound ? t('notFoundTitle') : te('internal_error')}</h1>
        {notFound ? <p className="text-body text-text-muted">{t('notFoundLead')}</p> : null}
        <Link className="font-semibold text-primary-text hover:underline" href={back}>{t('back')}</Link>
      </section>
    );
  }
  const d = tx.data;
  const options = [...(categories.data ?? [])];
  if (d.category.archived) options.push({ ...d.category, name: t('archivedOption', { name: d.category.name }) } as never);

  const income = d.type === 'income';
  const save = async (body: ReturnType<typeof toRequest> | IncomeBody) => {
    try {
      await update.mutateAsync({ id: d.id, body: { ...body, version: d.version } });
    } catch (err) {
      if (err instanceof ApiError && err.code === 'version_conflict') {
        setEditing(null);
        setNotice(te('version_conflict'));
        void tx.refetch();
        return;
      }
      throw err;
    }
    setEditing(null);
    setToast(t('saved'));
  };

  const doDelete = async () => {
    try {
      await remove.mutateAsync(d.id);
      router.replace(`${back}?deleted=1`);
    } catch (err) {
      setConfirmDelete(false);
      const code = err instanceof ApiError ? err.code : 'unknown';
      setNotice(te.has(code) ? te(code) : te('unknown'));
    }
  };

  return (
    <>
      <div className="grid gap-1">
        <h1 className="text-title text-text">{t('title')}</h1>
      </div>
      {notice ? <Notice tone="danger">{notice}</Notice> : null}
      <section className="grid gap-4 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6">
        <div className="flex items-center gap-3">
          <CategoryIcon icon={d.category.icon} color={d.category.color} className="size-11" />
          <div className="grid min-w-0">
            <span className="text-lead font-semibold text-text">{transactionTitle(d) || d.category.name}</span>
            <span className="text-body-sm text-text-muted">
              {d.category.archived ? t('archivedOption', { name: d.category.name }) : d.category.name} · {formatDay(d.transaction_date)}
            </span>
          </div>
        </div>
        {income ? (
          <p className="flex items-baseline justify-between gap-2 border-y border-border py-3">
            <span className="text-body-sm font-semibold text-text">{t('incomeAmount')}</span>
            <span className="text-title text-income-text" aria-label={t('incomeAmount')}>+{formatIDR(d.total_amount)}</span>
          </p>
        ) : (
        <table className="w-full text-body-sm">
          <thead>
            <tr className="border-b border-border text-left text-caption text-text-muted">
              <th className="py-2 font-semibold">{t('item')}</th>
              <th className="py-2 text-right font-semibold">{t('subtotal')}</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border">
            {d.items.map((it) => (
              <tr key={it.id}>
                <td className="py-2">
                  <span className="inline-flex flex-wrap items-center gap-2">
                    <span className="text-text">{it.name}</span>
                    {it.price_change ? <PriceChangeBadge change={it.price_change.change} detail={changeText(it.price_change)} align="start" /> : null}
                  </span>
                  <span className="block text-caption text-text-muted">
                    {t('itemMeta', { qty: formatQuantity(it.quantity), unit: it.unit, price: formatIDR(it.unit_price) })}
                    {it.price_basis === 'total' ? ` ${t('fromTotal')}` : ''}
                  </span>
                </td>
                <td className="py-2 text-right text-text">{formatIDR(it.subtotal)}</td>
              </tr>
            ))}
          </tbody>
          <tfoot>
            <tr className="border-t border-border">
              <td className="py-2 font-semibold text-text">{t('total')}</td>
              <td className="py-2 text-right font-semibold text-text" aria-label={t('total')}>{formatIDR(d.total_amount)}</td>
            </tr>
          </tfoot>
        </table>
        )}
        {d.notes ? <p className="whitespace-pre-line rounded-sm bg-surface-muted px-3 py-2 text-body-sm text-text">{d.notes}</p> : null}
        <dl className="grid gap-1 text-body-sm">
          <div className="flex justify-between gap-2"><dt className="text-text-muted">{t('createdBy')}</dt><dd className="flex items-center gap-2 text-text"><Avatar name={d.created_by.full_name} src={d.created_by.avatar_url} size="sm" />{d.created_by.full_name}</dd></div>
          <div className="flex justify-between gap-2"><dt className="text-text-muted">{t('source')}</dt><dd className="text-text">{t('web')}</dd></div>
          {income
            ? <div className="flex justify-between gap-2"><dt className="text-text-muted">{t('type')}</dt><dd className="text-text">{t('typeIncome')}</dd></div>
            : <div className="flex justify-between gap-2"><dt className="text-text-muted">{t('itemCount')}</dt><dd className="text-text">{d.items.length}</dd></div>}
        </dl>
        {d.can_modify ? (
          <div className="flex flex-wrap gap-2">
            <Button variant="secondary" onClick={() => { setNotice(null); setEditing(formFromTransaction(d)); }}>{t('edit')}</Button>
            <Button variant="danger" onClick={() => setConfirmDelete(true)}>{t('delete')}</Button>
          </div>
        ) : (
          <Notice tone="info">{t('onlyAuthor', { name: d.created_by.full_name.split(' ')[0] ?? '' })}</Notice>
        )}
      </section>
      <EntrySheet
        householdId={householdId}
        initial={editing}
        title={t('editTitle')}
        submitLabel={t('saveChanges')}
        timeZone={timeZone}
        categories={options}
        busy={update.isPending}
        onSubmit={(form) => save(toRequest(form))}
        onClose={() => setEditing(null)}
        income={income && editing ? (
          <IncomeForm householdId={householdId} timeZone={timeZone} busy={update.isPending} submitLabel={t('saveChanges')}
            initial={{ amount: d.total_amount, categoryId: d.category.id, date: d.transaction_date, note: d.description ?? '' }}
            onSubmit={save} />
        ) : undefined}
      />
      <ConfirmDialog
        open={confirmDelete}
        title={t('confirmTitle')}
        confirmLabel={t('delete')}
        cancelLabel={t('cancel')}
        danger
        busy={remove.isPending}
        onConfirm={() => void doDelete()}
        onCancel={() => setConfirmDelete(false)}
      >
        {t('confirmText')}
      </ConfirmDialog>
      <Toast message={toast} onClose={() => setToast(null)} />
    </>
  );
}
