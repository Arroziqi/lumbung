'use client';

import { useParams } from 'next/navigation';
import { HouseholdShell, SettingsIndex } from '@/features/household';

// Pengaturan (UX spec §2).
export default function SettingsPage() {
  const { householdId } = useParams<{ householdId: string }>();
  return <HouseholdShell householdId={householdId}>{(household) => <SettingsIndex household={household} />}</HouseholdShell>;
}
