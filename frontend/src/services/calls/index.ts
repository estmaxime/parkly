import { buildApiUrl, buildWebSocketUrl } from '@/services/shared/http';

import {
  CALL_API_URL_MISSING_MESSAGE,
  CALL_ICE_SERVERS_PATH,
  CALL_SIGNALING_WS_PATH,
} from './constants';
import { HttpCallService } from './http-call-service';

export { CALL_ICE_SERVERS_PATH, CALL_SIGNALING_WS_PATH } from './constants';
export {
  type CallAnsweredSignalData,
  type CallEndedSignalData,
  type CallErrorSignalData,
  type CallRejectedSignalData,
  type CallRenegotiateAnswerSignalData,
  type CallRenegotiateOfferSignalData,
  type CallRingingSignalData,
  type IceCandidateSignalData,
  type IncomingCallSignalData,
  type StartOutgoingVoiceCallInput,
  type VoiceCallCameraFacing,
  type VoiceCallClientSignal,
  type VoiceCallDirection,
  type VoiceCallIceServersResponse,
  type VoiceCallServerSignal,
  type VoiceCallService,
  type VoiceCallServiceListener,
  type VoiceCallSession,
  type VoiceCallSignalingState,
  type VoiceCallSnapshot,
  type VoiceCallStatus,
  type WebRtcIceCandidatePayload,
  type WebRtcIceServer,
} from './types';

let service: HttpCallService | null = null;

export function buildCallSignalingUrl(accessToken: string) {
  return buildWebSocketUrl(CALL_SIGNALING_WS_PATH, accessToken, CALL_API_URL_MISSING_MESSAGE);
}

export function buildIceServersUrl() {
  return buildApiUrl(CALL_ICE_SERVERS_PATH, CALL_API_URL_MISSING_MESSAGE);
}

export function getCallService() {
  if (!service) {
    // Lazy require breaks the store → services → store circular module reference.
    // By the time any call screen asks for the service, the store is already initialised.
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    const { store } = require('@/store/store') as typeof import('@/store/store');
    service = new HttpCallService(store.getState);
  }

  return service;
}

export function resetCallService() {
  service?.dispose();
  service = null;
}
