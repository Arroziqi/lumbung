'use client';

import { useParams } from 'next/navigation';
import { HouseholdShell } from '@/features/household';
import { WeeklyReportPage } from '@/features/reporting';

// S-11 Laporan mingguan (US-019).
export default function WeeklyReportRoute() {
  const { householdId } = useParams<{ householdId: string }>();
  return <HouseholdShell householdId={householdId}>{(h) => <WeeklyReportPage householdId={h.id} timeZone={h.timezone} />}</HouseholdShell>;
}
