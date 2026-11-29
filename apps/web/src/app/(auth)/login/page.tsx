import type { Metadata } from 'next';
import { LoginForm } from '@/features/identity';

export const metadata: Metadata = { title: 'Masuk · Lumbung' };

export default function Page() {
  return <LoginForm />;
}
