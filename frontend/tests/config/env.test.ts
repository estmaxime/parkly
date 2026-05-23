const ENV_KEYS = [
  'EXPO_PUBLIC_API_URL',
  'EXPO_PUBLIC_API_MODE',
  'EXPO_PUBLIC_AUTH_MODE',
  'EXPO_PUBLIC_CHAT_MODE',
  'EXPO_PUBLIC_PARKING_MODE',
  'EXPO_PUBLIC_ALLOW_INSECURE_API_URL',
  'EXPO_PUBLIC_APP_ENV',
  'EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS',
  'EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_ANDROID',
  'EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI',
  'EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH',
  'EXPO_PUBLIC_MOCK_USER_ID',
  'EXPO_PUBLIC_MOCK_USER_EMAIL',
  'EXPO_PUBLIC_MOCK_USER_FIRSTNAME',
  'EXPO_PUBLIC_MOCK_USER_LASTNAME',
  'EXPO_PUBLIC_MOCK_USER_ROLE',
  'EXPO_PUBLIC_MOCK_USER_PASSWORD',
  'EXPO_PUBLIC_MOCK_ADMIN_ID',
  'EXPO_PUBLIC_MOCK_ADMIN_EMAIL',
  'EXPO_PUBLIC_MOCK_ADMIN_FIRSTNAME',
  'EXPO_PUBLIC_MOCK_ADMIN_LASTNAME',
  'EXPO_PUBLIC_MOCK_ADMIN_ROLE',
  'EXPO_PUBLIC_MOCK_ADMIN_PASSWORD',
  'EXPO_PUBLIC_MOCK_OWNER_ID',
  'EXPO_PUBLIC_MOCK_OWNER_EMAIL',
  'EXPO_PUBLIC_MOCK_OWNER_FIRSTNAME',
  'EXPO_PUBLIC_MOCK_OWNER_LASTNAME',
  'EXPO_PUBLIC_MOCK_OWNER_ROLE',
  'EXPO_PUBLIC_MOCK_OWNER_PASSWORD',
] as const;

function restoreEnv(previousValues: Map<string, string | undefined>) {
  for (const key of ENV_KEYS) {
    const previousValue = previousValues.get(key);
    if (previousValue == null) {
      delete process.env[key];
    } else {
      process.env[key] = previousValue;
    }
  }
}

function loadConfig(
  overrides: Partial<Record<(typeof ENV_KEYS)[number], string>> = {},
): Record<string, unknown> {
  const previousValues = new Map<string, string | undefined>(
    ENV_KEYS.map((key) => [key, process.env[key]]),
  );

  for (const key of ENV_KEYS) {
    delete process.env[key];
  }

  for (const [key, value] of Object.entries(overrides)) {
    process.env[key] = value;
  }

  jest.resetModules();

  try {
    let config: Record<string, unknown> | null = null;
    jest.isolateModules(() => {
      config = (jest.requireActual('@/config/env') as typeof import('@/config/env')).config;
    });
    return config as unknown as Record<string, unknown>;
  } finally {
    restoreEnv(previousValues);
    jest.resetModules();
  }
}

