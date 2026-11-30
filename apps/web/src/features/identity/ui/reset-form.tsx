'use client';

import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { useEffect, useState } from 'react';
import { useForm } from 'react-hook-form';
import { ApiError } from '@/shared/api/problem';
import { Button } from '@/shared/ui/button';
import { Field, Input } from '@/shared/ui/field';
import { Notice } from '@/shared/ui/notice';
import { useResetPassword } from '../api/auth';
import { resetSchema, tokenFromHash, type ResetInput } from '../model/schemas';
import { AuthCard } from '@/shared/ui/auth-card';
import { applyFieldErrors, useFieldMessage } from './use-field-message';

type State = 'loading' | 'form' | 'invalid' | 'done';

/**
 * S-18 Atur ulang kata sandi (US-022). The token is read from `#t=` and removed from the
 * address bar right away, so it does not stay in history (SRS-AUTH-012).
 */
export function ResetForm() {
  const t = useTranslations('auth');
  const te = useTranslations('errors');
  const msg = useFieldMessage();
  const reset = useResetPassword();
  const [{ token, state }, setView] = useState<{ token: string | null; state: State }>({ token: null, state: 'loading' });
  const setState = (next: State) => setView((v) => ({ ...v, state: next }));
  const [formError, setFormError] = useState<string | null>(null);
  const { register, handleSubmit, setError, formState } = useForm<ResetInput>({ defaultValues: { new_password: '', confirm: '' } });

  useEffect(() => {
    const tok = tokenFromHash(window.location.hash);
    if (window.location.hash) window.history.replaceState(null, '', window.location.pathname);
    // The fragment exists only in the browser, after hydration: syncing it is this effect's job.
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setView({ token: tok, state: tok ? 'form' : 'invalid' });
  }, []);

  const onSubmit = handleSubmit(async (values) => {
    setFormError(null);
    const parsed = resetSchema.safeParse(values);
    if (!parsed.success) return void applyFieldErrors(setError, parsed.error);
    try {
      await reset.mutateAsync({ token: token ?? '', new_password: parsed.data.new_password });
      setState('done');
    } catch (e) {
      const err = e instanceof ApiError ? e : new ApiError(undefined, 0);
      if (err.code === 'password_reset_invalid') return setState('invalid');
      if (!applyFieldErrors(setError, err)) setFormError(te.has(err.code) ? te(err.code) : te('unknown'));
    }
  });

  const primaryLink = 'inline-flex min-h-11 items-center justify-center rounded-sm bg-primary px-4 font-semibold text-on-primary hover:bg-primary-hover';
  if (state === 'loading') return <AuthCard title={t('reset.title')} />;
  if (state === 'invalid') {
    return (
      <AuthCard title={t('reset.invalidTitle')} lead={t('reset.invalidLead')}>
        <Link className={primaryLink} href="/forgot-password">{t('reset.requestAgain')}</Link>
      </AuthCard>
    );
  }
  if (state === 'done') {
    return (
      <AuthCard title={t('reset.doneTitle')} lead={t('reset.doneLead')}>
        <Link className={primaryLink} href="/login">{t('login.submit')}</Link>
      </AuthCard>
    );
  }
  const { errors } = formState;
  return (
    <AuthCard title={t('reset.title')} lead={t('reset.lead')}>
      {formError ? <Notice tone="danger">{formError}</Notice> : null}
      <form className="grid gap-4" onSubmit={onSubmit} noValidate>
        <Field id="new_password" label={t('fields.newPassword')} help={t('fields.passwordHelp')} error={msg('new_password', errors.new_password?.message)}>
          {(aria) => <Input {...aria} type="password" autoComplete="new-password" {...register('new_password')} />}
        </Field>
        <Field id="confirm" label={t('fields.confirmPassword')} error={msg('confirm', errors.confirm?.message)}>
          {(aria) => <Input {...aria} type="password" autoComplete="new-password" {...register('confirm')} />}
        </Field>
        <Button type="submit" disabled={formState.isSubmitting}>{t('reset.submit')}</Button>
      </form>
    </AuthCard>
  );
}
