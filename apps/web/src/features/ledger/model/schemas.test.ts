import { describe, expect, it } from 'vitest';
import { categoryNameSchema } from './schemas';

describe('categoryNameSchema (SRS-CAT-002)', () => {
  it('collapses spaces and checks 1–100 characters', () => {
    expect(categoryNameSchema.parse('  Jajan   Anak ')).toBe('Jajan Anak');
    expect(categoryNameSchema.safeParse('   ').error?.issues[0]?.message).toBe('required');
    expect(categoryNameSchema.safeParse('x'.repeat(101)).error?.issues[0]?.message).toBe('too_long');
    expect(categoryNameSchema.safeParse('x'.repeat(100)).success).toBe(true);
  });
});
