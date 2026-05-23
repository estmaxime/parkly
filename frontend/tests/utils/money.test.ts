import { sanitizeMoneyInput } from '@/utils/money';

describe('sanitizeMoneyInput', () => {
  it('keeps at most two decimal places', () => {
    expect(sanitizeMoneyInput('12.345')).toBe('12.34');
    expect(sanitizeMoneyInput('12,345')).toBe('12.34');
  });

  it('preserves editable partial money values', () => {
    expect(sanitizeMoneyInput('')).toBe('');
    expect(sanitizeMoneyInput('12')).toBe('12');
    expect(sanitizeMoneyInput('12.')).toBe('12.');
    expect(sanitizeMoneyInput('.5')).toBe('.5');
  });

  it('removes unsupported characters from pasted values', () => {
    expect(sanitizeMoneyInput('$1a2.3b4c5')).toBe('12.34');
  });
});
