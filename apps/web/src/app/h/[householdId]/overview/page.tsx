'use client';

import { useParams } from 'next/navigation';
import { HouseholdShell } from '@/features/household';
import { Overview } from '@/features/reporting';

// S-05 Ringkasan (US-018).
export default function OverviewPage() {
  const { householdId } = useParams<{ householdId: string }>();
  return (
    <HouseholdShell householdId={householdId}>
      {(household) => <Overview householdId={household.id} householdName={household.name} isOwner={household.my_role === 'owner'} />}
    </HouseholdShell>
  );
}
