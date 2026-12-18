import {
  type EmitterSubscription,
  NativeEventEmitter,
  NativeModules,
  Platform,
} from 'react-native';

import { logger } from '@/utils/logger';

import type {
  CarPlayCoordinate,
  CarPlayInitialState,
  CarPlayParkingPayload,
  CarPlayStatus,
} from './types';

interface CarPlayBridgeModule {
  setNearbyParking(spots: CarPlayParkingPayload[]): void;
  setUserLocation(payload: CarPlayCoordinate): void;
  setStatus(status: CarPlayStatus, message: string | null): void;
  setSupportPhone(phone: string | null): void;
  getInitialState(): Promise<CarPlayInitialState>;
}

export type CarPlayEventName =
  | 'CarPlayDidConnect'
  | 'CarPlayDidDisconnect'
  | 'CarPlayRequestRefresh'
  | 'CarPlaySelectParking'
  | 'CarPlayCallSupport';

export interface CarPlaySelectEvent {
  id: string;
}

const NATIVE_MODULE_NAME = 'CarPlayBridge';

function getNativeModule(): CarPlayBridgeModule | null {
  if (Platform.OS !== 'ios') {
    return null;
  }

  const module = NativeModules[NATIVE_MODULE_NAME] as CarPlayBridgeModule | undefined;

  if (!module) {
    // Native side is missing (e.g. CarPlay entitlement not provisioned, or app
    // running in an Expo Go-style host without the CarPlay native module
    // compiled in). Fall through to no-op so the app still boots.
    return null;
  }

  return module;
}

let cachedEmitter: NativeEventEmitter | null = null;
let warnedAboutMissingModule = false;

function getEmitter(): NativeEventEmitter | null {
  const module = getNativeModule();
  if (!module) {
    if (!warnedAboutMissingModule && Platform.OS === 'ios') {
      warnedAboutMissingModule = true;
      logger.info('[carplay] native module not available — CarPlay disabled');
    }
    return null;
  }

  if (!cachedEmitter) {
    cachedEmitter = new NativeEventEmitter(NativeModules[NATIVE_MODULE_NAME]);
  }

  return cachedEmitter;
}

export function isCarPlayAvailable(): boolean {
  return getNativeModule() != null;
}

export function setNearbyParking(spots: CarPlayParkingPayload[]): void {
  getNativeModule()?.setNearbyParking(spots);
}

export function setUserLocation(coordinate: CarPlayCoordinate): void {
  getNativeModule()?.setUserLocation(coordinate);
}

export function setStatus(status: CarPlayStatus, message?: string): void {
  getNativeModule()?.setStatus(status, message ?? null);
}

export function setSupportPhone(phone: string | null): void {
  getNativeModule()?.setSupportPhone(phone);
}

export async function getInitialState(): Promise<CarPlayInitialState> {
  const module = getNativeModule();
  if (!module) {
    return { isConnected: false };
  }

  return module.getInitialState();
}

type Listener = (...args: unknown[]) => void;

export function addListener(
  event: CarPlayEventName,
  listener: Listener,
): EmitterSubscription | null {
  return getEmitter()?.addListener(event, listener) ?? null;
}
