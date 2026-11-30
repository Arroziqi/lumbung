'use client';

import { useTranslations } from 'next-intl';
import { useState } from 'react';
import type { User } from '@/features/identity';
import { ApiError } from '@/shared/api/problem';
import { Button } from '@/shared/ui/button';
import { ConfirmDialog } from '@/shared/ui/confirm-dialog';
import { Notice } from '@/shared/ui/notice';
import { useChangeRole, useMembers, useRemoveMember, type Household, type Member } from '../api/households';
import { InviteSection } from './invitations';
import { formatJoined } from '../model/schemas';

type Pending = { kind: 'promote' | 'demote' | 'remove'; member: Member } | null;

/**
 * S-13 Anggota (US-007): name, email, role and join date of every member (AC-007-1).
 * Owners promote, demote and remove others (AC-007-2, AC-007-4) and invite people
 * (US-004, InviteSection).
 */
export function MembersPage({ household, me }: { household: Household; me: User }) {
  const t = useTranslations('household.members');
  const tr = useTranslations('household.roles');
  const te = useTranslations('errors');
  const members = useMembers(household.id);
  const changeRole = useChangeRole(household.id);
  const remove = useRemoveMember(household.id);
  const [pending, setPending] = useState<Pending>(null);
  const [notice, setNotice] = useState<{ tone: 'success' | 'danger'; text: string } | null>(null);
  const isOwner = household.my_role === 'owner';

  const fail = (e: unknown) => {
    const code = e instanceof ApiError ? e.code : 'unknown';
    setNotice({ tone: 'danger', text: te.has(code) ? te(code) : te('unknown') });
  };

  const confirm = async () => {
    if (!pending) return;
    const { kind, member } = pending;
    try {
      if (kind === 'remove') {
        await remove.mutateAsync(member.id);
        setNotice({ tone: 'success', text: t('removed', { name: member.full_name }) });
      } else {
        await changeRole.mutateAsync({ memberId: member.id, role: kind === 'promote' ? 'owner' : 'member' });
        setNotice({ tone: 'success', text: t(kind === 'promote' ? 'promoted' : 'demoted', { name: member.full_name }) });
      }
    } catch (e) {
      fail(e);
    } finally {
      setPending(null);
    }
  };

  let list;
  if (members.isPending) {
    list = <div className="h-32 animate-pulse rounded-sm bg-surface-muted" aria-busy="true" aria-label={t('loading')} />;
  } else if (members.isError) {
    list = (
      <div className="grid gap-3">
        <Notice tone="danger">{te('internal_error')}</Notice>
        <Button variant="secondary" onClick={() => void members.refetch()}>{t('retry')}</Button>
      </div>
    );
  } else {
    list = (
      <ul className="grid divide-y divide-border">
        {members.data.map((m) => {
          const mine = m.user_id === me.id;
          return (
            <li key={m.id} className="grid gap-2 py-3">
              <div className="flex items-center gap-3">
                <span aria-hidden="true" className="grid size-10 shrink-0 place-items-center rounded-full bg-primary-soft text-label text-primary-text">
                  {initials(m.full_name)}
                </span>
                <span className="grid min-w-0 flex-1">
                  <span className="truncate text-label text-text">{mine ? t('you', { name: m.full_name }) : m.full_name}</span>
                  <span className="truncate text-caption text-text-muted">{m.email}</span>
                  <span className="text-caption text-text-muted">{t('joined', { date: formatJoined(m.joined_at, household.timezone) })}</span>
                </span>
                <span className={m.role === 'owner' ? 'shrink-0 rounded-full bg-primary-soft px-2 py-0.5 text-caption font-semibold text-primary-text' : 'shrink-0 rounded-full bg-surface-muted px-2 py-0.5 text-caption font-semibold text-text-muted'}>
                  {tr(m.role)}
                </span>
              </div>
              {isOwner && !mine ? (
                <div className="flex flex-wrap gap-2 pl-13">
                  <Button size="sm" variant="secondary" onClick={() => setPending({ kind: m.role === 'owner' ? 'demote' : 'promote', member: m })}
                    aria-label={t(m.role === 'owner' ? 'demoteFor' : 'promoteFor', { name: m.full_name })}>
                    {t(m.role === 'owner' ? 'demote' : 'promote')}
                  </Button>
                  <Button size="sm" variant="danger" onClick={() => setPending({ kind: 'remove', member: m })} aria-label={t('removeFor', { name: m.full_name })}>
                    {t('remove')}
                  </Button>
                </div>
              ) : null}
            </li>
          );
        })}
      </ul>
    );
  }

  return (
    <>
      <h1 className="text-title text-text">{t('title')}</h1>
      {notice ? <Notice tone={notice.tone}>{notice.text}</Notice> : null}
      <section className="grid gap-2 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6" aria-labelledby="members-title">
        <h2 id="members-title" className="text-heading text-text">{t('count', { count: members.data?.length ?? 0 })}</h2>
        {list}
      </section>
      {isOwner ? <InviteSection household={household} /> : null}
      <ConfirmDialog
        open={pending !== null}
        title={pending ? t(`confirm.${pending.kind}.title`, { name: pending.member.full_name }) : ''}
        confirmLabel={pending ? t(`confirm.${pending.kind}.action`) : ''}
        cancelLabel={t('cancel')}
        danger={pending?.kind === 'remove'}
        busy={remove.isPending || changeRole.isPending}
        onConfirm={() => void confirm()}
        onCancel={() => setPending(null)}
      >
        {pending ? t(`confirm.${pending.kind}.text`) : null}
      </ConfirmDialog>
    </>
  );
}

function initials(name: string): string {
  const parts = name.trim().split(/\s+/);
  return ((parts[0]?.[0] ?? '') + (parts.length > 1 ? (parts[parts.length - 1]?.[0] ?? '') : '')).toUpperCase();
}
