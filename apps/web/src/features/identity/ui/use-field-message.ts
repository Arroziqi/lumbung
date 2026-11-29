'use client';

import { useTranslations } from 'next-intl';
import type { FieldValues, Path, UseFormSetError } from 'react-hook-form';
import type { ZodError } from 'zod';
import { ApiError } from '@/shared/api/problem';
import { fieldErrors } from '../model/schemas';

/** Message for a field error code: `auth.fieldErrors.<field>.<code>` or the generic one. */
export function useFieldMessage() {
  const t = useTranslations('auth.fieldErrors');
  return (field: string, code?: string) => {
    if (!code) return undefined;
    const specific = `${field}.${code}`;
    return t.has(specific) ? t(specific) : t.has(code) ? t(code) : t('invalid');
  };
}

/** Puts client (Zod) or server (422 errors[]) field errors on the form. */
export function applyFieldErrors<T extends FieldValues>(setError: UseFormSetError<T>, source: ZodError | ApiError) {
  const entries = source instanceof ApiError
    ? (source.fields ?? []).map((f) => [f.field, f.code] as const)
    : Object.entries(fieldErrors(source));
  for (const [field, code] of entries) setError(field as Path<T>, { type: 'validate', message: code });
  return entries.length > 0;
}
