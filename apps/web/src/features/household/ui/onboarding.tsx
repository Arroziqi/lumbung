'use client';

import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { useEffect, useState, type FormEvent } from 'react';
import { Controller, useForm, type Path } from 'react-hook-form';
import { ApiError } from '@/shared/api/problem';
import { AuthCard } from '@/shared/ui/auth-card';
import { Button } from '@/shared/ui/button';
import { Field, Input } from '@/shared/ui/field';
import { Select } from '@/shared/ui/select';
import { Notice } from '@/shared/ui/notice';
import { useCreateHousehold, useMyHouseholds } from '../api/households';
import { savePendingInvite, tokenFromLink } from '../lib/pending-invite';
import { createHouseholdSchema, DEFAULT_TIMEZONE, householdHome, TIMEZONES, type CreateHouseholdInput } from '../model/schemas';

/**
 * S-04 Onboarding (US-003): create a household, or open a pasted invitation link
 * (US-006). Shown only to a user without a household; others go to their first
 * household (OQ-11).
 */
export function Onboarding({ fullName }: { fullName: string }) {
  const t = useTranslations('household');
  const te = useTranslations('errors');
  const router = useRouter();
  const mine = useMyHouseholds();
  const create = useCreateHousehold();
  const [formError, setFormError] = useState<string | null>(null);
  const [inviteLink, setInviteLink] = useState('');
  const [inviteError, setInviteError] = useState<string | null>(null);

  const openInvite = (e: FormEvent) => {
    e.preventDefault();
    const token = tokenFromLink(inviteLink);
    if (!token) return setInviteError(t('onboarding.inviteInvalid'));
    savePendingInvite(token);
    router.push('/invite');
  };
  const { register, control, handleSubmit, setError, formState } = useForm<CreateHouseholdInput>({
    defaultValues: { name: '', timezone: DEFAULT_TIMEZONE },
  });

  const first = mine.data?.[0];
  useEffect(() => {
    if (first) router.replace(householdHome(first.id));
  }, [first, router]);

  const fieldMessage = (field: string, code?: string) => {
    if (!code) return undefined;
    const specific = `fieldErrors.${field}.${code}`;
    return t.has(specific) ? t(specific) : t.has(`fieldErrors.${code}`) ? t(`fieldErrors.${code}`) : t('fieldErrors.invalid');
  };

  const onSubmit = handleSubmit(async (values) => {
    setFormError(null);
    const parsed = createHouseholdSchema.safeParse(values);
    if (!parsed.success) {
      for (const issue of parsed.error.issues) setError(issue.path[0] as Path<CreateHouseholdInput>, { message: issue.message });
      return;
    }
    try {
      const h = await create.mutateAsync(parsed.data);
      router.replace(householdHome(h.id));
    } catch (e) {
      const err = e instanceof ApiError ? e : new ApiError(undefined, 0);
      const fields = err.fields ?? [];
      for (const f of fields) setError(f.field as Path<CreateHouseholdInput>, { message: f.code });
      if (!fields.length) setFormError(te.has(err.code) ? te(err.code) : te('unknown'));
    }
  });

  if (mine.isPending || first) {
    return <main className="grid min-h-dvh place-items-center bg-bg text-body text-text-muted" aria-busy="true">{t('loading')}</main>;
  }

  const { errors } = formState;
  return (
    <AuthCard title={t('onboarding.hello', { name: fullName })} lead={t('onboarding.lead')}>
      {mine.isError ? <Notice tone="danger">{te('internal_error')}</Notice> : null}
      {formError ? <Notice tone="danger">{formError}</Notice> : null}
      <form className="grid gap-4" onSubmit={onSubmit} noValidate aria-labelledby="create-household-title">
        <h2 id="create-household-title" className="text-lead font-semibold text-text">{t('onboarding.createTitle')}</h2>
        <Field id="name" label={t('fields.name')} error={fieldMessage('name', errors.name?.message)}>
          {(aria) => <Input {...aria} autoComplete="off" placeholder={t('fields.namePlaceholder')} {...register('name')} />}
        </Field>
        <Field id="timezone" label={t('fields.timezone')} error={fieldMessage('timezone', errors.timezone?.message)}>
          {(aria) => (
            <Controller
              control={control}
              name="timezone"
              render={({ field }) => (
                <Select
                  {...aria}
                  value={field.value}
                  onValueChange={field.onChange}
                  options={TIMEZONES.map((tz) => ({ value: tz, label: t(`timezones.${tz.replace('/', '_')}`) }))}
                />
              )}
            />
          )}
        </Field>
        <Button type="submit" disabled={formState.isSubmitting}>
          {formState.isSubmitting ? t('onboarding.submitting') : t('onboarding.submit')}
        </Button>
      </form>
      <form className="grid gap-4 border-t border-border pt-5" onSubmit={openInvite} noValidate aria-labelledby="have-invite-title">
        <h2 id="have-invite-title" className="text-lead font-semibold text-text">{t('onboarding.inviteTitle')}</h2>
        <Field id="invite-link" label={t('onboarding.inviteLabel')} error={inviteError ?? undefined}>
          {(aria) => <Input {...aria} type="url" inputMode="url" autoComplete="off" placeholder="https://…/invite#t=…" value={inviteLink} onChange={(e) => { setInviteLink(e.target.value); setInviteError(null); }} />}
        </Field>
        <Button type="submit" variant="secondary">{t('onboarding.inviteOpen')}</Button>
      </form>
    </AuthCard>
  );
}
