import { useRouter, useSegments } from 'expo-router';
import { useEffect } from 'react';

import { useAppSelector } from '@/store/hooks';

export function AuthGate() {
  const isHydrated = useAppSelector((s) => s.auth.isHydrated);
  const status = useAppSelector((s) => s.auth.status);
  const segments = useSegments();
  const router = useRouter();

  useEffect(() => {
    if (!isHydrated) return;

    const inAuthGroup = segments[0] === '(auth)';
    const isAuthenticated = status === 'authenticated';

    if (isAuthenticated && inAuthGroup) {
      router.replace('/(tabs)');
    } else if (!isAuthenticated && !inAuthGroup) {
      router.replace('/(auth)/login');
    }
  }, [isHydrated, status, segments, router]);

  return null;
}
