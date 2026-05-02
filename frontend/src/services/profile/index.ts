import { createRepositoryAccessor, withReportedServiceError } from '@/services/utils';

import { HttpProfileRepository } from './http-profile-repository';
import { MockProfileRepository } from './mock-profile-repository';
import type {
  ProfileRepository,
  ProfileUser,
  UpdateProfileAvatarInput,
  UpdateProfileNameInput,
  UpdateProfileRoleInput,
} from './types';

export type {
  ProfileRepository,
  ProfileRole,
  ProfileUser,
  UpdateProfileAvatarInput,
  UpdateProfileNameInput,
  UpdateProfileRoleInput,
} from './types';

const repositoryAccessor = createRepositoryAccessor<ProfileRepository>({
  createHttp: (dispatch) => new HttpProfileRepository(dispatch),
  createMock: () => new MockProfileRepository(),
});

export function getProfileRepository(): ProfileRepository {
  return repositoryAccessor.get();
}

export async function getUserProfile(userId: string): Promise<ProfileUser> {
  return withReportedServiceError('profile/getUserProfile', () =>
    getProfileRepository().getProfile(userId),
  );
}

export async function updateUserProfileName(
  userId: string,
  input: UpdateProfileNameInput,
  currentProfile: ProfileUser,
): Promise<ProfileUser> {
  return withReportedServiceError('profile/updateUserProfileName', () =>
    getProfileRepository().updateName(userId, input, currentProfile),
  );
}

export async function updateUserProfileAvatar(
  userId: string,
  input: UpdateProfileAvatarInput,
): Promise<ProfileUser> {
  return withReportedServiceError('profile/updateUserProfileAvatar', () =>
    getProfileRepository().updateAvatar(userId, input),
  );
}

export async function updateUserProfileRole(
  userId: string,
  input: UpdateProfileRoleInput,
  currentProfile: ProfileUser,
): Promise<ProfileUser> {
  return withReportedServiceError('profile/updateUserProfileRole', () =>
    getProfileRepository().updateRole(userId, input, currentProfile),
  );
}

/** For testing — allows injecting a fresh repository instance. */
export function _resetProfileRepository(): void {
  repositoryAccessor.reset();
}
