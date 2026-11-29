import type { Metadata } from 'next';
import { RegisterForm } from '@/features/identity';

export const metadata: Metadata = { title: 'Daftar · Lumbung' };

export default function Page() {
  return <RegisterForm />;
}
