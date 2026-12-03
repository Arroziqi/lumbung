'use client';

import { useParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { ImportPage } from '@/features/capture';
import { HouseholdShell } from '@/features/household';

// S-19 Impor (UX spec MVP 2 §3.3, US-032..US-034).
export default function ImportRoute() {
  const { householdId } = useParams<{ householdId: string }>();
  const t = useTranslations('ledger.history');
  return (
    <HouseholdShell householdId={householdId} back={{ href: `/h/${householdId}/transactions`, label: t('title') }}>
      {(h) => <ImportPage householdId={h.id} timeZone={h.timezone} />}
    </HouseholdShell>
  );
}
