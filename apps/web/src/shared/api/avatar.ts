'use client';

import { useQuery, useQueryClient, type QueryClient } from '@tanstack/react-query';
import { authFetch } from './session';

// One object URL per photo version, shared by every <Avatar> that shows it (header,
// members, Profil, "Dicatat oleh"). It is revoked only when React Query drops the cached
// photo, never when one component unmounts: revoking per component broke the other
// copies, and in development StrictMode's mount → unmount → mount revoked a URL that was
// still on screen (M6 audit: broken photo on the transaction detail).
const watched = new WeakSet<QueryClient>();

function revokeOnRemoval(client: QueryClient) {
  if (watched.has(client)) return;
  watched.add(client);
  client.getQueryCache().subscribe((event) => {
    if (event.type !== 'removed' || event.query.queryKey[0] !== 'avatar') return;
    const url = event.query.state.data;
    if (typeof url === 'string') URL.revokeObjectURL(url);
  });
}

/**
 * Object URL of a profile photo (`avatar_url`, ADR-0016), or null while loading, without
 * a photo, or when the photo is not readable (404). The endpoint needs the access token,
 * so an <img src> cannot load it directly. `?v=<etag>` makes each version its own query.
 */
export function useAvatarImage(url?: string | null): string | null {
  const client = useQueryClient();
  revokeOnRemoval(client);
  const q = useQuery({
    queryKey: ['avatar', url],
    enabled: Boolean(url),
    staleTime: Infinity,
    retry: false,
    queryFn: async () => {
      const res = await authFetch(new Request(url as string));
      if (!res.ok) throw new Error(`avatar ${res.status}`);
      return URL.createObjectURL(await res.blob());
    },
  });
  return q.data ?? null;
}
