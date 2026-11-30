'use client';

import { useParams } from 'next/navigation';
import { HouseholdShell } from '@/features/household';
import { HistoryPage } from '@/features/ledger';

// S-08 Transaksi (US-013).
export default function TransactionsRoute() {
  const { householdId } = useParams<{ householdId: string }>();
  return <HouseholdShell householdId={householdId}>{(h) => <HistoryPage householdId={h.id} timeZone={h.timezone} />}</HouseholdShell>;
}
