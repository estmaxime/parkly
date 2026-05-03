import type { AuthUser } from '@/services/auth/types';
import type { ProfileUser } from '@/services/profile';

export function buildFallbackProfile(user: AuthUser): ProfileUser {
  return {
    id: user.id,
    email: user.email,
    firstname: user.firstname,
    lastname: user.lastname,
    role: user.role,
    photoId: null,
    avatarUrl: user.avatarUrl ?? null,
    createdAt: null,
  };
}

export function getProfileDisplayName(profile: ProfileUser): string {
  const fullName = `${profile.firstname} ${profile.lastname}`.trim();

  if (fullName) {
    return fullName;
  }

  return profile.email.trim() || 'Parkly user';
}

export function getProfileMemberSinceLabel(createdAt: string | null): string {
  if (!createdAt) {
    return 'Member since recently';
  }

  const parsed = new Date(createdAt);

  if (Number.isNaN(parsed.getTime())) {
    return 'Member since recently';
  }

  return `Member since ${parsed.getFullYear()}`;
}

export function getProfileRoleChipLabel(isOwnerModeEnabled: boolean): string {
  return isOwnerModeEnabled ? 'Owner' : 'Driver';
}
