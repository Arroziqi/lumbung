'use client';

import { useQuery } from '@tanstack/react-query';
import { useEffect, useMemo } from 'react';
import { authFetch } from './session';

/**
 * Object URL of a profile photo (`avatar_url`, ADR-0016), or null while loading, without
 * a photo, or when the photo is not readable (404). The endpoint needs the access token,
 * so an <img src> cannot load it directly. `?v=<etag>` makes each version its own query.
 */
export function useAvatarImage(url?: string | null): string | null {
  const q = useQuery({
    queryKey: ['avatar', url],
    enabled: Boolean(url),
    staleTime: Infinity,
    retry: false,
    queryFn: async () => {
      const res = await authFetch(new Request(url as string));
      if (!res.ok) throw new Error(`avatar ${res.status}`);
      return res.blob();
    },
  });
  const src = useMemo(() => (q.data ? URL.createObjectURL(q.data) : null), [q.data]);
  useEffect(() => () => {
    if (src) URL.revokeObjectURL(src);
  }, [src]);
  return src;
}
