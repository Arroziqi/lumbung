'use client';

import { useParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { HouseholdShell } from '@/features/household';
import { ProfileSettings } from '@/features/identity';

// S-16 Profil (US-023).
export default function ProfileRoute() {
  const { householdId } = useParams<{ householdId: string }>();
  const t = useTranslations('household');
  return (
    <HouseholdShell householdId={householdId} back={{ href: `/h/${householdId}/settings`, label: t('settings.title') }}>
      {(household, me) => <ProfileSettings me={me} roleLabel={t(`roles.${household.my_role}`)} />}
    </HouseholdShell>
  );
}
