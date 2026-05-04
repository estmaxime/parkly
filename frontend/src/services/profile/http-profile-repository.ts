import { assertApiSuccess, unwrapApiData } from '@/services/utils';
import { profileApi } from '@/store/api/profile-api';
import type { AppDispatch } from '@/store/store';

import type {
  ProfileRepository,
  ProfileUser,
  UpdateProfileAvatarInput,
  UpdateProfileNameInput,
  UpdateProfileRoleInput,
} from './types';

export class HttpProfileRepository implements ProfileRepository {
  constructor(private readonly dispatch: AppDispatch) {}

  private upsertCachedProfile(userId: string, profile: ProfileUser): void {
    this.dispatch(profileApi.util.upsertQueryData('getProfile', userId, profile));
  }

  async getProfile(userId: string, forceRefetch = false): Promise<ProfileUser> {
    const result = await this.dispatch(
      profileApi.endpoints.getProfile.initiate(userId, {
        subscribe: false,
        forceRefetch,
      }),
    );

    const profile = unwrapApiData(result, 'Profile fetch failed');

    if (!profile.photoId) {
      return {
        ...profile,
        avatarUrl: null,
      };
    }

    const avatarResult = await this.dispatch(
      profileApi.endpoints.getAvatarDownloadUrl.initiate(userId, {
        subscribe: false,
        forceRefetch,
      }),
    );

    if ('data' in avatarResult && avatarResult.data) {
      return {
        ...profile,
        avatarUrl: `${avatarResult.data}`,
      };
    }

    return {
      ...profile,
      avatarUrl: null,
    };
  }

  async updateName(
    userId: string,
    input: UpdateProfileNameInput,
    currentProfile: ProfileUser,
  ): Promise<ProfileUser> {
    const result = await this.dispatch(
      profileApi.endpoints.updateName.initiate({
        userId,
        ...input,
      }),
    );

    assertApiSuccess(result, 'Profile update failed');

    const updatedProfile = {
      ...currentProfile,
      firstname: input.firstname,
      lastname: input.lastname,
    };
    this.upsertCachedProfile(userId, updatedProfile);

    return updatedProfile;
  }

  async updateAvatar(userId: string, input: UpdateProfileAvatarInput): Promise<ProfileUser> {
    const result = await this.dispatch(
      profileApi.endpoints.updateAvatar.initiate({
        userId,
        ...input,
      }),
    );

    assertApiSuccess(result, 'Avatar update failed');

    const updatedProfile = await this.getProfile(userId, true);
    this.upsertCachedProfile(userId, updatedProfile);

    return updatedProfile;
  }

  async updateRole(
    userId: string,
    input: UpdateProfileRoleInput,
    currentProfile: ProfileUser,
  ): Promise<ProfileUser> {
    const result = await this.dispatch(
      profileApi.endpoints.updateRole.initiate({
        userId,
        ...input,
      }),
    );

    assertApiSuccess(result, 'Role update failed');

    const updatedProfile = { ...currentProfile, role: input.role };
    this.upsertCachedProfile(userId, updatedProfile);

    return updatedProfile;
  }
}
