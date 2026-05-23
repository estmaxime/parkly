import {
  buildFallbackProfile,
  getProfileDisplayName,
  getProfileMemberSinceLabel,
  getProfileRoleChipLabel,
} from '@/constants/profile';
import type { AuthUser } from '@/services/auth/types';
import type { ProfileUser } from '@/services/profile';

const authUser = (overrides: Partial<AuthUser> = {}): AuthUser => ({
  id: 'user-1',
  email: 'driver@parkly.app',
  firstname: 'Alex',
  lastname: 'Rivera',
  role: 'normal_user',
  ...overrides,
});

const profile = (overrides: Partial<ProfileUser> = {}): ProfileUser => ({
  id: 'user-1',
  email: 'driver@parkly.app',
  firstname: 'Alex',
  lastname: 'Rivera',
  role: 'normal_user',
  photoId: null,
  avatarUrl: null,
  createdAt: null,
  ...overrides,
});

describe('profile constants', () => {
  it('builds fallback profiles from authenticated users', () => {
    expect(buildFallbackProfile(authUser({ avatarUrl: 'https://cdn.test/avatar.jpg' }))).toEqual({
      id: 'user-1',
      email: 'driver@parkly.app',
      firstname: 'Alex',
      lastname: 'Rivera',
      role: 'normal_user',
      photoId: null,
      avatarUrl: 'https://cdn.test/avatar.jpg',
      createdAt: null,
    });

    expect(buildFallbackProfile(authUser()).avatarUrl).toBeNull();
  });

  it('formats display names with email and anonymous fallbacks', () => {
    expect(getProfileDisplayName(profile())).toBe('Alex Rivera');
    expect(
      getProfileDisplayName(profile({ firstname: '', lastname: '', email: ' driver@parkly.app ' })),
    ).toBe('driver@parkly.app');
    expect(getProfileDisplayName(profile({ firstname: '', lastname: '', email: '   ' }))).toBe(
      'Parkly user',
    );
  });

  it('formats membership and role labels', () => {
    expect(getProfileMemberSinceLabel(null)).toBe('Member since recently');
    expect(getProfileMemberSinceLabel('not-a-date')).toBe('Member since recently');
    expect(getProfileMemberSinceLabel('2024-02-03T10:30:00.000Z')).toBe('Member since 2024');
    expect(getProfileRoleChipLabel(true)).toBe('Owner');
    expect(getProfileRoleChipLabel(false)).toBe('Driver');
  });
});
