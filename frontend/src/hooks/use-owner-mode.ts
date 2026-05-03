import { useAppSelector } from '@/store/hooks';

export function useOwnerMode(): { isOwnerMode: boolean; userId: string | null } {
  const user = useAppSelector((state) => state.auth?.user ?? null);
  const isAdmin = user?.role === 'admin';
  const profileModePreferences = useAppSelector(
    (state) => state.auth?.profileModePreferences ?? {},
  );
  const isOwnerMode = user ? !isAdmin && profileModePreferences[user.id] === 'owner' : false;
  return { isOwnerMode, userId: user?.id ?? null };
}
