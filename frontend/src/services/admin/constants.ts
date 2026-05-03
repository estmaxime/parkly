import type { AdminUser } from './types';

export const MOCK_DELAY_MS = 800;

export const MOCK_ADMIN_USERS_COUNT = 1240;

export const MOCK_ADMIN_PARKING_COUNT = 3510;

export const ADMIN_USER_DELETE_UNAVAILABLE_MESSAGE =
  'This admin action is not available yet. The server currently only allows users to delete their own account.';

export const MOCK_ADMIN_USERS: AdminUser[] = [
  {
    avatarUrl: null,
    email: 'alice@example.com',
    firstname: 'Alice',
    id: 'user-alice',
    lastname: 'Johnson',
    role: 'normal_user',
  },
  {
    avatarUrl: null,
    email: 'bob.parking@test.co',
    firstname: 'Bob',
    id: 'user-bob',
    lastname: 'Smith',
    role: 'parking_owner',
  },
  {
    avatarUrl: null,
    email: 'charlie.davis@web.net',
    firstname: 'Charlie',
    id: 'user-charlie',
    lastname: 'Davis',
    role: 'normal_user',
  },
  {
    avatarUrl: null,
    email: 'dana.driver@site.org',
    firstname: 'Dana',
    id: 'user-dana',
    lastname: 'Lee',
    role: 'normal_user',
  },
  {
    avatarUrl: null,
    email: 'ethan.hunt@mission.com',
    firstname: 'Ethan',
    id: 'user-ethan',
    lastname: 'Hunt',
    role: 'parking_owner',
  },
  {
    avatarUrl: null,
    email: 'fiona.g@example.net',
    firstname: 'Fiona',
    id: 'user-fiona',
    lastname: 'Gallagher',
    role: 'parking_owner',
  },
];
