'use client';

import { useParams } from 'next/navigation';
import { BudgetPage } from '@/features/budgeting';
import { HouseholdShell } from '@/features/household';

// S-10 Anggaran (US-015..US-017).
export default function BudgetRoute() {
  const { householdId, period } = useParams<{ householdId: string; period: string }>();
  return <HouseholdShell householdId={householdId}>{(h) => <BudgetPage householdId={h.id} period={period} isOwner={h.my_role === 'owner'} />}</HouseholdShell>;
}
