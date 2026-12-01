'use client';

import * as Menu from '@radix-ui/react-dropdown-menu';
import { useTranslations } from 'next-intl';
import { useRef, type ReactNode } from 'react';
import { Avatar } from '@/shared/ui/avatar';
import { Icon } from '@/shared/ui/icon';
import { AVATAR_ACCEPT } from '../lib/avatar-image';

interface AvatarEditorProps {
  name: string;
  src?: string | null;
  busy: boolean;
  onPick: (file: File | undefined) => void;
  onRemove: () => void;
}

/**
 * S-16 photo (US-023, M6): the avatar itself is the control, as in current apps. Hover or
 * focus shows a camera overlay, and a small camera badge stays visible for touch screens.
 * Without a photo a click opens the file picker; with one, a menu offers Ganti foto and
 * Hapus foto.
 */
export function AvatarEditor({ name, src, busy, onPick, onRemove }: AvatarEditorProps) {
  const t = useTranslations('auth.profile');
  const fileInput = useRef<HTMLInputElement>(null);
  const pick = () => fileInput.current?.click();

  const face: ReactNode = (
    <>
      <Avatar name={name} src={src} size="lg" />
      <span
        aria-hidden="true"
        className="absolute inset-0 grid place-items-center rounded-full bg-scrim text-on-primary opacity-0 transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100 group-data-[state=open]:opacity-100"
      >
        <Icon name="camera" />
      </span>
      <span aria-hidden="true" className="absolute -right-0.5 -bottom-0.5 grid size-7 place-items-center rounded-full border-2 border-surface bg-primary text-on-primary">
        <Icon name="camera" size="sm" />
      </span>
      <span className="sr-only">{busy ? t('photoUploading') : t('editPhoto')}</span>
    </>
  );
  const trigger = 'group relative shrink-0 rounded-full focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus-ring disabled:cursor-wait disabled:opacity-70';
  const item = 'flex min-h-11 cursor-pointer select-none items-center gap-3 rounded-sm px-3 text-body outline-none data-[highlighted]:bg-surface-muted';

  return (
    <>
      <input
        ref={fileInput}
        id="profile-photo"
        type="file"
        accept={AVATAR_ACCEPT}
        // Not in the tab order or the accessibility tree: the avatar button is the control.
        hidden
        disabled={busy}
        onChange={(e) => {
          const file = e.target.files?.[0];
          e.target.value = ''; // picking the same file again fires change
          onPick(file);
        }}
      />
      {src ? (
        <Menu.Root>
          <Menu.Trigger className={trigger} disabled={busy} aria-busy={busy}>
            {face}
          </Menu.Trigger>
          <Menu.Portal>
            <Menu.Content align="start" sideOffset={8} className="z-50 min-w-48 rounded-md border border-border bg-surface p-1 text-text shadow-2">
              <Menu.Item className={item} onSelect={pick}>
                <Icon name="image" className="text-text-muted" />
                {t('changePhoto')}
              </Menu.Item>
              <Menu.Item className={`${item} text-danger-text data-[highlighted]:bg-danger-soft`} onSelect={onRemove}>
                <Icon name="trash" />
                {t('removePhoto')}
              </Menu.Item>
            </Menu.Content>
          </Menu.Portal>
        </Menu.Root>
      ) : (
        <button type="button" className={trigger} disabled={busy} aria-busy={busy} onClick={pick}>
          {face}
        </button>
      )}
    </>
  );
}
