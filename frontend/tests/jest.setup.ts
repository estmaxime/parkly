process.env.EXPO_PUBLIC_MOCK_USER_ID = process.env.EXPO_PUBLIC_MOCK_USER_ID ?? 'mock-user-1';
process.env.EXPO_PUBLIC_MOCK_USER_EMAIL =
  process.env.EXPO_PUBLIC_MOCK_USER_EMAIL ?? 'test@parkly.app';
process.env.EXPO_PUBLIC_MOCK_USER_FIRSTNAME = process.env.EXPO_PUBLIC_MOCK_USER_FIRSTNAME ?? 'Test';
process.env.EXPO_PUBLIC_MOCK_USER_LASTNAME = process.env.EXPO_PUBLIC_MOCK_USER_LASTNAME ?? 'User';
process.env.EXPO_PUBLIC_MOCK_USER_ROLE = process.env.EXPO_PUBLIC_MOCK_USER_ROLE ?? 'normal_user';
process.env.EXPO_PUBLIC_MOCK_USER_PASSWORD =
  process.env.EXPO_PUBLIC_MOCK_USER_PASSWORD ?? 'password123';
process.env.EXPO_PUBLIC_MOCK_ADMIN_ID = process.env.EXPO_PUBLIC_MOCK_ADMIN_ID ?? 'mock-admin-1';
process.env.EXPO_PUBLIC_MOCK_ADMIN_EMAIL =
  process.env.EXPO_PUBLIC_MOCK_ADMIN_EMAIL ?? 'admin@parkly.app';
process.env.EXPO_PUBLIC_MOCK_ADMIN_FIRSTNAME =
  process.env.EXPO_PUBLIC_MOCK_ADMIN_FIRSTNAME ?? 'Admin';
process.env.EXPO_PUBLIC_MOCK_ADMIN_LASTNAME = process.env.EXPO_PUBLIC_MOCK_ADMIN_LASTNAME ?? 'User';
process.env.EXPO_PUBLIC_MOCK_ADMIN_ROLE = process.env.EXPO_PUBLIC_MOCK_ADMIN_ROLE ?? 'admin';
process.env.EXPO_PUBLIC_MOCK_ADMIN_PASSWORD =
  process.env.EXPO_PUBLIC_MOCK_ADMIN_PASSWORD ?? 'admin12345';
process.env.EXPO_PUBLIC_MOCK_OWNER_ID = process.env.EXPO_PUBLIC_MOCK_OWNER_ID ?? 'mock-owner-1';
process.env.EXPO_PUBLIC_MOCK_OWNER_EMAIL =
  process.env.EXPO_PUBLIC_MOCK_OWNER_EMAIL ?? 'owner@parkly.app';
process.env.EXPO_PUBLIC_MOCK_OWNER_FIRSTNAME =
  process.env.EXPO_PUBLIC_MOCK_OWNER_FIRSTNAME ?? 'Owner';
process.env.EXPO_PUBLIC_MOCK_OWNER_LASTNAME = process.env.EXPO_PUBLIC_MOCK_OWNER_LASTNAME ?? 'User';
process.env.EXPO_PUBLIC_MOCK_OWNER_ROLE =
  process.env.EXPO_PUBLIC_MOCK_OWNER_ROLE ?? 'parking_owner';
process.env.EXPO_PUBLIC_MOCK_OWNER_PASSWORD =
  process.env.EXPO_PUBLIC_MOCK_OWNER_PASSWORD ?? 'owner12345';

jest.mock('expo-font', () => ({
  isLoaded: () => true,
  loadAsync: jest.fn(() => Promise.resolve()),
  renderToImageAsync: jest.fn(async () => ({ uri: '', width: 1, height: 1 })),
}));

jest.mock('expo-device', () => ({
  isDevice: true,
}));

jest.mock('expo-dev-client', () => ({}));

