import { MOCK_DELAY_MS, MOCK_PROFILE } from './constants';
import type {
  ProfileRepository,
  ProfileUser,
  UpdateProfileAvatarInput,
  UpdateProfileNameInput,
  UpdateProfileRoleInput,
} from './types';

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

function cloneProfile(profile: ProfileUser): ProfileUser {
  return {
    ...profile,
  };
}

function normalizeNameField(value: string, label: string): string {
  const normalized = value.trim();

  if (normalized.length < 2) {
    throw new Error(`${label} must be at least 2 characters`);
  }

  return normalized;
}

export class MockProfileRepository implements ProfileRepository {
  private profile: ProfileUser = cloneProfile(MOCK_PROFILE);

  async getProfile(userId: string): Promise<ProfileUser> {
    await delay(MOCK_DELAY_MS);

    if (this.profile.id !== userId) {
      return {
        ...this.profile,
        id: userId,
      };
    }

    return cloneProfile(this.profile);
  }

  async updateName(
    userId: string,
    input: UpdateProfileNameInput,
    _currentProfile: ProfileUser,
  ): Promise<ProfileUser> {
    await delay(MOCK_DELAY_MS);

    this.profile = {
      ...this.profile,
      id: userId,
      firstname: normalizeNameField(input.firstname, 'First name'),
      lastname: normalizeNameField(input.lastname, 'Last name'),
    };

    return cloneProfile(this.profile);
  }

  async updateAvatar(userId: string, input: UpdateProfileAvatarInput): Promise<ProfileUser> {
    await delay(MOCK_DELAY_MS);

    if (!input.uri.trim()) {
      throw new Error('Avatar image is required');
    }

    this.profile = {
      ...this.profile,
      id: userId,
      avatarUrl: input.uri,
    };

    return cloneProfile(this.profile);
  }

  async updateRole(
    userId: string,
    input: UpdateProfileRoleInput,
    _currentProfile: ProfileUser,
  ): Promise<ProfileUser> {
    await delay(MOCK_DELAY_MS);

    this.profile = {
      ...this.profile,
      id: userId,
      role: input.role,
    };

    return cloneProfile(this.profile);
  }
}
