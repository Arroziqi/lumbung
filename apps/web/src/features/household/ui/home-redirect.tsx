'use client';

import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { useEffect } from 'react';
import { Button } from '@/shared/ui/button';
import { Notice } from '@/shared/ui/notice';
import { useMyHouseholds } from '../api/households';
import { pendingInvite } from '../lib/pending-invite';
import { householdHome } from '../model/schemas';

/**
 * Signed-in entry point (`/`): a pending invitation first (S-02 "continues pending
 * invitation", AC-006-1), then onboarding for a user without a household, otherwise the
 * first household (OQ-11: no switcher in MVP 1, OQ-07).
 */
export function HomeRedirect() {
  const t = useTranslations('household');
  const te = useTranslations('errors');
  const router = useRouter();
  const mine = useMyHouseholds();

  useEffect(() => {
    if (pendingInvite()) return router.replace('/invite');
    if (!mine.data) return;
    const first = mine.data[0];
    router.replace(first ? householdHome(first.id) : '/onboarding');
  }, [mine.data, router]);

  if (mine.isError) {
    return (
      <main className="grid min-h-dvh place-items-center bg-bg p-6">
        <div className="grid w-full max-w-sm gap-3">
          <Notice tone="danger">{te('internal_error')}</Notice>
          <Button variant="secondary" onClick={() => void mine.refetch()}>{t('retry')}</Button>
        </div>
      </main>
    );
  }
  return <main className="grid min-h-dvh place-items-center bg-bg text-body text-text-muted" aria-busy="true">{t('loading')}</main>;
}
