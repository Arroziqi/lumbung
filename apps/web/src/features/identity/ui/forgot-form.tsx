'use client';

import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { ApiError } from '@/shared/api/problem';
import { Button } from '@/shared/ui/button';
import { Field, Input } from '@/shared/ui/field';
import { Notice } from '@/shared/ui/notice';
import { useRequestReset } from '../api/auth';
import { forgotSchema, type ForgotInput } from '../model/schemas';
import { AuthCard } from '@/shared/ui/auth-card';
import { applyFieldErrors, useFieldMessage } from './use-field-message';

/** S-17 Lupa kata sandi (US-022): always the same confirmation (AC-022-1, AC-022-2). */
export function ForgotForm() {
  const t = useTranslations('auth');
  const te = useTranslations('errors');
  const msg = useFieldMessage();
  const request = useRequestReset();
  const [sent, setSent] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);
  const { register, handleSubmit, setError, formState } = useForm<ForgotInput>({ defaultValues: { email: '' } });

  const onSubmit = handleSubmit(async (values) => {
    setFormError(null);
    const parsed = forgotSchema.safeParse(values);
    if (!parsed.success) return void applyFieldErrors(setError, parsed.error);
    try {
      await request.mutateAsync(parsed.data);
      setSent(true);
    } catch (e) {
      const err = e instanceof ApiError ? e : new ApiError(undefined, 0);
      if (!applyFieldErrors(setError, err)) setFormError(te.has(err.code) ? te(err.code) : te('unknown'));
    }
  });

  if (sent) {
    return (
      <AuthCard title={t('forgot.sentTitle')} lead={t('forgot.sentLead')}>
        <Link className="inline-flex min-h-11 items-center justify-center rounded-sm border border-border-strong bg-surface px-4 font-semibold text-text hover:bg-surface-muted" href="/login">
          {t('backToLogin')}
        </Link>
      </AuthCard>
    );
  }
  return (
    <AuthCard title={t('forgot.title')} lead={t('forgot.lead')}>
      {formError ? <Notice tone="danger">{formError}</Notice> : null}
      <form className="grid gap-4" onSubmit={onSubmit} noValidate>
        <Field id="email" label={t('fields.email')} error={msg('email', formState.errors.email?.message)}>
          {(aria) => <Input {...aria} type="email" autoComplete="email" {...register('email')} />}
        </Field>
        <Button type="submit" disabled={formState.isSubmitting}>{t('forgot.submit')}</Button>
      </form>
      <Link className="text-center text-body-sm font-semibold text-primary-text hover:underline" href="/login">{t('backToLogin')}</Link>
    </AuthCard>
  );
}
