'use client';

import { useParams } from 'next/navigation';
import { HouseholdShell } from '@/features/household';
import { MonthlyReportPage } from '@/features/reporting';

// S-12 Laporan bulanan (US-020, US-021).
export default function MonthlyReportRoute() {
  const { householdId, period } = useParams<{ householdId: string; period: string }>();
  return <HouseholdShell householdId={householdId}>{(h) => <MonthlyReportPage householdId={h.id} period={period} timeZone={h.timezone} />}</HouseholdShell>;
}
