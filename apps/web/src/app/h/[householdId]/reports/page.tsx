'use client';

import { useParams, useRouter } from 'next/navigation';
import { useEffect } from 'react';

// /h/{id}/reports opens the weekly report (S-11); the monthly report follows in M4.3.
export default function ReportsIndex() {
  const { householdId } = useParams<{ householdId: string }>();
  const router = useRouter();
  useEffect(() => router.replace(`/h/${householdId}/reports/weekly`), [householdId, router]);
  return null;
}
