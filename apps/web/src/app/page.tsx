'use client';

import { HomeRedirect } from '@/features/household';
import { SessionGate } from '@/features/identity';

// Signed-in entry: onboarding (S-04) without a household, else the first household (OQ-11).
export default function HomePage() {
  return <SessionGate>{() => <HomeRedirect />}</SessionGate>;
}
