import type { Metadata } from 'next';
import { ResetForm } from '@/features/identity';

export const metadata: Metadata = { title: 'Atur ulang kata sandi · Lumbung' };

export default function Page() {
  return <ResetForm />;
}
