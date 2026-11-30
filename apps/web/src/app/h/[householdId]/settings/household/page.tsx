'use client';

import { useParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { HouseholdSettings, HouseholdShell } from '@/features/household';

// S-15 Rumah tangga (US-008).
export default function HouseholdSettingsRoute() {
  const { householdId } = useParams<{ householdId: string }>();
  const t = useTranslations('household.settings');
  return (
    <HouseholdShell householdId={householdId} back={{ href: `/h/${householdId}/settings`, label: t('title') }}>
      {(household, me) => <HouseholdSettings household={household} me={me} />}
    </HouseholdShell>
  );
}
