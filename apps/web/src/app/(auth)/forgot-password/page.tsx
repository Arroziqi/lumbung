import type { Metadata } from 'next';
import { ForgotForm } from '@/features/identity';

export const metadata: Metadata = { title: 'Lupa kata sandi · Lumbung' };

export default function Page() {
  return <ForgotForm />;
}
