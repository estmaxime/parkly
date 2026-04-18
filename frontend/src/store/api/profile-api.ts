import { PROFILE_PATH } from '@/services/profile/constants';
import { parseProfileUserPayload } from '@/services/profile/parsers';
import type { ProfileUser, UpdateProfileNameInput } from '@/services/profile/types';

import { baseApi } from './base-api';

export const profileApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    getProfile: build.mutation<ProfileUser, string>({
      query: (userId) => ({
        url: `${PROFILE_PATH}/${userId}`,
        method: 'GET',
      }),
      transformResponse: (payload: unknown) => parseProfileUserPayload(payload),
    }),
    updateName: build.mutation<void, { userId: string } & UpdateProfileNameInput>({
      query: ({ userId, ...body }) => ({
        url: `${PROFILE_PATH}/${userId}/name`,
        method: 'PATCH',
        body,
      }),
      transformResponse: () => undefined,
    }),
  }),
});