describe('environment configuration', () => {
  it('uses mock account defaults when env vars are missing', () => {
    const config = loadConfig();

    expect(config.EXPO_PUBLIC_API_MODE).toBe('mock');
    expect(config.EXPO_PUBLIC_MOCK_USER_EMAIL).toBe('test@parkly.app');
    expect(config.EXPO_PUBLIC_MOCK_USER_ROLE).toBe('normal_user');
    expect(config.EXPO_PUBLIC_MOCK_ADMIN_EMAIL).toBe('admin@parkly.app');
    expect(config.EXPO_PUBLIC_MOCK_ADMIN_ROLE).toBe('admin');
    expect(config.EXPO_PUBLIC_MOCK_OWNER_EMAIL).toBe('owner@parkly.app');
    expect(config.EXPO_PUBLIC_MOCK_OWNER_ROLE).toBe('parking_owner');
  });

  it('uses mock account defaults when env placeholders are blank', () => {
    const config = loadConfig({
      EXPO_PUBLIC_MOCK_USER_EMAIL: '',
      EXPO_PUBLIC_MOCK_USER_ROLE: '',
      EXPO_PUBLIC_MOCK_ADMIN_EMAIL: '',
      EXPO_PUBLIC_MOCK_ADMIN_ROLE: '',
      EXPO_PUBLIC_MOCK_OWNER_EMAIL: '',
      EXPO_PUBLIC_MOCK_OWNER_ROLE: '',
    });

    expect(config.EXPO_PUBLIC_MOCK_USER_EMAIL).toBe('test@parkly.app');
    expect(config.EXPO_PUBLIC_MOCK_USER_ROLE).toBe('normal_user');
    expect(config.EXPO_PUBLIC_MOCK_ADMIN_EMAIL).toBe('admin@parkly.app');
    expect(config.EXPO_PUBLIC_MOCK_ADMIN_ROLE).toBe('admin');
    expect(config.EXPO_PUBLIC_MOCK_OWNER_EMAIL).toBe('owner@parkly.app');
    expect(config.EXPO_PUBLIC_MOCK_OWNER_ROLE).toBe('parking_owner');
  });

  it('still requires an API URL for HTTP mode', () => {
    expect(() => loadConfig({ EXPO_PUBLIC_API_MODE: 'http' })).toThrow(
      'EXPO_PUBLIC_API_URL is required',
    );
  });

  it('allows local API URLs in staging/production app environments', () => {
    const config = loadConfig({
      EXPO_PUBLIC_APP_ENV: 'staging',
      EXPO_PUBLIC_API_MODE: 'http',
      EXPO_PUBLIC_API_URL: 'http://192.168.0.10:8080',
    });

    expect(config.EXPO_PUBLIC_API_URL).toBe('http://192.168.0.10:8080');
  });

  it('supports explicit service modes, custom mock accounts, and insecure API flags', () => {
    const config = loadConfig({
      EXPO_PUBLIC_API_URL: 'https://api.parkly.test',
      EXPO_PUBLIC_API_MODE: 'mock',
      EXPO_PUBLIC_AUTH_MODE: 'http',
      EXPO_PUBLIC_CHAT_MODE: 'mock',
      EXPO_PUBLIC_PARKING_MODE: 'http',
      EXPO_PUBLIC_ALLOW_INSECURE_API_URL: 'true',
      EXPO_PUBLIC_MOCK_USER_ID: 'driver-2',
      EXPO_PUBLIC_MOCK_USER_EMAIL: 'driver2@parkly.app',
      EXPO_PUBLIC_MOCK_USER_FIRSTNAME: 'Driver',
      EXPO_PUBLIC_MOCK_USER_LASTNAME: 'Two',
      EXPO_PUBLIC_MOCK_USER_ROLE: 'parking_owner',
      EXPO_PUBLIC_MOCK_USER_PASSWORD: 'password456',
      EXPO_PUBLIC_MOCK_ADMIN_ID: 'admin-2',
      EXPO_PUBLIC_MOCK_ADMIN_EMAIL: 'admin2@parkly.app',
      EXPO_PUBLIC_MOCK_ADMIN_FIRSTNAME: 'Admin',
      EXPO_PUBLIC_MOCK_ADMIN_LASTNAME: 'Two',
      EXPO_PUBLIC_MOCK_ADMIN_PASSWORD: 'admin456',
      EXPO_PUBLIC_MOCK_OWNER_ID: 'owner-2',
      EXPO_PUBLIC_MOCK_OWNER_EMAIL: 'owner2@parkly.app',
      EXPO_PUBLIC_MOCK_OWNER_FIRSTNAME: 'Owner',
      EXPO_PUBLIC_MOCK_OWNER_LASTNAME: 'Two',
      EXPO_PUBLIC_MOCK_OWNER_PASSWORD: 'owner456',
    });

    expect(config.EXPO_PUBLIC_AUTH_MODE).toBe('http');
    expect(config.EXPO_PUBLIC_CHAT_MODE).toBe('mock');
    expect(config.EXPO_PUBLIC_PARKING_MODE).toBe('http');
    expect(config.EXPO_PUBLIC_ALLOW_INSECURE_API_URL).toBe(true);
    expect(config.EXPO_PUBLIC_MOCK_USER_ID).toBe('driver-2');
    expect(config.EXPO_PUBLIC_MOCK_USER_ROLE).toBe('parking_owner');
    expect(config.EXPO_PUBLIC_MOCK_ADMIN_ID).toBe('admin-2');
    expect(config.EXPO_PUBLIC_MOCK_OWNER_ID).toBe('owner-2');
    expect(config.EXPO_PUBLIC_MOCK_OWNER_EMAIL).toBe('owner2@parkly.app');
  });

  it('inherits service modes from the shared auth mode', () => {
    const config = loadConfig({
      EXPO_PUBLIC_API_URL: 'https://api.parkly.test',
      EXPO_PUBLIC_AUTH_MODE: 'http',
    });

    expect(config.EXPO_PUBLIC_API_MODE).toBe('mock');
    expect(config.EXPO_PUBLIC_AUTH_MODE).toBe('http');
    expect(config.EXPO_PUBLIC_CHAT_MODE).toBe('http');
    expect(config.EXPO_PUBLIC_PARKING_MODE).toBe('http');
  });

  it('requires API URLs for every HTTP service mode', () => {
    expect(() => loadConfig({ EXPO_PUBLIC_AUTH_MODE: 'http' })).toThrow(
      'EXPO_PUBLIC_API_URL is required',
    );
    expect(() => loadConfig({ EXPO_PUBLIC_CHAT_MODE: 'http' })).toThrow(
      'EXPO_PUBLIC_API_URL is required',
    );
    expect(() => loadConfig({ EXPO_PUBLIC_PARKING_MODE: 'http' })).toThrow(
      'EXPO_PUBLIC_API_URL is required',
    );
  });

  it('rejects invalid API and Google OAuth redirect URLs', () => {
    expect(() => loadConfig({ EXPO_PUBLIC_API_URL: 'not-a-url' })).toThrow(
      'EXPO_PUBLIC_API_URL is invalid',
    );
    expect(() => loadConfig({ EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI: 'not-a-url' })).toThrow(
      'EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI must use',
    );
    expect(() =>
      loadConfig({ EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI: 'https://parkly.app/oauth/google/cb' }),
    ).toThrow('EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI must use');
    expect(() =>
      loadConfig({ EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI: 'com.dimondev.parkly:/oauth/apple/cb' }),
    ).toThrow('EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI must use');
  });

  it('accepts valid Google OAuth redirect URIs and optional Firebase or Stripe values', () => {
    const config = loadConfig({
      EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS: 'ios-client',
      EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_ANDROID: 'android-client',
      EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI: 'com.dimondev.parkly:/oauth/google/callback',
    });

    expect(config.EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS).toBe('ios-client');
    expect(config.EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_ANDROID).toBe('android-client');
    expect(config.EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI).toBe(
      'com.dimondev.parkly:/oauth/google/callback',
    );
  });
});
