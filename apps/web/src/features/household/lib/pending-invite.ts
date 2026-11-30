// The invitation token a visitor is following (S-03 → S-01/S-02 → S-03). Kept in
// sessionStorage of this tab only, so it survives the trip through Masuk/Daftar but not
// the tab; it never reaches the server except in preview/accept bodies (cross-cutting
// concerns §8: tokens travel in the URL fragment, never in a query or path).

const KEY = 'lumbung.pendingInvite';

/** Token from `#t=<token>` (20–100 chars, contract InvitationTokenRequest), or null. */
export function tokenFromHash(hash: string): string | null {
  const t = new URLSearchParams(hash.replace(/^#/, '')).get('t');
  return t && t.length >= 20 && t.length <= 100 ? t : null;
}

/** Token from a pasted invitation link (`…/invite#t=…`), or null. */
export function tokenFromLink(input: string): string | null {
  const s = input.trim();
  const i = s.indexOf('#');
  return i < 0 || !s.slice(0, i).replace(/\/+$/, '').endsWith('/invite') ? null : tokenFromHash(s.slice(i));
}

function store(): Storage | null {
  try {
    return typeof window === 'undefined' ? null : window.sessionStorage;
  } catch {
    return null; // storage disabled
  }
}

export function savePendingInvite(token: string) {
  store()?.setItem(KEY, token);
}

export function pendingInvite(): string | null {
  return store()?.getItem(KEY) ?? null;
}

export function clearPendingInvite() {
  store()?.removeItem(KEY);
}
