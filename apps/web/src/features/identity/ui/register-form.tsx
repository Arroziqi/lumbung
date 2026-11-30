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
import { useRegister } from '../api/auth';
import { registerSchema, type RegisterInput } from '../model/schemas';
import { AuthCard } from '@/shared/ui/auth-card';
import { applyFieldErrors, useFieldMessage } from './use-field-message';

/** S-02 Daftar (US-001). `email_taken` is shown on the email field (AC-001-2). */
export function RegisterForm() {
  const t = useTranslations('auth');
  const te = useTranslations('errors');
  const msg = useFieldMessage();
  const router = useRouter();
  const signup = useRegister();
  const [formError, setFormError] = useState<string | null>(null);
  const { register, handleSubmit, setError, formState } = useForm<RegisterInput>({ defaultValues: { full_name: '', email: '', password: '' } });

  const onSubmit = handleSubmit(async (values) => {
    setFormError(null);
    const parsed = registerSchema.safeParse(values);
    if (!parsed.success) return void applyFieldErrors(setError, parsed.error);
    try {
      await signup.mutateAsync(parsed.data);
      router.replace('/');
    } catch (e) {
      const err = e instanceof ApiError ? e : new ApiError(undefined, 0);
      if (err.code === 'email_taken') return setError('email', { message: 'taken' });
      if (!applyFieldErrors(setError, err)) setFormError(te.has(err.code) ? te(err.code) : te('unknown'));
    }
  });

  const { errors } = formState;
  return (
    <AuthCard title={t('register.title')} lead={t('register.lead')}>
      {formError ? <Notice tone="danger">{formError}</Notice> : null}
      <form className="grid gap-4" onSubmit={onSubmit} noValidate>
        <Field id="full_name" label={t('fields.fullName')} error={msg('full_name', errors.full_name?.message)}>
          {(aria) => <Input {...aria} autoComplete="name" placeholder="Ani Lestari" {...register('full_name')} />}
        </Field>
        <Field id="email" label={t('fields.email')} error={msg('email', errors.email?.message)}>
          {(aria) => <Input {...aria} type="email" autoComplete="email" placeholder="nama@email.com" {...register('email')} />}
        </Field>
        <Field id="password" label={t('fields.password')} help={t('fields.passwordHelp')} error={msg('password', errors.password?.message)}>
          {(aria) => <Input {...aria} type="password" autoComplete="new-password" {...register('password')} />}
        </Field>
        <Button type="submit" disabled={formState.isSubmitting}>{formState.isSubmitting ? t('register.submitting') : t('register.submit')}</Button>
      </form>
      <p className="text-center text-body-sm text-text-muted">
        {t('register.haveAccount')} <Link className="font-semibold text-primary-text hover:underline" href="/login">{t('login.submit')}</Link>
      </p>
    </AuthCard>
  );
}
