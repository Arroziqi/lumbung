'use client';

import * as RadixSelect from '@radix-ui/react-select';
import { useCallback, useState } from 'react';
import { cn } from '@/shared/lib/cn';
import { Icon } from './icon';

// Select molecule (design system §5.1, M6): a listbox styled with the control tokens
// instead of the browser's native menu. Radix handles keyboard, focus and screen-reader
// semantics (ADR-0010). The trigger takes the Field's id/aria props, so <label htmlFor>
// names it.

export interface SelectOption {
  value: string;
  label: string;
}

interface SelectProps {
  id?: string;
  value: string;
  onValueChange: (value: string) => void;
  options: SelectOption[];
  disabled?: boolean;
  placeholder?: string;
  className?: string;
  'aria-invalid'?: boolean;
  'aria-describedby'?: string;
}

// Radix reserves the empty string for "no value"; options such as "Semua kategori" use it.
const EMPTY = '__empty__';
const toRadix = (v: string) => (v === '' ? EMPTY : v);
const fromRadix = (v: string) => (v === EMPTY ? '' : v);

export const triggerClass =
  'flex min-h-[var(--lb-control-height)] w-full items-center justify-between gap-2 rounded-[var(--lb-control-radius)] border-[length:var(--lb-control-border-width)] border-[var(--lb-control-border-color)] bg-[var(--lb-control-bg)] px-[var(--lb-control-padding-x)] text-left text-[length:var(--lb-control-font-size)] text-text hover:border-[var(--lb-control-border-color-hover)] focus-visible:border-[var(--lb-control-border-color-focus)] focus-visible:outline-none data-[state=open]:border-[var(--lb-control-border-color-focus)] aria-[invalid=true]:border-[var(--lb-control-border-color-invalid)] disabled:cursor-not-allowed disabled:bg-[var(--lb-control-bg-disabled)] data-[placeholder]:text-text-muted';

export function Select({ id, value, onValueChange, options, disabled, placeholder, className, ...aria }: SelectProps) {
  // Inside a modal <dialog> everything outside is inert, so the list opens in the dialog.
  const [container, setContainer] = useState<HTMLElement | null>(null);
  const trigger = useCallback((el: HTMLButtonElement | null) => {
    if (el) setContainer(el.closest('dialog'));
  }, []);
  return (
    <RadixSelect.Root value={value === '' && !options.some((o) => o.value === '') ? undefined : toRadix(value)} onValueChange={(v) => onValueChange(fromRadix(v))} disabled={disabled}>
      <RadixSelect.Trigger ref={trigger} id={id} className={cn(triggerClass, className)} {...aria}>
        <span className="min-w-0 truncate">
          <RadixSelect.Value placeholder={placeholder} />
        </span>
        <RadixSelect.Icon asChild>
          <Icon name="down" size="sm" className="text-text-muted" />
        </RadixSelect.Icon>
      </RadixSelect.Trigger>
      <RadixSelect.Portal container={container ?? undefined}>
        <RadixSelect.Content
          position="popper"
          sideOffset={4}
          className="z-50 max-h-[min(20rem,var(--radix-select-content-available-height))] min-w-[var(--radix-select-trigger-width)] overflow-hidden rounded-md border border-border bg-surface shadow-2"
        >
          <RadixSelect.Viewport className="p-1">
            {options.map((o) => (
              <RadixSelect.Item
                key={o.value}
                value={toRadix(o.value)}
                className="relative flex min-h-11 cursor-pointer select-none items-center rounded-sm py-2 pr-3 pl-9 text-body text-text outline-none data-[disabled]:pointer-events-none data-[disabled]:opacity-50 data-[highlighted]:bg-primary-soft data-[highlighted]:text-primary-text data-[state=checked]:font-semibold"
              >
                <RadixSelect.ItemIndicator className="absolute left-3 inline-flex">
                  <Icon name="check" size="sm" />
                </RadixSelect.ItemIndicator>
                <RadixSelect.ItemText>{o.label}</RadixSelect.ItemText>
              </RadixSelect.Item>
            ))}
          </RadixSelect.Viewport>
        </RadixSelect.Content>
      </RadixSelect.Portal>
    </RadixSelect.Root>
  );
}
