import { z } from 'zod';

// Client-side checks mirror CreateHouseholdRequest; the server stays authoritative
// (SRS-HH-001). Messages are codes resolved under `household.fieldErrors`.

/** Indonesian zones offered in S-04 (prototype); the API accepts any IANA zone. */
export const TIMEZONES = ['Asia/Jakarta', 'Asia/Makassar', 'Asia/Jayapura'] as const;
export const DEFAULT_TIMEZONE = TIMEZONES[0];

export const createHouseholdSchema = z.object({
  name: z
    .string()
    .transform((s) => s.trim().replace(/\s+/g, ' '))
    .pipe(z.string().min(1, 'required').min(2, 'too_short').max(150, 'too_long')),
  timezone: z.enum(TIMEZONES, { error: 'invalid_timezone' }),
});

export type CreateHouseholdInput = z.input<typeof createHouseholdSchema>;

/** Route of a household's home screen (UX spec §2: /h/{householdId}). */
export function householdHome(id: string) {
  return `/h/${id}/overview`;
}
