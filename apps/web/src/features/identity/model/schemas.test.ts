import { describe, expect, it } from 'vitest';
import { fieldErrors, forgotSchema, loginSchema, profileSchema, registerSchema, resetSchema, tokenFromHash } from './schemas';

describe('registerSchema (AC-001-3)', () => {
  it('accepts valid input and trims', () => {
    const r = registerSchema.safeParse({ full_name: '  Ani ', email: ' ani@mail.com ', password: 'rahasia123' });
    expect(r.success && r.data).toEqual({ full_name: 'Ani', email: 'ani@mail.com', password: 'rahasia123' });
  });
  it('reports one key per field', () => {
    const r = registerSchema.safeParse({ full_name: 'A', email: 'ani', password: '1234567' });
    expect(r.success).toBe(false);
    if (!r.success) expect(fieldErrors(r.error)).toEqual({ full_name: 'too_short', email: 'invalid_format', password: 'too_short' });
  });
  it('requires every field', () => {
    const r = registerSchema.safeParse({ full_name: '', email: '', password: '' });
    if (!r.success) expect(fieldErrors(r.error)).toEqual({ full_name: 'required', email: 'required', password: 'required' });
  });
  it('limits password to 128 characters', () => {
    const r = registerSchema.safeParse({ full_name: 'Ani', email: 'a@b.co', password: 'x'.repeat(129) });
    if (!r.success) expect(fieldErrors(r.error).password).toBe('too_long');
  });
});

describe('loginSchema, forgotSchema', () => {
  it('login only checks presence (no hints about rules)', () => {
    expect(loginSchema.safeParse({ email: 'x', password: 'y' }).success).toBe(true);
    const r = loginSchema.safeParse({ email: ' ', password: '' });
    if (!r.success) expect(fieldErrors(r.error)).toEqual({ email: 'required', password: 'required' });
  });
  it('forgot validates the email format', () => {
    expect(forgotSchema.safeParse({ email: 'ani@mail.com' }).success).toBe(true);
    expect(forgotSchema.safeParse({ email: 'ani' }).success).toBe(false);
  });
});

describe('resetSchema', () => {
  it('requires matching passwords', () => {
    const r = resetSchema.safeParse({ new_password: 'barubaru123', confirm: 'barubaru124' });
    if (!r.success) expect(fieldErrors(r.error)).toEqual({ confirm: 'mismatch' });
    expect(resetSchema.safeParse({ new_password: 'barubaru123', confirm: 'barubaru123' }).success).toBe(true);
  });
});

describe('tokenFromHash (SRS-AUTH-012)', () => {
  it('reads #t=', () => {
    const tok = 'a'.repeat(43);
    expect(tokenFromHash(`#t=${tok}`)).toBe(tok);
    expect(tokenFromHash('')).toBeNull();
    expect(tokenFromHash('#t=short')).toBeNull();
  });
});

describe('profileSchema (SRS-PRF-001)', () => {
  it('trims and accepts 2–150 characters', () => {
    const r = profileSchema.safeParse({ full_name: '  Ani Putri ' });
    expect(r.success && r.data).toEqual({ full_name: 'Ani Putri' });
  });
  it.each([
    ['', 'required'],
    ['A', 'too_short'],
    ['x'.repeat(151), 'too_long'],
  ])('%j → %s', (full_name, code) => {
    const r = profileSchema.safeParse({ full_name });
    expect(r.success).toBe(false);
    if (!r.success) expect(fieldErrors(r.error).full_name).toBe(code);
  });
});
