'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { useState } from 'react';
import { useForm, type Path } from 'react-hook-form';
import type { User } from '@/features/identity';
import { ApiError } from '@/shared/api/problem';
import { Button } from '@/shared/ui/button';
import { ConfirmDialog } from '@/shared/ui/confirm-dialog';
import { Field, Input, Select } from '@/shared/ui/field';
import { Notice } from '@/shared/ui/notice';
import { useMembers, useRemoveMember, useUpdateHousehold, type Household } from '../api/households';
import { timezoneOptions, updateHouseholdSchema, type UpdateHouseholdInput } from '../model/schemas';

/** Pengaturan: links to the settings screens built so far. */
export function SettingsIndex({ household }: { household: Household }) {
  const t = useTranslations('household.settings');
  const base = `/h/${household.id}/settings`;
  return (
    <>
      <h1 className="text-title text-text">{t('title')}</h1>
      <nav aria-label={t('title')} className="grid divide-y divide-border rounded-md border border-border bg-surface shadow-1">
        <Link className="px-4 py-4 text-label text-text hover:bg-surface-muted" href={`${base}/members`}>{t('members')}</Link>
        <Link className="px-4 py-4 text-label text-text hover:bg-surface-muted" href={`${base}/categories`}>{t('categories')}</Link>
        <Link className="px-4 py-4 text-label text-text hover:bg-surface-muted" href={`${base}/household`}>{t('household')}</Link>
        <Link className="px-4 py-4 text-label text-text hover:bg-surface-muted" href={`${base}/profile`}>{t('profile')}</Link>
      </nav>
    </>
  );
}

/**
 * S-15 Rumah tangga (US-008): owners edit name and timezone (AC-008-1); members see them
 * read-only (AC-008-3). Everyone may leave (AC-008-2), except the only owner (BR-013).
 */
export function HouseholdSettings({ household, me }: { household: Household; me: User }) {
  const t = useTranslations('household');
  const te = useTranslations('errors');
  const router = useRouter();
  const update = useUpdateHousehold(household.id);
  const members = useMembers(household.id);
  const leave = useRemoveMember(household.id);
  const [notice, setNotice] = useState<{ tone: 'success' | 'danger'; text: string } | null>(null);
  const [confirmLeave, setConfirmLeave] = useState(false);
  const isOwner = household.my_role === 'owner';
  const { register, handleSubmit, setError, formState } = useForm<UpdateHouseholdInput>({
    values: { name: household.name, timezone: household.timezone },
  });

  const fieldMessage = (field: string, code?: string) => {
    if (!code) return undefined;
    const specific = `fieldErrors.${field}.${code}`;
    return t.has(specific) ? t(specific) : t.has(`fieldErrors.${code}`) ? t(`fieldErrors.${code}`) : t('fieldErrors.invalid');
  };

  const onSubmit = handleSubmit(async (values) => {
    setNotice(null);
    const parsed = updateHouseholdSchema.safeParse(values);
    if (!parsed.success) {
      for (const i of parsed.error.issues) setError(i.path[0] as Path<UpdateHouseholdInput>, { message: i.message });
      return;
    }
    try {
      await update.mutateAsync(parsed.data);
      setNotice({ tone: 'success', text: t('settings.saved') });
    } catch (e) {
      const err = e instanceof ApiError ? e : new ApiError(undefined, 0);
      const fields = err.fields ?? [];
      for (const f of fields) setError(f.field as Path<UpdateHouseholdInput>, { message: f.code });
      if (!fields.length) setNotice({ tone: 'danger', text: te.has(err.code) ? te(err.code) : te('unknown') });
    }
  });

  const mine = members.data?.find((m) => m.user_id === me.id);
  const onlyOwner = isOwner && (members.data?.filter((m) => m.role === 'owner').length ?? 0) <= 1;
  const doLeave = async () => {
    if (!mine) return;
    try {
      await leave.mutateAsync(mine.id);
      router.replace('/');
    } catch (e) {
      setConfirmLeave(false);
      const code = e instanceof ApiError ? e.code : 'unknown';
      setNotice({ tone: 'danger', text: te.has(code) ? te(code) : te('unknown') });
    }
  };

  const { errors } = formState;
  return (
    <>
      <h1 className="text-title text-text">{t('settings.household')}</h1>
      {notice ? <Notice tone={notice.tone}>{notice.text}</Notice> : null}
      <section className="grid gap-4 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6">
        {isOwner ? null : <Notice tone="info">{t('settings.ownerOnly')}</Notice>}
        <form className="grid gap-4" onSubmit={onSubmit} noValidate>
          <Field id="name" label={t('fields.name')} error={fieldMessage('name', errors.name?.message)}>
            {(aria) => <Input {...aria} disabled={!isOwner} {...register('name')} />}
          </Field>
          <Field id="timezone" label={t('fields.timezone')} help={t('settings.timezoneHelp')} error={fieldMessage('timezone', errors.timezone?.message)}>
            {(aria) => (
              <Select {...aria} disabled={!isOwner} {...register('timezone')}>
                {timezoneOptions(household.timezone).map((tz) => (
                  <option key={tz} value={tz}>{t.has(`timezones.${tz.replace('/', '_')}`) ? t(`timezones.${tz.replace('/', '_')}`) : tz}</option>
                ))}
              </Select>
            )}
          </Field>
          {isOwner ? (
            <Button type="submit" className="w-fit" disabled={formState.isSubmitting}>{formState.isSubmitting ? t('settings.saving') : t('settings.save')}</Button>
          ) : null}
        </form>
      </section>
      <section className="grid gap-3 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6" aria-labelledby="leave-title">
        <h2 id="leave-title" className="text-heading text-text">{t('leave.title')}</h2>
        <p className="text-body-sm text-text-muted">{t('leave.lead')}</p>
        {onlyOwner ? <Notice tone="info">{te('last_owner')}</Notice> : null}
        <Button variant="danger" className="w-fit" disabled={!mine || onlyOwner} onClick={() => setConfirmLeave(true)}>
          {t('leave.action', { name: household.name })}
        </Button>
      </section>
      <ConfirmDialog
        open={confirmLeave}
        title={t('leave.confirmTitle')}
        confirmLabel={t('leave.confirm')}
        cancelLabel={t('members.cancel')}
        danger
        busy={leave.isPending}
        onConfirm={() => void doLeave()}
        onCancel={() => setConfirmLeave(false)}
      >
        {t('leave.confirmText')}
      </ConfirmDialog>
    </>
  );
}
