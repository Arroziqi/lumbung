'use client';

import { Onboarding } from '@/features/household';
import { SessionGate } from '@/features/identity';

// S-04 Onboarding (US-003).
export default function OnboardingPage() {
  return <SessionGate>{(user) => <Onboarding fullName={user.full_name} />}</SessionGate>;
}
