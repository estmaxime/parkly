import { profileApi } from '@/store/api/profile-api';
import type { AppDispatch } from '@/store/store';

import type { ProfileRepository, ProfileUser, UpdateProfileNameInput } from './types';

function extractMessage(error: unknown, fallback: string): string {
  if (error && typeof error === 'object' && 'data' in error) {
    const data = (error as { data: unknown }).data;
    if (data && typeof data === 'object' && 'message' in data) {
      return String((data as { message: unknown }).message) || fallback;
    }
  }

  return fallback;
}

export class HttpProfileRepository implements ProfileRepository {
  constructor(private readonly dispatch: AppDispatch) {}

  async getProfile(userId: string): Promise<ProfileUser> {
    const result = await this.dispatch(profileApi.endpoints.getProfile.initiate(userId));

    if ('error' in result) {
      throw new Error(extractMessage(result.error, 'Profile fetch failed'));
    }

    return result.data;
  }

  async updateName(userId: string, input: UpdateProfileNameInput): Promise<ProfileUser> {
    const result = await this.dispatch(
      profileApi.endpoints.updateName.initiate({
        userId,
        ...input,
      }),
    );

    if ('error' in result) {
      throw new Error(extractMessage(result.error, 'Profile update failed'));
    }

    return this.getProfile(userId);
  }
}
