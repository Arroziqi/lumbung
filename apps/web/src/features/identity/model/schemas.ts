import { z } from 'zod';

// Client-side checks mirror the contract (RegisterRequest etc.); the server stays
// authoritative. Messages are i18n keys under `auth.fields`.
const email = z.string().trim().min(1, 'required').max(254, 'too_long').pipe(z.email('invalid_format'));
const newPassword = z.string().min(1, 'required').min(8, 'too_short').max(128, 'too_long');

export const loginSchema = z.object({
  email: z.string().trim().min(1, 'required'),
  password: z.string().min(1, 'required'),
});

export const registerSchema = z.object({
  full_name: z.string().trim().min(1, 'required').min(2, 'too_short').max(150, 'too_long'),
  email,
  password: newPassword,
});

export const forgotSchema = z.object({ email });

/** S-16 Profil (SRS-PRF-001): name only; email cannot change in MVP 1. */
export const profileSchema = z.object({
  full_name: z.string().trim().min(1, 'required').min(2, 'too_short').max(150, 'too_long'),
});

export const resetSchema = z
  .object({ new_password: newPassword, confirm: z.string().min(1, 'required') })
  .refine((v) => v.new_password === v.confirm, { path: ['confirm'], message: 'mismatch' });

export type LoginInput = z.infer<typeof loginSchema>;
export type RegisterInput = z.infer<typeof registerSchema>;
export type ForgotInput = z.infer<typeof forgotSchema>;
export type ProfileInput = z.infer<typeof profileSchema>;
export type ResetInput = z.infer<typeof resetSchema>;

/** Field → message key, from a failed safeParse (first issue per field). */
export function fieldErrors(error: z.ZodError): Record<string, string> {
  const out: Record<string, string> = {};
  for (const issue of error.issues) {
    const key = String(issue.path[0] ?? 'form');
    out[key] ??= issue.message;
  }
  return out;
}

/** Reads the reset token from `#t=<token>` (SRS-AUTH-012: token only in the fragment). */
export function tokenFromHash(hash: string): string | null {
  const t = new URLSearchParams(hash.replace(/^#/, '')).get('t');
  return t && t.length >= 20 ? t : null;
}
