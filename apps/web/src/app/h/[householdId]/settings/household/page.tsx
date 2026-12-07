'use client';

import { useParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { PeriodSettings } from '@/features/budgeting';
import { HouseholdSettings, HouseholdShell } from '@/features/household';

// S-15 Rumah tangga (US-008) with S-22 Periode anggaran (US-040).
export default function HouseholdSettingsRoute() {
  const { householdId } = useParams<{ householdId: string }>();
  const t = useTranslations('household.settings');
  return (
    <HouseholdShell householdId={householdId} back={{ href: `/h/${householdId}/settings`, label: t('title') }}>
      {(household, me) => (
        <HouseholdSettings household={household} me={me}>
          <PeriodSettings householdId={household.id} isOwner={household.my_role === 'owner'} />
        </HouseholdSettings>
      )}
    </HouseholdShell>
  );
}
