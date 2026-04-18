import { config } from '@/config/env';
import { reportError } from '@/services/firebase/utils';

import { HttpProfileRepository } from './http-profile-repository';
import { MockProfileRepository } from './mock-profile-repository';
import type { ProfileRepository, ProfileUser, UpdateProfileNameInput } from './types';

export type { ProfileRepository, ProfileRole, ProfileUser, UpdateProfileNameInput } from './types';

let _repository: ProfileRepository | null = null;

export function getProfileRepository(): ProfileRepository {
  if (_repository) {
    return _repository;
  }

  if (config.EXPO_PUBLIC_API_MODE === 'http') {
    // Lazy require breaks the store -> services -> store circular module reference.
    // By the time any feature calls getProfileRepository(), the store is already initialised.
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    const { store } = require('@/store/store') as typeof import('@/store/store');
    _repository = new HttpProfileRepository(store.dispatch);
    return _repository;
  }

  _repository = new MockProfileRepository();
  return _repository;
}

export async function getUserProfile(userId: string): Promise<ProfileUser> {
  try {
    return await getProfileRepository().getProfile(userId);
  } catch (error) {
    reportError(error, 'profile/getUserProfile');
    throw error;
  }
}

export async function updateUserProfileName(
  userId: string,
  input: UpdateProfileNameInput,
): Promise<ProfileUser> {
  try {
    return await getProfileRepository().updateName(userId, input);
  } catch (error) {
    reportError(error, 'profile/updateUserProfileName');
    throw error;
  }
}

/** For testing — allows injecting a fresh repository instance. */
export function _resetProfileRepository(): void {
  _repository = null;
}
