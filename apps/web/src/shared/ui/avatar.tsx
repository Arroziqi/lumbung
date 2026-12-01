import { cn } from '@/shared/lib/cn';

// Avatar atom (design system, UX spec S-16): initials on primary-soft. The photo variant
// arrives with profile photos (SRS-PRF-002..004, ADR-0016).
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

export function Avatar({ name, size = 'md', className }: { name: string; size?: keyof typeof sizes; className?: string }) {
  return (
    <span
      aria-hidden="true"
      className={cn('grid shrink-0 place-items-center rounded-full bg-primary-soft font-semibold text-primary-text', sizes[size], className)}
    >
      {initials(name)}
    </span>
  );
}
