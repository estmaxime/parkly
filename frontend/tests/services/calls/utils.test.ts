import type { VoiceCallSession } from '@/services/calls/types';
import {
  cloneCallSession,
  cloneCallSnapshot,
  createInitialCallSnapshot,
  getCallErrorMessage,
  isTerminalCallStatus,
  parseIceServers,
} from '@/services/calls/utils';

const session: VoiceCallSession = {
  audioOnly: true,
  cameraFacing: 'front',
  conversationId: 'conversation-1',
  createdAt: '2026-05-03T10:00:00.000Z',
  direction: 'outgoing',
  id: 'call-1',
  isLocalVideoEnabled: false,
  isMuted: false,
  isRemoteVideoEnabled: false,
  isSpeakerOn: false,
  isVideoNegotiating: false,
  participantId: 'user-2',
  participantName: 'Sarah M.',
  status: 'dialing',
};

describe('call utils', () => {
  it('clones call snapshots and sessions', () => {
    expect(createInitialCallSnapshot()).toEqual({
      session: null,
      signalingState: 'disconnected',
    });
    expect(cloneCallSession(null)).toBeNull();

    const clonedSession = cloneCallSession(session);
    expect(clonedSession).toEqual(session);
    expect(clonedSession).not.toBe(session);

    const snapshot = { session, signalingState: 'connected' as const };
    const clonedSnapshot = cloneCallSnapshot(snapshot);
    expect(clonedSnapshot).toEqual(snapshot);
    expect(clonedSnapshot.session).not.toBe(session);
  });

  it('identifies terminal statuses and extracts error messages', () => {
    expect(isTerminalCallStatus('ended')).toBe(true);
    expect(isTerminalCallStatus('failed')).toBe(true);
    expect(isTerminalCallStatus('idle')).toBe(true);
    expect(isTerminalCallStatus('connected')).toBe(false);

    expect(getCallErrorMessage(new Error('Native error'), 'Fallback')).toBe('Native error');
    expect(getCallErrorMessage(new Error('   '), 'Fallback')).toBe('Fallback');
    expect(getCallErrorMessage('String error', 'Fallback')).toBe('String error');
    expect(getCallErrorMessage('   ', 'Fallback')).toBe('Fallback');
    expect(getCallErrorMessage(null, 'Fallback')).toBe('Fallback');
  });

  it('parses valid ICE servers and drops malformed entries', () => {
    expect(
      parseIceServers({
        attached: [
          { urls: 'stun:one', username: 'user', credential: 'pass' },
          { url: ['turn:one', 'turn:two'] },
          { urls: ['turn:one', 1] },
          null,
        ],
      }),
    ).toEqual([
      { urls: 'stun:one', username: 'user', credential: 'pass' },
      { urls: ['turn:one', 'turn:two'] },
    ]);
  });

  it('throws when ICE server configuration is missing', () => {
    expect(() => parseIceServers(null)).toThrow('ICE server configuration is missing');
    expect(() => parseIceServers({ attached: {} })).toThrow('ICE server configuration is missing');
  });
});
