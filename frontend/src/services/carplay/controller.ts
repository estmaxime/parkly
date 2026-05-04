import * as Location from 'expo-location';
import { type EmitterSubscription, Linking } from 'react-native';

import { searchParkingSpots } from '@/services/parking';
import { logger } from '@/utils/logger';

import type { AuthGate } from './auth-gate';
import type { CarPlaySelectEvent } from './native-bridge';
import {
  addListener,
  getInitialState,
  isCarPlayAvailable,
  setNearbyParking,
  setStatus,
  setSupportPhone,
  setUserLocation,
} from './native-bridge';
import { buildCarPlayPayloads } from './transformers';

interface CarPlayControllerOptions {
  /** Optional support phone surfaced as a "Call support" action. */
  supportPhoneNumber?: string | null;
  /** Deep-link scheme for opening the spot inside the phone app. */
  appScheme: string;
}

interface AuthSnapshot {
  isHydrated: boolean;
  hasToken: boolean;
}

/**
 * Coordinates between native CarPlay (templates, scene lifecycle) and the
 * existing Parkly JS services (location, parking search). Lives as a single
 * long-lived instance for the lifetime of the JS bridge — re-entry on JS
 * reload is fine because the native singleton retains the last data.
 *
 * Refresh is gated on auth: parking endpoints require a Bearer token, so
 * firing the request before redux-persist hydrates (or before the user has
 * signed in) just produces a generic "Parking fetch failed" error. Instead
 * we surface a `'noAuth'` template until the slice gains a token, then
 * automatically refresh.
 */
export class CarPlayController {
  private subscriptions: EmitterSubscription[] = [];
  private unsubscribeFromAuth: (() => void) | null = null;
  private started = false;
  private isConnected = false;
  private isFetching = false;

  constructor(
    private readonly options: CarPlayControllerOptions,
    private readonly authGate: AuthGate,
  ) {}

  start(): void {
    if (this.started) return;
    if (!isCarPlayAvailable()) return;

    this.started = true;
    setSupportPhone(this.options.supportPhoneNumber ?? null);

    this.subscriptions = [
      addListener('CarPlayDidConnect', () => {
        this.isConnected = true;
        void this.refresh();
      }),
      addListener('CarPlayDidDisconnect', () => {
        this.isConnected = false;
      }),
      addListener('CarPlayRequestRefresh', () => void this.refresh()),
      addListener('CarPlaySelectParking', (event) =>
        this.handleSelect(event as CarPlaySelectEvent),
      ),
      addListener('CarPlayCallSupport', () => this.handleCallSupport()),
    ].filter((sub): sub is EmitterSubscription => sub != null);

    this.unsubscribeFromAuth = this.authGate.subscribe((snapshot) => {
      this.handleAuthChange(snapshot);
    });

    void getInitialState().then((state) => {
      this.isConnected = state.isConnected;
      if (state.isConnected) {
        void this.refresh();
      }
    });
  }

  stop(): void {
    this.subscriptions.forEach((sub) => sub.remove());
    this.subscriptions = [];
    this.unsubscribeFromAuth?.();
    this.unsubscribeFromAuth = null;
    this.isConnected = false;
    this.started = false;
  }

  private handleAuthChange(snapshot: AuthSnapshot): void {
    if (!this.isConnected) {
      return;
    }

    // Sign-in / persisted-token-hydrated → refresh CarPlay so the user sees
    // their nearby parking instead of the "Sign in on Parkly" message.
    if (snapshot.isHydrated && snapshot.hasToken) {
      void this.refresh();
      return;
    }

    // Hydration finished but the user is signed out — clear any stale data.
    if (snapshot.isHydrated && !snapshot.hasToken) {
      setNearbyParking([]);
      setStatus('noAuth');
    }
  }

  private async refresh(): Promise<void> {
    if (!this.isConnected) return;
    if (this.isFetching) return;
    this.isFetching = true;

    try {
      const auth = this.authGate.read();
      if (!auth.isHydrated) {
        // Wait for the auth slice to rehydrate before we touch the API.
        // The store subscription will fire `refresh()` again once it does.
        setStatus('loading');
        return;
      }

      if (!auth.hasToken) {
        setStatus('noAuth');
        setNearbyParking([]);
        return;
      }

      setStatus('loading');

      const hasLocationPermission = await ensureForegroundLocationPermission();
      if (!hasLocationPermission) {
        setStatus('noPermission');
        setNearbyParking([]);
        return;
      }

      const position = await Location.getCurrentPositionAsync({
        accuracy: Location.Accuracy.Balanced,
      });

      const coordinate = {
        latitude: position.coords.latitude,
        longitude: position.coords.longitude,
      };
      setUserLocation(coordinate);

      const spots = await searchParkingSpots(coordinate);
      const payloads = buildCarPlayPayloads(spots, coordinate);

      setNearbyParking(payloads);
      setStatus(payloads.length === 0 ? 'empty' : 'ready');
    } catch (error) {
      logger.error('[carplay] refresh failed', toLoggable(error));
      setStatus('networkError');
    } finally {
      this.isFetching = false;
    }
  }

  private handleSelect(event: CarPlaySelectEvent): void {
    if (!event?.id) return;

    const url = `${this.options.appScheme}://parking/${encodeURIComponent(event.id)}`;
    Linking.openURL(url).catch((error) => {
      logger.warn('[carplay] failed to open deep link', error);
    });
  }

  private handleCallSupport(): void {
    const phone = this.options.supportPhoneNumber;
    if (!phone) return;

    Linking.openURL(`telprompt:${phone}`).catch((error) => {
      logger.warn('[carplay] failed to open support phone url', error);
    });
  }
}

async function ensureForegroundLocationPermission(): Promise<boolean> {
  try {
    const permission = await Location.getForegroundPermissionsAsync();
    if (permission.status === 'granted') {
      return true;
    }

    if (permission.status === 'undetermined' || permission.canAskAgain) {
      const requestedPermission = await Location.requestForegroundPermissionsAsync();
      return requestedPermission.status === 'granted';
    }

    return false;
  } catch {
    return false;
  }
}

function toLoggable(error: unknown): string {
  if (error instanceof Error) {
    return error.message;
  }

  if (typeof error === 'string') {
    return error;
  }

  try {
    return JSON.stringify(error);
  } catch {
    return String(error);
  }
}
