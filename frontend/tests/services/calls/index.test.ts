import { buildCallSignalingUrl, buildIceServersUrl } from '@/services/calls';

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_URL: 'https://api.parkly.test',
  },
}));

describe('call service urls', () => {
  it('builds the authenticated WebSocket signaling url', () => {
    expect(buildCallSignalingUrl('token-123')).toBe(
      'wss://api.parkly.test/api/calls/ws?token=token-123',
    );
  });

  it('builds the ICE server endpoint url', () => {
    expect(buildIceServersUrl()).toBe('https://api.parkly.test/api/calls/ice-servers');
  });
});
