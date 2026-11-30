'use client';

import { useParams, useRouter } from 'next/navigation';
import { useEffect } from 'react';
import { periodIn } from '@/features/budgeting';
import { HouseholdShell } from '@/features/household';

// /h/{id}/budgets opens the current month in the household timezone.
function Redirect({ householdId, timeZone }: { householdId: string; timeZone: string }) {
  const router = useRouter();
  useEffect(() => router.replace(`/h/${householdId}/budgets/${periodIn(timeZone)}`), [householdId, timeZone, router]);
  return null;
}

export default function BudgetsIndex() {
  const { householdId } = useParams<{ householdId: string }>();
  return <HouseholdShell householdId={householdId}>{(h) => <Redirect householdId={h.id} timeZone={h.timezone} />}</HouseholdShell>;
}
