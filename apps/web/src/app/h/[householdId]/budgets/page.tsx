'use client';

import { useParams } from 'next/navigation';
import { useCallback } from 'react';
import { CurrentPeriodRedirect } from '@/features/budgeting';
import { HouseholdShell } from '@/features/household';

// /h/{id}/budgets opens the household's current budget period (ADR-0031).
export default function BudgetsIndex() {
  const { householdId } = useParams<{ householdId: string }>();
  const hrefOf = useCallback((key: string) => `/h/${householdId}/budgets/${key}`, [householdId]);
  return <HouseholdShell householdId={householdId}>{(h) => <CurrentPeriodRedirect householdId={h.id} hrefOf={hrefOf} />}</HouseholdShell>;
}
