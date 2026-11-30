'use client';

import { useParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { HouseholdShell } from '@/features/household';
import { TransactionDetail } from '@/features/ledger';

// S-09 Detail transaksi (US-011, US-012).
export default function TransactionRoute() {
  const { householdId, transactionId } = useParams<{ householdId: string; transactionId: string }>();
  const t = useTranslations('ledger.history');
  return (
    <HouseholdShell householdId={householdId} back={{ href: `/h/${householdId}/transactions`, label: t('title') }}>
      {(h) => <TransactionDetail householdId={h.id} timeZone={h.timezone} transactionId={transactionId} />}
    </HouseholdShell>
  );
}