jest.mock('@stripe/stripe-react-native/src/components/StripeProvider', () =>
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  require('@stripe/stripe-react-native/jest/mock'),
);

jest.mock('@stripe/stripe-react-native/src/hooks/useStripe', () =>
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  require('@stripe/stripe-react-native/jest/mock'),
);

jest.mock('react-native-incall-manager', () => ({
  __esModule: true,
  default: {
    setForceSpeakerphoneOn: jest.fn(),
    setKeepScreenOn: jest.fn(),
    setMicrophoneMute: jest.fn(),
    setSpeakerphoneOn: jest.fn(),
    start: jest.fn(),
    stop: jest.fn(),
  },
}));

jest.mock('react-native-webrtc', () => {
  let streamCounter = 0;
  let trackCounter = 0;
  let offerCounter = 0;
  let answerCounter = 0;

  class MockMediaStreamTrack {
    enabled = true;
    id: string;
    kind: 'audio' | 'video';
    remote = false;
    settings: { facingMode?: 'user' | 'environment' };

    constructor(kind: 'audio' | 'video') {
      trackCounter += 1;
      this.id = `${kind}-track-${trackCounter}`;
      this.kind = kind;
      this.settings = kind === 'video' ? { facingMode: 'user' } : {};
    }

    _switchCamera = jest.fn(() => {
      this.settings.facingMode = this.settings.facingMode === 'user' ? 'environment' : 'user';
    });

    getSettings = jest.fn(() => ({ ...this.settings }));
    release = jest.fn();
    stop = jest.fn(() => {
      this.enabled = false;
    });
  }

  class MockMediaStream {
    private readonly tracks: MockMediaStreamTrack[];
    private readonly url: string;

    constructor(tracks: MockMediaStreamTrack[]) {
      streamCounter += 1;
      this.tracks = tracks;
      this.url = `mock-stream-${streamCounter}`;
    }

    addTrack = jest.fn((track: MockMediaStreamTrack) => {
      this.tracks.push(track);
    });

    getAudioTracks = jest.fn(() => this.tracks.filter((track) => track.kind === 'audio'));
    getTracks = jest.fn(() => [...this.tracks]);
    getVideoTracks = jest.fn(() => this.tracks.filter((track) => track.kind === 'video'));
    release = jest.fn();
    removeTrack = jest.fn((track: MockMediaStreamTrack) => {
      const index = this.tracks.indexOf(track);
      if (index >= 0) {
        this.tracks.splice(index, 1);
      }
    });
    toURL = jest.fn(() => this.url);
  }

  class MockRTCSessionDescription {
    sdp: string;
    type: string;

    constructor(init: { sdp?: string; type: string }) {
      this.sdp = init.sdp ?? '';
      this.type = init.type;
    }
  }

  class MockRTCIceCandidate {
    candidate?: string;
    sdpMid?: string | null;
    sdpMLineIndex?: number | null;

    constructor(init: {
      candidate?: string;
      sdpMid?: string | null;
      sdpMLineIndex?: number | null;
    }) {
      Object.assign(this, init);
    }
  }

  class MockRTCPeerConnection {
    static instances: MockRTCPeerConnection[] = [];

    connectionState = 'new';
    localDescription: { sdp?: string; type: string } | null = null;
    remoteDescription: { sdp?: string; type: string } | null = null;
    signalingState = 'stable';
    senders: { track: MockMediaStreamTrack | null; replaceTrack: jest.Mock }[] = [];
    listeners: Record<string, ((event: unknown) => void)[]> = {};

    addEventListener = jest.fn((type: string, listener: (event: unknown) => void) => {
      this.listeners[type] = [...(this.listeners[type] ?? []), listener];
    });

    addIceCandidate = jest.fn(async () => undefined);

    addTrack = jest.fn((track: MockMediaStreamTrack) => {
      const sender: { track: MockMediaStreamTrack | null; replaceTrack: jest.Mock } = {
        track,
        replaceTrack: jest.fn(async (nextTrack: MockMediaStreamTrack | null) => {
          sender.track = nextTrack;
        }),
      };
      this.senders.push(sender);
      return sender;
    });

    close = jest.fn(() => {
      this.connectionState = 'closed';
    });

    createAnswer = jest.fn(async () => {
      answerCounter += 1;
      return { sdp: `mock-answer-${answerCounter}`, type: 'answer' };
    });

    createOffer = jest.fn(async () => {
      offerCounter += 1;
      return { sdp: `mock-offer-${offerCounter}`, type: 'offer' };
    });

    getSenders = jest.fn(() => this.senders);

    removeTrack = jest.fn((sender: { track: MockMediaStreamTrack | null }) => {
      sender.track = null;
      this.senders = this.senders.filter((candidate) => candidate !== sender);
    });

    setLocalDescription = jest.fn(async (description: { sdp?: string; type: string }) => {
      this.localDescription = description.type === 'rollback' ? null : description;
      this.signalingState = description.type === 'offer' ? 'have-local-offer' : 'stable';
    });

    setRemoteDescription = jest.fn(async (description: { sdp?: string; type: string }) => {
      this.remoteDescription = description;
      this.signalingState = description.type === 'offer' ? 'have-remote-offer' : 'stable';
    });

    constructor() {
      MockRTCPeerConnection.instances.push(this);
    }

    emit(type: string, event: unknown) {
      this.listeners[type]?.forEach((listener) => listener(event));
    }
  }

  const mediaDevices = {
    getUserMedia: jest.fn(async (constraints: { audio?: boolean; video?: boolean | object }) => {
      const tracks: MockMediaStreamTrack[] = [];
      if (constraints.audio) {
        tracks.push(new MockMediaStreamTrack('audio'));
      }
      if (constraints.video) {
        tracks.push(new MockMediaStreamTrack('video'));
      }
      return new MockMediaStream(tracks);
    }),
  };

  const reset = () => {
    streamCounter = 0;
    trackCounter = 0;
    offerCounter = 0;
    answerCounter = 0;
    MockRTCPeerConnection.instances = [];
    mediaDevices.getUserMedia.mockClear();
  };

  return {
    __esModule: true,
    __mockWebRtc: {
      MockMediaStream,
      MockMediaStreamTrack,
      MockRTCPeerConnection,
      mediaDevices,
      reset,
    },
    MediaStream: MockMediaStream,
    MediaStreamTrack: MockMediaStreamTrack,
    RTCIceCandidate: MockRTCIceCandidate,
    RTCPeerConnection: MockRTCPeerConnection,
    RTCSessionDescription: MockRTCSessionDescription,
    RTCView: 'RTCView',
    mediaDevices,
    registerGlobals: jest.fn(),
  };
});

jest.mock('expo-constants', () => ({
  __esModule: true,
  default: {
    easConfig: {
      projectId: 'test-project-id',
    },
    expoConfig: {
      extra: {
        eas: {
          projectId: 'test-project-id',
        },
      },
    },
  },
}));

jest.mock('expo-notifications', () => ({
  AndroidImportance: {
    HIGH: 4,
  },
  AndroidNotificationVisibility: {
    PUBLIC: 1,
  },
  addNotificationResponseReceivedListener: jest.fn(() => ({
    remove: jest.fn(),
  })),
  getExpoPushTokenAsync: jest.fn(async () => ({ data: 'ExponentPushToken[test]' })),
  getLastNotificationResponseAsync: jest.fn(async () => null),
  getPermissionsAsync: jest.fn(async () => ({ status: 'granted' })),
  requestPermissionsAsync: jest.fn(async () => ({ status: 'granted' })),
  scheduleNotificationAsync: jest.fn(async () => 'notification-id'),
  setNotificationChannelAsync: jest.fn(async () => undefined),
  setNotificationHandler: jest.fn(),
}));
