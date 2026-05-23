import { useAppSelector } from '@/store/hooks';

export function useOwnerMode(): { isOwnerMode: boolean; userId: string | null } {
  const user = useAppSelector((state) => state.auth?.user ?? null);
  const isAdmin = user?.role === 'admin';
  const profileModePreferences = useAppSelector(
    (state) => state.auth?.profileModePreferences ?? {},
  );
  const profileModePreference = user ? profileModePreferences[user.id] : undefined;
  const isOwnerMode = user
    ? !isAdmin &&
      (profileModePreference === 'owner' ||
        (user.role === 'parking_owner' && profileModePreference !== 'driver'))
    : false;
  return { isOwnerMode, userId: user?.id ?? null };
}
