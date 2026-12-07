'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { useState, type ReactNode } from 'react';
import { Controller, useForm, type Path } from 'react-hook-form';
import { useLogout, type User } from '@/features/identity';
import { ApiError } from '@/shared/api/problem';
import { Button } from '@/shared/ui/button';
import { ConfirmDialog } from '@/shared/ui/confirm-dialog';
import { Field, Input } from '@/shared/ui/field';
import { Icon, type IconName } from '@/shared/ui/icon';
import { Select } from '@/shared/ui/select';
import { Notice } from '@/shared/ui/notice';
import { useMembers, useRemoveMember, useUpdateHousehold, type Household } from '../api/households';
import { timezoneOptions, updateHouseholdSchema, type UpdateHouseholdInput } from '../model/schemas';

/**
 * Pengaturan: the settings screens, then "Keluar" on its own at the bottom (M6: the only
 * place to log out; danger styling so it is not mistaken for a settings entry).
 */
export function SettingsIndex({ household }: { household: Household }) {
  const t = useTranslations('household');
  const logout = useLogout();
  const base = `/h/${household.id}/settings`;
  const entries: { href: string; label: string; icon: IconName }[] = [
    { href: `${base}/profile`, label: t('settings.profile'), icon: 'user' },
    { href: `${base}/members`, label: t('settings.members'), icon: 'users' },
    { href: `${base}/categories`, label: t('settings.categories'), icon: 'tag' },
    { href: `${base}/household`, label: t('settings.household'), icon: 'home' },
  ];
  return (
    <>
      <h1 className="text-title text-text">{t('settings.title')}</h1>
      <nav aria-label={t('settings.title')} className="grid divide-y divide-border overflow-hidden rounded-md border border-border bg-surface shadow-1">
        {entries.map((e) => (
          <Link key={e.href} className="flex min-h-14 items-center gap-3 px-4 text-label text-text hover:bg-surface-muted focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-focus-ring" href={e.href}>
            <Icon name={e.icon} className="text-text-muted" />
            <span className="grow">{e.label}</span>
            <Icon name="next" size="sm" className="text-text-muted" />
          </Link>
        ))}
      </nav>
      <Button variant="danger" className="mt-4 w-full" onClick={() => logout.mutate()} disabled={logout.isPending}>
        <Icon name="logout" />
        {t('logout')}
      </Button>
    </>
  );
}

/**
 * S-15 Rumah tangga (US-008): owners edit name and timezone (AC-008-1); members see them
 * read-only (AC-008-3). Everyone may leave (AC-008-2), except the only owner (BR-013).
 * children (S-22 Periode anggaran, from budgeting) come before "Keluar dari rumah tangga".
 */
export function HouseholdSettings({ household, me, children }: { household: Household; me: User; children?: ReactNode }) {
  const t = useTranslations('household');
  const te = useTranslations('errors');
  const router = useRouter();
  const update = useUpdateHousehold(household.id);
  const members = useMembers(household.id);
  const leave = useRemoveMember(household.id);
  const [notice, setNotice] = useState<{ tone: 'success' | 'danger'; text: string } | null>(null);
  const [confirmLeave, setConfirmLeave] = useState(false);
  const isOwner = household.my_role === 'owner';
  const { register, control, handleSubmit, setError, formState } = useForm<UpdateHouseholdInput>({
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
              <Controller
                control={control}
                name="timezone"
                render={({ field }) => (
                  <Select
                    {...aria}
                    disabled={!isOwner}
                    value={field.value}
                    onValueChange={field.onChange}
                    options={timezoneOptions(household.timezone).map((tz) => ({
                      value: tz,
                      label: t.has(`timezones.${tz.replace('/', '_')}`) ? t(`timezones.${tz.replace('/', '_')}`) : tz,
                    }))}
                  />
                )}
              />
            )}
          </Field>
          {isOwner ? (
            <Button type="submit" className="w-fit" disabled={formState.isSubmitting}>{formState.isSubmitting ? t('settings.saving') : t('settings.save')}</Button>
          ) : null}
        </form>
      </section>
      {children}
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
