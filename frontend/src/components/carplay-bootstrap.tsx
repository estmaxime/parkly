import { useEffect } from 'react';

import { CarPlayController, isCarPlayAvailable } from '@/services/carplay';
import { createReduxAuthGate } from '@/services/carplay/auth-gate';
import { store } from '@/store/store';

const APP_SCHEME = 'com.dimondev.parkly';
const SUPPORT_PHONE = process.env.EXPO_PUBLIC_SUPPORT_PHONE ?? null;

/**
 * Drives the native CarPlay scene from inside the React tree. Renders nothing.
 *
 * Mount it once near the root, after the Redux store is provided — the
 * controller depends on parking services and on auth state read from the store.
 */
export function CarPlayBootstrap(): null {
  useEffect(() => {
    if (!isCarPlayAvailable()) return;

    const controller = new CarPlayController(
      {
        appScheme: APP_SCHEME,
        supportPhoneNumber: SUPPORT_PHONE,
      },
      createReduxAuthGate(store),
    );

    controller.start();
    return () => controller.stop();
  }, []);

  return null;
}
