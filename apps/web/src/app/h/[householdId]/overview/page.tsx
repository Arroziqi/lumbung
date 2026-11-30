'use client';

import { useParams } from 'next/navigation';
import { HouseholdShell, OverviewEmpty } from '@/features/household';

// S-05 Ringkasan (empty state until M2/M4).
export default function OverviewPage() {
  const { householdId } = useParams<{ householdId: string }>();
  return <HouseholdShell householdId={householdId}>{(household) => <OverviewEmpty household={household} />}</HouseholdShell>;
}
