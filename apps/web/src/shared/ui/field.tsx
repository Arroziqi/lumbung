import type { InputHTMLAttributes, ReactNode, SelectHTMLAttributes } from 'react';
import { cn } from '@/shared/lib/cn';

// Form control atoms (design system §5.1, component.control tokens).
const control =
  'min-h-[var(--lb-control-height)] w-full rounded-[var(--lb-control-radius)] border-[length:var(--lb-control-border-width)] border-[var(--lb-control-border-color)] bg-[var(--lb-control-bg)] px-[var(--lb-control-padding-x)] text-[length:var(--lb-control-font-size)] text-text hover:border-[var(--lb-control-border-color-hover)] focus:border-[var(--lb-control-border-color-focus)] focus:outline-none aria-[invalid=true]:border-[var(--lb-control-border-color-invalid)] disabled:cursor-not-allowed disabled:bg-[var(--lb-control-bg-disabled)]';

/** Native select with the control look (prototype `.select`). */
export function Select({ className, ...props }: SelectHTMLAttributes<HTMLSelectElement>) {
  return <select className={cn(control, className)} {...props} />;
}

export function Input({ className, ...props }: InputHTMLAttributes<HTMLInputElement>) {
  return (
    <input
      className={cn(
        'min-h-[var(--lb-control-height)] w-full rounded-[var(--lb-control-radius)] border-[length:var(--lb-control-border-width)] border-[var(--lb-control-border-color)] bg-[var(--lb-control-bg)] px-[var(--lb-control-padding-x)] text-[length:var(--lb-control-font-size)] text-text placeholder:text-text-muted hover:border-[var(--lb-control-border-color-hover)] focus:border-[var(--lb-control-border-color-focus)] focus:outline-none aria-[invalid=true]:border-[var(--lb-control-border-color-invalid)] disabled:cursor-not-allowed disabled:bg-[var(--lb-control-bg-disabled)]',
        className,
      )}
      {...props}
    />
  );
}

interface FieldProps {
  id: string;
  label: string;
  error?: string;
  help?: string;
  /** Extra content on the label row, e.g. a "Lupa kata sandi?" link. */
  aside?: ReactNode;
  children: (aria: { id: string; 'aria-invalid': boolean; 'aria-describedby'?: string }) => ReactNode;
}

/** Label + control + help/error text, wired for screen readers. */
export function Field({ id, label, error, help, aside, children }: FieldProps) {
  const describedBy = error ? `${id}-error` : help ? `${id}-help` : undefined;
  return (
    <div className="grid gap-1.5">
      <div className="flex items-center justify-between gap-2">
        <label htmlFor={id} className="text-label text-text">{label}</label>
        {aside}
      </div>
      {children({ id, 'aria-invalid': Boolean(error), 'aria-describedby': describedBy })}
      {error ? (
        <span id={`${id}-error`} className="text-caption font-medium text-danger-text">{error}</span>
      ) : help ? (
        <span id={`${id}-help`} className="text-caption text-text-muted">{help}</span>
      ) : null}
    </div>
  );
}
