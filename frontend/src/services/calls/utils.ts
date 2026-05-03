import { asRecord } from '@/services/shared/http';

import type {
  VoiceCallSession,
  VoiceCallSnapshot,
  VoiceCallStatus,
  WebRtcIceServer,
} from './types';

export function cloneCallSession(session: VoiceCallSession | null): VoiceCallSession | null {
  return session ? { ...session } : null;
}

export function cloneCallSnapshot(snapshot: VoiceCallSnapshot): VoiceCallSnapshot {
  return {
    ...snapshot,
    session: cloneCallSession(snapshot.session),
  };
}

export function createInitialCallSnapshot(): VoiceCallSnapshot {
  return {
    session: null,
    signalingState: 'disconnected',
  };
}

export function isTerminalCallStatus(status: VoiceCallStatus) {
  return status === 'ended' || status === 'failed' || status === 'idle';
}

export function getCallErrorMessage(error: unknown, fallback: string) {
  if (error instanceof Error && error.message.trim().length > 0) {
    return error.message;
  }

  if (typeof error === 'string' && error.trim().length > 0) {
    return error;
  }

  return fallback;
}

export function parseIceServers(payload: unknown): WebRtcIceServer[] {
  const record = asRecord(payload);
  const attached = record?.attached;

  if (!Array.isArray(attached)) {
    throw new Error('Call setup failed: ICE server configuration is missing.');
  }

  const iceServers: (WebRtcIceServer | null)[] = attached.map((entry) => {
    const candidate = asRecord(entry);
    if (!candidate) {
      return null;
    }

    const rawUrls = candidate.urls ?? candidate.url;
    const urls =
      typeof rawUrls === 'string'
        ? rawUrls
        : Array.isArray(rawUrls) && rawUrls.every((value) => typeof value === 'string')
          ? rawUrls
          : null;

    if (!urls) {
      return null;
    }

    const username = typeof candidate.username === 'string' ? candidate.username : undefined;
    const credential = typeof candidate.credential === 'string' ? candidate.credential : undefined;

    return {
      credential,
      urls,
      username,
    } satisfies WebRtcIceServer;
  });

  return iceServers.filter((value): value is WebRtcIceServer => value !== null);
}
