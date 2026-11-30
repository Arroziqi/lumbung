import type { Metadata } from 'next';
import { InvitePage } from '@/features/household';

export const metadata: Metadata = { title: 'Undangan · Lumbung' };

// S-03 Undangan (US-006). Public: the token is in the URL fragment.
export default function Page() {
  return <InvitePage />;
}
