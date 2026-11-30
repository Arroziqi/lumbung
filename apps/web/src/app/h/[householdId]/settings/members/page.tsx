'use client';

import { useParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { HouseholdShell, MembersPage } from '@/features/household';

// S-13 Anggota & undangan (US-007; invitations later in M1).
export default function MembersRoute() {
  const { householdId } = useParams<{ householdId: string }>();
  const t = useTranslations('household.settings');
  return (
    <HouseholdShell householdId={householdId} back={{ href: `/h/${householdId}/settings`, label: t('title') }}>
      {(household, me) => <MembersPage household={household} me={me} />}
    </HouseholdShell>
  );
}
