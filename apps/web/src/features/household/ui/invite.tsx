'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { useEffect, useState } from 'react';
import { useLogout, useSession } from '@/features/identity';
import { ApiError } from '@/shared/api/problem';
import { AuthCard } from '@/shared/ui/auth-card';
import { Button } from '@/shared/ui/button';
import { Notice } from '@/shared/ui/notice';
import { useAcceptInvitation, useInvitationPreview } from '../api/households';
import { clearPendingInvite, pendingInvite, savePendingInvite, tokenFromHash } from '../lib/pending-invite';
import { formatJoined, householdHome } from '../model/schemas';

const link = 'font-semibold text-primary-text hover:underline';

/**
 * S-03 Undangan (US-006). The token comes from `#t=` (then leaves the address bar) or
 * from a pending invitation of this tab. Logged out: preview + Daftar/Masuk, which come
 * back here (AC-006-1). Logged in: Gabung (AC-006-2).
 */
export function InvitePage() {
  const t = useTranslations('household.invite');
  const te = useTranslations('errors');
  const router = useRouter();
  const session = useSession();
  const logout = useLogout();
  const accept = useAcceptInvitation();
  const [token, setToken] = useState<string | null | undefined>(undefined);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    // On load, and again when another link is opened in this tab (only the fragment
    // changes, so the page does not reload).
    const read = () => {
      const fromHash = tokenFromHash(window.location.hash);
      if (window.location.hash) window.history.replaceState(null, '', window.location.pathname);
      if (fromHash) savePendingInvite(fromHash);
      setToken(fromHash ?? pendingInvite());
      setError(null);
    };
    read();
    window.addEventListener('hashchange', read);
    return () => window.removeEventListener('hashchange', read);
  }, []);

  const preview = useInvitationPreview(token ?? null);
  const invalid = token === null || (preview.error instanceof ApiError && preview.error.code === 'invitation_invalid');

  useEffect(() => {
    if (invalid) clearPendingInvite();
  }, [invalid]);

  if (token === undefined || (token && preview.isPending) || session.isPending) {
    return <main className="grid min-h-dvh place-items-center bg-bg text-body text-text-muted" aria-busy="true">{t('loading')}</main>;
  }
  if (invalid) {
    return (
      <AuthCard title={t('invalidTitle')} lead={t('invalidLead')}>
        <Link className={link} href="/">{t('home')}</Link>
      </AuthCard>
    );
  }
  if (preview.isError || !preview.data) {
    const code = preview.error instanceof ApiError ? preview.error.code : 'unknown';
    return (
      <AuthCard title={t('title')}>
        <Notice tone="danger">{te.has(code) ? te(code) : te('unknown')}</Notice>
        <Button variant="secondary" onClick={() => void preview.refetch()}>{t('retry')}</Button>
      </AuthCard>
    );
  }

  const p = preview.data;
  const user = session.data;
  const join = async () => {
    setError(null);
    try {
      const h = await accept.mutateAsync(token as string);
      clearPendingInvite();
      router.replace(householdHome(h.id));
    } catch (e) {
      const code = e instanceof ApiError ? e.code : 'unknown';
      if (code === 'already_member' || code === 'invitation_invalid') clearPendingInvite();
      setError(te.has(code) ? te(code) : te('unknown'));
    }
  };

  return (
    <AuthCard title={p.household_name} lead={t('lead', { inviter: p.inviter_name })}>
      <p className="text-caption text-text-muted">{t('meta', { date: formatJoined(p.expires_at) })}</p>
      {p.kind === 'email' && p.email_hint ? <Notice tone="info">{t('emailFor', { email: p.email_hint })}</Notice> : null}
      {error ? <Notice tone="danger">{error}</Notice> : null}
      {user ? (
        <>
          <Button onClick={() => void join()} disabled={accept.isPending}>
            {accept.isPending ? t('joining') : t('join', { name: user.full_name })}
          </Button>
          <p className="text-center text-body-sm text-text-muted">
            {t('notYou', { name: user.full_name })}{' '}
            <button type="button" className={link} onClick={() => logout.mutate()}>{t('otherAccount')}</button>
          </p>
        </>
      ) : (
        <>
          <p className="text-body-sm text-text-muted">{t('signedOut')}</p>
          <Link className="inline-flex min-h-11 items-center justify-center rounded-sm bg-primary px-4 font-semibold text-on-primary hover:bg-primary-hover" href="/register">{t('register')}</Link>
          <p className="text-center text-body-sm text-text-muted">
            {t('haveAccount')} <Link className={link} href="/login">{t('login')}</Link>
          </p>
        </>
      )}
    </AuthCard>
  );
}
