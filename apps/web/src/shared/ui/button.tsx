import { cva, type VariantProps } from 'class-variance-authority';
import type { ButtonHTMLAttributes } from 'react';
import { cn } from '@/shared/lib/cn';

// Button atom (design system §5.1). Classes use semantic tokens only.
const button = cva(
  'inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-sm px-4 text-[length:var(--lb-button-font-size)] font-semibold transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus-ring disabled:cursor-not-allowed disabled:opacity-55',
  {
    variants: {
      variant: {
        primary: 'bg-primary text-on-primary hover:bg-primary-hover',
        secondary: 'border border-border-strong bg-surface text-text hover:bg-surface-muted',
        ghost: 'bg-transparent text-text hover:bg-surface-muted',
        danger: 'border border-border-strong bg-surface text-danger-text hover:bg-danger-soft',
      },
      size: { md: 'min-h-11', sm: 'min-h-9 px-3' },
    },
    defaultVariants: { variant: 'primary', size: 'md' },
  },
);

export type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & VariantProps<typeof button>;

export function Button({ className, variant, size, ...props }: ButtonProps) {
  return <button className={cn(button({ variant, size }), className)} {...props} />;
}
