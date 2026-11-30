'use client';

import { useParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { HouseholdShell } from '@/features/household';
import { CategoriesPage } from '@/features/ledger';

// S-14 Kategori (US-014).
export default function CategoriesRoute() {
  const { householdId } = useParams<{ householdId: string }>();
  const t = useTranslations('household.settings');
  return (
    <HouseholdShell householdId={householdId} back={{ href: `/h/${householdId}/settings`, label: t('title') }}>
      {(household) => <CategoriesPage householdId={household.id} isOwner={household.my_role === 'owner'} />}
    </HouseholdShell>
  );
}
