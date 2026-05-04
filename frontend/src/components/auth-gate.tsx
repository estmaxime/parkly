import { useRouter, useSegments } from 'expo-router';
import { useEffect } from 'react';

import { useAppSelector } from '@/store/hooks';

export function AuthGate() {
  const isHydrated = useAppSelector((s) => s.auth.isHydrated);
  const status = useAppSelector((s) => s.auth.status);
  const user = useAppSelector((s) => s.auth.user);
  const profileModePreferences = useAppSelector((s) => s.auth.profileModePreferences ?? {});
  const segments = useSegments();
  const router = useRouter();

  useEffect(() => {
    if (!isHydrated) return;

    const inAuthGroup = segments[0] === '(auth)';
    const isAuthenticated = status === 'authenticated';

    if (isAuthenticated && inAuthGroup) {
      const isAdmin = user?.role === 'admin';
      const isOwnerMode =
        !!user &&
        !isAdmin &&
        (profileModePreferences[user.id] === 'owner' ||
          (user.role === 'parking_owner' && profileModePreferences[user.id] !== 'driver'));

      if (isAdmin) {
        router.replace('/(tabs)/admin');
      } else if (isOwnerMode) {
        router.replace('/(tabs)/owner-parking-spots');
      } else {
        router.replace('/(tabs)/explore');
      }
    } else if (!isAuthenticated && !inAuthGroup) {
      router.replace('/(auth)/login');
    }
  }, [isHydrated, status, segments, router, user, profileModePreferences]);

  return null;
}
