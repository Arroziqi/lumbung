import { redirect } from 'next/navigation';

// /h/{householdId} opens the overview (UX spec §2).
export default async function HouseholdIndex({ params }: { params: Promise<{ householdId: string }> }) {
  const { householdId } = await params;
  redirect(`/h/${householdId}/overview`);
}
