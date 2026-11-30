import { beforeEach, describe, expect, it } from 'vitest';
import { clearPendingInvite, pendingInvite, savePendingInvite, tokenFromHash, tokenFromLink } from './pending-invite';

const tok = 'a'.repeat(43);

describe('tokenFromHash', () => {
  it('reads #t= and checks the length', () => {
    expect(tokenFromHash(`#t=${tok}`)).toBe(tok);
    expect(tokenFromHash('#t=short')).toBeNull();
    expect(tokenFromHash(`#t=${'a'.repeat(101)}`)).toBeNull();
    expect(tokenFromHash('')).toBeNull();
  });
});

describe('tokenFromLink', () => {
  it('accepts invitation links only', () => {
    expect(tokenFromLink(` https://lumbung-web.vercel.app/invite#t=${tok} `)).toBe(tok);
    expect(tokenFromLink(`http://localhost:3000/invite/#t=${tok}`)).toBe(tok);
    expect(tokenFromLink(`https://x.test/reset-password#t=${tok}`)).toBeNull();
    expect(tokenFromLink(tok)).toBeNull();
    expect(tokenFromLink('https://x.test/invite')).toBeNull();
  });
});

describe('pending invitation storage', () => {
  beforeEach(() => clearPendingInvite());
  it('saves, reads and clears', () => {
    expect(pendingInvite()).toBeNull();
    savePendingInvite(tok);
    expect(pendingInvite()).toBe(tok);
    clearPendingInvite();
    expect(pendingInvite()).toBeNull();
  });
});
