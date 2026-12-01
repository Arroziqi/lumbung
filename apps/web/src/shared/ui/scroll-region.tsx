import type { ComponentProps } from 'react';
import { cn } from '@/shared/lib/cn';

// Horizontal scroll container for wide tables and charts on phones. Keyboard users must
// be able to scroll it too (WCAG 2.1.1; axe `scrollable-region-focusable`), so it is a
// named, focusable region with the usual focus ring. Its `aria-label` says that it scrolls
// and must differ from the section's own name (no two regions with one name).
type ScrollRegionProps = ComponentProps<'div'> & { 'aria-label': string };

export function ScrollRegion({ className, ...props }: ScrollRegionProps) {
  return (
    <div
      role="region"
      tabIndex={0}
      className={cn('overflow-x-auto focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus-ring', className)}
      {...props}
    />
  );
}
