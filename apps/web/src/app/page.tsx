'use client';

import { useTranslations } from 'next-intl';
import { SessionGate, useLogout } from '@/features/identity';
import { BRAND } from '@/shared/config';
import { ApiStatus } from '@/shared/ui/api-status';
import { Button } from '@/shared/ui/button';
import { LogoMark } from '@/shared/ui/logo';

// Signed-in home for Phase 2. Replaced by onboarding / household overview in M1
// (AC-001-1, AC-002-1 land here until households exist).
export default function HomePage() {
  const t = useTranslations('app');
  const logout = useLogout();
  return (
    <SessionGate>
      {(user) => (
        <main className="grid min-h-dvh place-items-center bg-bg p-6">
          <section className="grid w-full max-w-sm gap-5 rounded-md border border-border bg-surface p-6 shadow-1">
            <div className="flex items-center gap-3">
              <LogoMark size={40} />
              <span className="text-title text-text">{BRAND}</span>
            </div>
            <div className="grid gap-1">
              <h1 className="text-heading text-text">{t('hello', { name: user.full_name })}</h1>
              <p className="text-body text-text-muted">{t('signedInAs', { email: user.email })}</p>
            </div>
            <p className="text-body-sm text-text-muted">{t('nextMilestone')}</p>
            <ApiStatus />
            <Button variant="secondary" onClick={() => logout.mutate()} disabled={logout.isPending}>{t('logout')}</Button>
          </section>
        </main>
      )}
    </SessionGate>
  );
}
