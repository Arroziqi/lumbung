import { z } from 'zod';

// Client-side checks mirror CreateCategoryRequest (name 1–100 after collapsing spaces);
// the server stays authoritative. Messages are codes resolved under `ledger.fieldErrors`.
export const categoryNameSchema = z
  .string()
  .transform((s) => s.trim().replace(/\s+/g, ' '))
  .pipe(z.string().min(1, 'required').max(100, 'too_long'));
