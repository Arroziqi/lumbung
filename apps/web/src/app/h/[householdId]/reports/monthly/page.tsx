'use client';

import { useParams } from 'next/navigation';
import { useCallback } from 'react';
import { CurrentPeriodRedirect } from '@/features/budgeting';
import { HouseholdShell } from '@/features/household';

// /h/{id}/reports/monthly opens the household's current budget period (ADR-0031).
export default function MonthlyIndex() {
  const { householdId } = useParams<{ householdId: string }>();
  const hrefOf = useCallback((key: string) => `/h/${householdId}/reports/monthly/${key}`, [householdId]);
  return <HouseholdShell householdId={householdId}>{(h) => <CurrentPeriodRedirect householdId={h.id} hrefOf={hrefOf} />}</HouseholdShell>;
}
