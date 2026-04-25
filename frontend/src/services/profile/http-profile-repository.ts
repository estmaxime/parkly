import { assertApiSuccess, unwrapApiData } from '@/services/utils';
import { profileApi } from '@/store/api/profile-api';
import type { AppDispatch } from '@/store/store';

import type {
  ProfileRepository,
  ProfileUser,
  UpdateProfileAvatarInput,
  UpdateProfileNameInput,
} from './types';

export class HttpProfileRepository implements ProfileRepository {
  constructor(private readonly dispatch: AppDispatch) {}

  async getProfile(userId: string): Promise<ProfileUser> {
    const result = await this.dispatch(profileApi.endpoints.getProfile.initiate(userId));

    return unwrapApiData(result, 'Profile fetch failed');
  }

  async updateName(userId: string, input: UpdateProfileNameInput): Promise<ProfileUser> {
    const result = await this.dispatch(
      profileApi.endpoints.updateName.initiate({
        userId,
        ...input,
      }),
    );

    assertApiSuccess(result, 'Profile update failed');

    return this.getProfile(userId);
  }

  async updateAvatar(userId: string, input: UpdateProfileAvatarInput): Promise<ProfileUser> {
    const result = await this.dispatch(
      profileApi.endpoints.updateAvatar.initiate({
        userId,
        ...input,
      }),
    );

    assertApiSuccess(result, 'Avatar update failed');

    return this.getProfile(userId);
  }
}
