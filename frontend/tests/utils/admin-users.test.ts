import type { AdminUser } from '@/services/admin';
import { getDisplayName, getErrorMessage, getRoleLabel } from '@/utils/admin-users';

const makeUser = (overrides: Partial<AdminUser> = {}): AdminUser => ({
  avatarUrl: null,
  email: 'driver@example.com',
  firstname: 'Ada',
  id: 'user-1',
  lastname: 'Lovelace',
  role: 'normal_user',
  ...overrides,
});

describe('admin user helpers', () => {
  it('builds display names and falls back to email when names are blank', () => {
    expect(getDisplayName(makeUser())).toBe('Ada Lovelace');
    expect(getDisplayName(makeUser({ firstname: '', lastname: '' }))).toBe('driver@example.com');
  });

  it('maps backend roles to admin labels', () => {
    expect(getRoleLabel('parking_owner')).toBe('HOST');
    expect(getRoleLabel('admin')).toBe('ADMIN');
    expect(getRoleLabel('normal_user')).toBe('DRIVER');
  });

  it('extracts error messages with a fallback', () => {
    expect(getErrorMessage(new Error('Delete failed'), 'Fallback')).toBe('Delete failed');
    expect(getErrorMessage(new Error(''), 'Fallback')).toBe('Fallback');
    expect(getErrorMessage('bad', 'Fallback')).toBe('Fallback');
  });
});
