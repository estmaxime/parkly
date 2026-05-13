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
