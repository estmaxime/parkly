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
