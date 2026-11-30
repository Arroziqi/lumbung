'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { ApiError } from '@/shared/api/problem';
import { Button } from '@/shared/ui/button';
import { Field, Input } from '@/shared/ui/field';
import { Notice } from '@/shared/ui/notice';
import { useLogin } from '../api/auth';
import { loginSchema, type LoginInput } from '../model/schemas';
import { AuthCard } from '@/shared/ui/auth-card';
import { applyFieldErrors, useFieldMessage } from './use-field-message';

/** S-01 Masuk (US-002). Wrong email and wrong password show the same message (AC-002-2). */
export function LoginForm() {
  const t = useTranslations('auth');
  const te = useTranslations('errors');
  const msg = useFieldMessage();
  const router = useRouter();
  const login = useLogin();
  const [formError, setFormError] = useState<string | null>(null);
  const { register, handleSubmit, setError, formState } = useForm<LoginInput>({ defaultValues: { email: '', password: '' } });

  const onSubmit = handleSubmit(async (values) => {
    setFormError(null);
    const parsed = loginSchema.safeParse(values);
    if (!parsed.success) return void applyFieldErrors(setError, parsed.error);
    try {
      await login.mutateAsync(parsed.data);
      router.replace('/');
    } catch (e) {
      const err = e instanceof ApiError ? e : new ApiError(undefined, 0);
      if (!applyFieldErrors(setError, err)) setFormError(te.has(err.code) ? te(err.code) : te('unknown'));
    }
  });

  const { errors } = formState;
  return (
    <AuthCard title={t('login.title')} lead={t('login.lead')}>
      {formError ? <Notice tone="danger">{formError}</Notice> : null}
      <form className="grid gap-4" onSubmit={onSubmit} noValidate>
        <Field id="email" label={t('fields.email')} error={msg('email', errors.email?.message)}>
          {(aria) => <Input {...aria} type="email" autoComplete="email" {...register('email')} />}
        </Field>
        <Field
          id="password"
          label={t('fields.password')}
          error={msg('password', errors.password?.message)}
          aside={<Link className="text-body-sm font-semibold text-primary-text hover:underline" href="/forgot-password">{t('login.forgot')}</Link>}
        >
          {(aria) => <Input {...aria} type="password" autoComplete="current-password" {...register('password')} />}
        </Field>
        <Button type="submit" disabled={formState.isSubmitting}>{formState.isSubmitting ? t('login.submitting') : t('login.submit')}</Button>
      </form>
      <p className="text-center text-body-sm text-text-muted">
        {t('login.noAccount')} <Link className="font-semibold text-primary-text hover:underline" href="/register">{t('register.submit')}</Link>
      </p>
    </AuthCard>
  );
}
