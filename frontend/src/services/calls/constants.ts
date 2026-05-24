export const CALL_SIGNALING_WS_PATH = '/api/calls/ws';
export const CALL_ICE_SERVERS_PATH = '/api/calls/ice-servers';

export const CALL_API_URL_MISSING_MESSAGE =
  'Calling is unavailable: EXPO_PUBLIC_API_URL is not configured.';
export const CALL_SOCKET_RECONNECT_DELAY_MS = 2_000;

export const CALL_AUDIO_MEDIA_CONSTRAINTS = {
  audio: true,
  video: false,
} as const;

export const CALL_VIDEO_MEDIA_CONSTRAINTS = {
  audio: false,
  video: {
    facingMode: 'user',
  },
} as const;
