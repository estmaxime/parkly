import type { AuthUserRole } from '@/services/auth/types';

export const PAGE_LIMIT = 50;
export const SCREEN_BG = '#06280D';
export const DANGER_RED = '#FF1717';
export const DANGER_BG = '#210606';

export type UserFilter = 'all' | 'drivers' | 'owners';
export type DeleteMode = 'userOnly' | 'userWithListings';

export const USER_FILTERS: { key: UserFilter; label: string; role?: AuthUserRole }[] = [
  { key: 'all', label: 'All' },
  { key: 'drivers', label: 'Drivers', role: 'normal_user' },
  { key: 'owners', label: 'Owners', role: 'parking_owner' },
];
