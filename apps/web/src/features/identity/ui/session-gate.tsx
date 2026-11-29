'use client';

import { useQueryClient } from '@tanstack/react-query';
import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { useEffect, type ReactNode } from 'react';
import { onSessionEnd } from '@/shared/api/session';
import { identityKeys, useSession, type User } from '../api/auth';

/**
 * Renders children only for a signed-in user; otherwise goes to /login. Also sends the
 * user to /login when a later refresh fails (AC-002-4).
 */
export function SessionGate({ children }: { children: (user: User) => ReactNode }) {
  const t = useTranslations('auth');
  const router = useRouter();
  const qc = useQueryClient();
  const session = useSession();

  useEffect(() => onSessionEnd(() => {
    qc.setQueryData(identityKeys.session, null);
    router.replace('/login');
  }), [qc, router]);

  useEffect(() => {
    if (session.isSuccess && !session.data) router.replace('/login');
  }, [session.isSuccess, session.data, router]);

  if (!session.data) {
    return <main className="grid min-h-dvh place-items-center bg-bg text-body text-text-muted" aria-busy="true">{t('checkingSession')}</main>;
  }
  return <>{children(session.data)}</>;
}
