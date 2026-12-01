'use client';

import { useState } from 'react';
import { useAvatarImage } from '@/shared/api/avatar';
import { cn } from '@/shared/lib/cn';

// Avatar atom (design system, UX spec S-16): the profile photo when the user has one
// (SRS-PRF-002..004, ADR-0016), otherwise initials on primary-soft.
const sizes = {
  sm: 'size-7 text-caption',
  md: 'size-10 text-label',
  lg: 'size-16 text-heading',
} as const;

/** First letter of the first and last word, upper-case ("Ani Lestari Putri" → "AP"). */
export function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  const first = parts[0]?.[0] ?? '';
  const last = parts.length > 1 ? (parts[parts.length - 1]?.[0] ?? '') : '';
  return (first + last).toUpperCase();
}

interface AvatarProps {
  name: string;
  /** `avatar_url` from the API; null or absent shows initials. */
  src?: string | null;
  size?: keyof typeof sizes;
  className?: string;
}

export function Avatar({ name, src, size = 'md', className }: AvatarProps) {
  const image = useAvatarImage(src);
  // A photo that still fails to decode falls back to initials, never a broken image.
  const [failed, setFailed] = useState<string | null>(null);
  const base = cn('grid shrink-0 place-items-center overflow-hidden rounded-full bg-primary-soft font-semibold text-primary-text', sizes[size], className);
  if (image && failed !== image) {
    // Decorative: the name is always shown or announced next to the avatar.
    // eslint-disable-next-line @next/next/no-img-element -- object URL of an authenticated image; next/image cannot load it
    return <img src={image} alt="" aria-hidden="true" data-avatar="photo" className={cn(base, 'object-cover')} onError={() => setFailed(image)} />;
  }
  return (
    <span aria-hidden="true" data-avatar="initials" className={base}>
      {initials(name)}
    </span>
  );
}
