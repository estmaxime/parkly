import type { ProfileUser } from './types';

export const PROFILE_PATH = '/users';

export const MOCK_PROFILE: ProfileUser = {
  id: 'mock-user-1',
  email: 'test@parkly.app',
  firstname: 'Alex',
  lastname: 'Rivera',
  role: 'parking_owner',
  photoId: null,
  avatarUrl: null,
  createdAt: '2023-04-21T08:30:00Z',
};

export const MOCK_DELAY_MS = 700;
