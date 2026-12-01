'use client';

import { useTranslations } from 'next-intl';
import { useRef, useState } from 'react';
import { useForm } from 'react-hook-form';
import { ApiError } from '@/shared/api/problem';
import { Avatar } from '@/shared/ui/avatar';
import { Button } from '@/shared/ui/button';
import { Field, Input } from '@/shared/ui/field';
import { Notice } from '@/shared/ui/notice';
import { useDeleteAvatar, useLogout, usePutAvatar, useUpdateProfile, type User } from '../api/auth';
import { AVATAR_ACCEPT, AvatarImageError, prepareAvatar } from '../lib/avatar-image';
import { profileSchema, type ProfileInput } from '../model/schemas';
import { applyFieldErrors, useFieldMessage } from './use-field-message';

/**
 * S-16 Profil (US-023): photo or initials with Tambah/Ganti/Hapus foto (SRS-PRF-002..004),
 * name (editable, SRS-PRF-001), email (read-only in MVP 1) and logout.
 */
export function ProfileSettings({ me, roleLabel }: { me: User; roleLabel?: string }) {
  const t = useTranslations('auth');
  const te = useTranslations('errors');
  const msg = useFieldMessage();
  const update = useUpdateProfile();
  const logout = useLogout();
  const putAvatar = usePutAvatar();
  const deleteAvatar = useDeleteAvatar();
  const fileInput = useRef<HTMLInputElement>(null);
  const photoBusy = putAvatar.isPending || deleteAvatar.isPending;
  const [notice, setNotice] = useState<{ tone: 'success' | 'danger'; text: string } | null>(null);
  const { register, handleSubmit, setError, formState } = useForm<ProfileInput>({ values: { full_name: me.full_name } });

  const onSubmit = handleSubmit(async (values) => {
    setNotice(null);
    const parsed = profileSchema.safeParse(values);
    if (!parsed.success) return void applyFieldErrors(setError, parsed.error);
    try {
      await update.mutateAsync(parsed.data);
      setNotice({ tone: 'success', text: t('profile.saved') });
    } catch (e) {
      const err = e instanceof ApiError ? e : new ApiError(undefined, 0);
      if (!applyFieldErrors(setError, err)) setNotice({ tone: 'danger', text: te.has(err.code) ? te(err.code) : te('unknown') });
    }
  });

  const onPhoto = async (file: File | undefined) => {
    if (fileInput.current) fileInput.current.value = ''; // picking the same file again fires change
    if (!file) return;
    setNotice(null);
    try {
      await putAvatar.mutateAsync(await prepareAvatar(file));
      setNotice({ tone: 'success', text: t('profile.photoSaved') });
    } catch (e) {
      if (e instanceof AvatarImageError) return setNotice({ tone: 'danger', text: t(`profile.photoErrors.${e.problem}`) });
      const code = e instanceof ApiError ? e.code : 'unknown';
      setNotice({ tone: 'danger', text: code === 'validation_failed' ? t('profile.photoErrors.unreadable') : te.has(code) ? te(code) : te('unknown') });
    }
  };

  const onRemovePhoto = async () => {
    setNotice(null);
    try {
      await deleteAvatar.mutateAsync();
      setNotice({ tone: 'success', text: t('profile.photoRemoved') });
    } catch (e) {
      const code = e instanceof ApiError ? e.code : 'unknown';
      setNotice({ tone: 'danger', text: te.has(code) ? te(code) : te('unknown') });
    }
  };

  const { errors } = formState;
  return (
    <>
      <h1 className="text-title text-text">{t('profile.title')}</h1>
      {notice ? <Notice tone={notice.tone}>{notice.text}</Notice> : null}
      <section className="grid gap-4 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6" aria-label={t('profile.title')}>
        <div className="flex items-center gap-4">
          <Avatar name={me.full_name} src={me.avatar_url} size="lg" />
          <div className="grid min-w-0 gap-1">
            <span className="truncate text-lead text-text">{me.full_name}</span>
            <span className="truncate text-body-sm text-text-muted">{roleLabel ? `${me.email} · ${roleLabel}` : me.email}</span>
          </div>
        </div>
        <div className="grid gap-2">
          <div className="flex flex-wrap gap-2">
            <input
              ref={fileInput}
              id="profile-photo"
              type="file"
              accept={AVATAR_ACCEPT}
              // Not in the tab order or the accessibility tree: the button below is the control.
              hidden
              disabled={photoBusy}
              onChange={(e) => void onPhoto(e.target.files?.[0])}
            />
            <Button variant="secondary" size="sm" disabled={photoBusy} onClick={() => fileInput.current?.click()}>
              {putAvatar.isPending ? t('profile.photoUploading') : me.avatar_url ? t('profile.changePhoto') : t('profile.addPhoto')}
            </Button>
            {me.avatar_url ? (
              <Button variant="danger" size="sm" disabled={photoBusy} onClick={() => void onRemovePhoto()}>{t('profile.removePhoto')}</Button>
            ) : null}
          </div>
          <span className="text-caption text-text-muted">{t('profile.photoHelp')}</span>
        </div>
      </section>
      <section className="grid gap-4 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6">
        <form className="grid gap-4" onSubmit={onSubmit} noValidate>
          <Field id="full_name" label={t('profile.name')} error={msg('full_name', errors.full_name?.message)}>
            {(aria) => <Input {...aria} autoComplete="name" {...register('full_name')} />}
          </Field>
          <Field id="email" label={t('fields.email')} help={t('profile.emailHelp')}>
            {(aria) => <Input {...aria} type="email" value={me.email} disabled readOnly />}
          </Field>
          <Button type="submit" className="w-fit" disabled={formState.isSubmitting}>
            {formState.isSubmitting ? t('profile.saving') : t('profile.save')}
          </Button>
        </form>
      </section>
      <Button variant="secondary" className="w-full" onClick={() => logout.mutate()} disabled={logout.isPending}>
        {t('profile.logout')}
      </Button>
    </>
  );
}
