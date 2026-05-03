import { PROFILE_PATH } from '@/services/profile/constants';
import { parseProfileUserPayload } from '@/services/profile/parsers';
import type {
  ProfileUser,
  UpdateProfileAvatarInput,
  UpdateProfileNameInput,
  UpdateProfileRoleInput,
} from '@/services/profile/types';
import { inferImageName, inferImageType } from '@/utils/avatar-image';

import { baseApi } from './base-api';

function parseDownloadUrl(payload: unknown): string {
  const root = payload && typeof payload === 'object' ? (payload as Record<string, unknown>) : {};
  const attached =
    root.attached && typeof root.attached === 'object'
      ? (root.attached as Record<string, unknown>)
      : root;

  return (
    (typeof attached.download_url === 'string' ? attached.download_url : '') ||
    (typeof attached.downloadUrl === 'string' ? attached.downloadUrl : '') ||
    (typeof attached.url === 'string' ? attached.url : '')
  );
}

function buildAvatarFormData(input: UpdateProfileAvatarInput): FormData {
  const body = new FormData();
  body.append('image', {
    uri: input.uri,
    name: inferImageName(input),
    type: inferImageType(input),
  } as unknown as Blob);
  return body;
}

export const profileApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    getProfile: build.query<ProfileUser, string>({
      query: (userId) => ({
        url: `${PROFILE_PATH}/${userId}`,
        method: 'GET',
      }),
      transformResponse: (payload: unknown) => parseProfileUserPayload(payload),
    }),
    getAvatarDownloadUrl: build.query<string, string>({
      query: (userId) => ({
        url: `${PROFILE_PATH}/${userId}/avatar/url`,
        method: 'GET',
      }),
      transformResponse: (payload: unknown) => parseDownloadUrl(payload),
    }),
    updateName: build.mutation<void, { userId: string } & UpdateProfileNameInput>({
      query: ({ userId, ...body }) => ({
        url: `${PROFILE_PATH}/${userId}/name`,
        method: 'PATCH',
        body,
      }),
      transformResponse: () => undefined,
    }),
    updateAvatar: build.mutation<void, { userId: string } & UpdateProfileAvatarInput>({
      query: ({ userId, ...image }) => ({
        url: `${PROFILE_PATH}/${userId}/avatar`,
        method: 'PATCH',
        body: buildAvatarFormData(image),
      }),
      transformResponse: () => undefined,
    }),
    updateRole: build.mutation<void, { userId: string } & UpdateProfileRoleInput>({
      query: ({ userId, ...body }) => ({
        url: `${PROFILE_PATH}/${userId}/role`,
        method: 'PATCH',
        body,
      }),
      transformResponse: () => undefined,
    }),
  }),
});
