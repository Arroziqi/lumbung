'use client';

import { useParams } from 'next/navigation';
import { HouseholdShell, OverviewEmpty } from '@/features/household';
import { SessionGate, useLogout } from '@/features/identity';

// S-05 Ringkasan (empty state until M2/M4).
export default function OverviewPage() {
  const { householdId } = useParams<{ householdId: string }>();
  const logout = useLogout();
  return (
    <SessionGate>
      {(user) => (
        <HouseholdShell householdId={householdId} userName={user.full_name} onLogout={() => logout.mutate()} loggingOut={logout.isPending}>
          {(household) => <OverviewEmpty household={household} />}
        </HouseholdShell>
      )}
    </SessionGate>
  );
}
