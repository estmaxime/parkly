import { z } from 'zod';

const APP_SCHEME = 'com.dimondev.parkly';
const LOCAL_IPV4_REGEX =
  /^(127\.0\.0\.1|10\.\d{1,3}\.\d{1,3}\.\d{1,3}|192\.168\.\d{1,3}\.\d{1,3}|172\.(1[6-9]|2\d|3[0-1])\.\d{1,3}\.\d{1,3})$/;
const MOCK_ENV_DEFAULTS = {
  EXPO_PUBLIC_MOCK_USER_ID: 'mock-user-1',
  EXPO_PUBLIC_MOCK_USER_EMAIL: 'test@parkly.app',
  EXPO_PUBLIC_MOCK_USER_FIRSTNAME: 'Test',
  EXPO_PUBLIC_MOCK_USER_LASTNAME: 'User',
  EXPO_PUBLIC_MOCK_USER_ROLE: 'normal_user',
  EXPO_PUBLIC_MOCK_USER_PASSWORD: 'password123',
  EXPO_PUBLIC_MOCK_ADMIN_ID: 'mock-admin-1',
  EXPO_PUBLIC_MOCK_ADMIN_EMAIL: 'admin@parkly.app',
  EXPO_PUBLIC_MOCK_ADMIN_FIRSTNAME: 'Admin',
  EXPO_PUBLIC_MOCK_ADMIN_LASTNAME: 'User',
  EXPO_PUBLIC_MOCK_ADMIN_ROLE: 'admin',
  EXPO_PUBLIC_MOCK_ADMIN_PASSWORD: 'admin12345',
} as const;

function emptyStringToUndefined(value: unknown) {
  return value === '' ? undefined : value;
}

const apiModeSchema = z.preprocess(
  emptyStringToUndefined,
  z.enum(['mock', 'http']).default('mock'),
);
const envString = (fallback: string) =>
  z.preprocess(emptyStringToUndefined, z.string().min(1).default(fallback));
const envEmail = (fallback: string) =>
  z.preprocess(emptyStringToUndefined, z.string().email().default(fallback));
const mockUserRoleSchema = z.preprocess(
  emptyStringToUndefined,
  z
    .enum(['normal_user', 'parking_owner', 'admin'])
    .default(MOCK_ENV_DEFAULTS.EXPO_PUBLIC_MOCK_USER_ROLE),
);
const mockAdminRoleSchema = z.preprocess(
  emptyStringToUndefined,
  z.literal('admin').default(MOCK_ENV_DEFAULTS.EXPO_PUBLIC_MOCK_ADMIN_ROLE),
);

function isLocalAddress(hostname: string): boolean {
  return hostname === 'localhost' || hostname === '::1' || LOCAL_IPV4_REGEX.test(hostname);
}

function parseUrlOrNull(value: string): URL | null {
  try {
    return new URL(value);
  } catch {
    return null;
  }
}

const envSchema = z
  .object({
    EXPO_PUBLIC_API_URL: z.string().url().optional(),
    EXPO_PUBLIC_API_MODE: apiModeSchema,
    EXPO_PUBLIC_AUTH_MODE: apiModeSchema,
    EXPO_PUBLIC_CHAT_MODE: apiModeSchema,
    EXPO_PUBLIC_PARKING_MODE: apiModeSchema,
    EXPO_PUBLIC_APP_ENV: z
      .enum(['development', 'staging', 'production', 'test'])
      .default('development'),
    EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS: z.string().optional(),
    EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_ANDROID: z.string().optional(),
    EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI: z.string().optional(),
    EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH: z.string().optional(),
    EXPO_PUBLIC_MOCK_USER_ID: envString(MOCK_ENV_DEFAULTS.EXPO_PUBLIC_MOCK_USER_ID),
    EXPO_PUBLIC_MOCK_USER_EMAIL: envEmail(MOCK_ENV_DEFAULTS.EXPO_PUBLIC_MOCK_USER_EMAIL),
    EXPO_PUBLIC_MOCK_USER_FIRSTNAME: envString(MOCK_ENV_DEFAULTS.EXPO_PUBLIC_MOCK_USER_FIRSTNAME),
    EXPO_PUBLIC_MOCK_USER_LASTNAME: envString(MOCK_ENV_DEFAULTS.EXPO_PUBLIC_MOCK_USER_LASTNAME),
    EXPO_PUBLIC_MOCK_USER_ROLE: mockUserRoleSchema,
    EXPO_PUBLIC_MOCK_USER_PASSWORD: z.preprocess(
      emptyStringToUndefined,
      z.string().min(6).default(MOCK_ENV_DEFAULTS.EXPO_PUBLIC_MOCK_USER_PASSWORD),
    ),
    EXPO_PUBLIC_MOCK_ADMIN_ID: envString(MOCK_ENV_DEFAULTS.EXPO_PUBLIC_MOCK_ADMIN_ID),
    EXPO_PUBLIC_MOCK_ADMIN_EMAIL: envEmail(MOCK_ENV_DEFAULTS.EXPO_PUBLIC_MOCK_ADMIN_EMAIL),
    EXPO_PUBLIC_MOCK_ADMIN_FIRSTNAME: envString(MOCK_ENV_DEFAULTS.EXPO_PUBLIC_MOCK_ADMIN_FIRSTNAME),
    EXPO_PUBLIC_MOCK_ADMIN_LASTNAME: envString(MOCK_ENV_DEFAULTS.EXPO_PUBLIC_MOCK_ADMIN_LASTNAME),
    EXPO_PUBLIC_MOCK_ADMIN_ROLE: mockAdminRoleSchema,
    EXPO_PUBLIC_MOCK_ADMIN_PASSWORD: z.preprocess(
      emptyStringToUndefined,
      z.string().min(6).default(MOCK_ENV_DEFAULTS.EXPO_PUBLIC_MOCK_ADMIN_PASSWORD),
    ),
    EXPO_PUBLIC_FIREBASE_API_KEY: z.string().optional(),
    EXPO_PUBLIC_FIREBASE_AUTH_DOMAIN: z.string().optional(),
    EXPO_PUBLIC_FIREBASE_PROJECT_ID: z.string().optional(),
    EXPO_PUBLIC_FIREBASE_STORAGE_BUCKET: z.string().optional(),
    EXPO_PUBLIC_FIREBASE_MESSAGING_SENDER_ID: z.string().optional(),
    EXPO_PUBLIC_FIREBASE_APP_ID: z.string().optional(),
    EXPO_PUBLIC_FIREBASE_MEASUREMENT_ID: z.string().optional(),
  })
  .superRefine((data, ctx) => {
    const requiresApiUrl =
      data.EXPO_PUBLIC_API_MODE === 'http' ||
      data.EXPO_PUBLIC_AUTH_MODE === 'http' ||
      data.EXPO_PUBLIC_CHAT_MODE === 'http' ||
      data.EXPO_PUBLIC_PARKING_MODE === 'http';

    if (requiresApiUrl && !data.EXPO_PUBLIC_API_URL) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message:
          'EXPO_PUBLIC_API_URL is required when EXPO_PUBLIC_API_MODE or a service-specific mode is "http".',
        path: ['EXPO_PUBLIC_API_URL'],
      });
      return;
    }

    if (data.EXPO_PUBLIC_API_URL) {
      const parsedUrl = parseUrlOrNull(data.EXPO_PUBLIC_API_URL);
      if (!parsedUrl) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          message: 'EXPO_PUBLIC_API_URL is invalid.',
          path: ['EXPO_PUBLIC_API_URL'],
        });
      } else {
        const isHttps = parsedUrl.protocol === 'https:';
        const isLocal = isLocalAddress(parsedUrl.hostname);
        const isDevelopmentLikeEnv =
          data.EXPO_PUBLIC_APP_ENV === 'development' || data.EXPO_PUBLIC_APP_ENV === 'test';
        const allowsInsecureHttp = isLocal || isDevelopmentLikeEnv;

        if (!isHttps && !(parsedUrl.protocol === 'http:' && allowsInsecureHttp)) {
          ctx.addIssue({
            code: z.ZodIssueCode.custom,
            message:
              'EXPO_PUBLIC_API_URL must use HTTPS unless this is a development/test build or the host is local/private-network.',
            path: ['EXPO_PUBLIC_API_URL'],
          });
        }

        const isReleaseEnv =
          data.EXPO_PUBLIC_APP_ENV === 'production' || data.EXPO_PUBLIC_APP_ENV === 'staging';
        if (isReleaseEnv && (!isHttps || isLocal)) {
          ctx.addIssue({
            code: z.ZodIssueCode.custom,
            message: 'Production/staging app builds must use a remote HTTPS EXPO_PUBLIC_API_URL.',
            path: ['EXPO_PUBLIC_API_URL'],
          });
        }
      }
    }

    if (data.EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI) {
      const redirect = parseUrlOrNull(data.EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI);
      const isValidRedirect =
        !!redirect &&
        redirect.protocol === `${APP_SCHEME}:` &&
        redirect.pathname.startsWith('/oauth/google/');

      if (!isValidRedirect) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          message:
            'EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI must use the com.dimondev.parkly scheme and /oauth/google/* path.',
          path: ['EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI'],
        });
      }
    }

    if (data.EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH) {
      const isRelativePath =
        data.EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH.startsWith('/') &&
        !data.EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH.includes('://');

      if (!isRelativePath) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          message:
            'EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH must be a relative backend path (for example /auth/google/mobile/exchange).',
          path: ['EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH'],
        });
      }
    }
  });

const raw = {
  EXPO_PUBLIC_API_URL: process.env.EXPO_PUBLIC_API_URL,
  EXPO_PUBLIC_API_MODE: process.env.EXPO_PUBLIC_API_MODE,
  EXPO_PUBLIC_AUTH_MODE: process.env.EXPO_PUBLIC_AUTH_MODE || process.env.EXPO_PUBLIC_API_MODE,
  EXPO_PUBLIC_CHAT_MODE:
    process.env.EXPO_PUBLIC_CHAT_MODE ||
    process.env.EXPO_PUBLIC_AUTH_MODE ||
    process.env.EXPO_PUBLIC_API_MODE,
  EXPO_PUBLIC_PARKING_MODE:
    process.env.EXPO_PUBLIC_PARKING_MODE ||
    process.env.EXPO_PUBLIC_AUTH_MODE ||
    process.env.EXPO_PUBLIC_API_MODE,
  EXPO_PUBLIC_APP_ENV: process.env.EXPO_PUBLIC_APP_ENV,
  EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS: process.env.EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS,
  EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_ANDROID:
    process.env.EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_ANDROID,
  EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI: process.env.EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI,
  EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH: process.env.EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH,
  EXPO_PUBLIC_MOCK_USER_ID: process.env.EXPO_PUBLIC_MOCK_USER_ID,
  EXPO_PUBLIC_MOCK_USER_EMAIL: process.env.EXPO_PUBLIC_MOCK_USER_EMAIL,
  EXPO_PUBLIC_MOCK_USER_FIRSTNAME: process.env.EXPO_PUBLIC_MOCK_USER_FIRSTNAME,
  EXPO_PUBLIC_MOCK_USER_LASTNAME: process.env.EXPO_PUBLIC_MOCK_USER_LASTNAME,
  EXPO_PUBLIC_MOCK_USER_ROLE: process.env.EXPO_PUBLIC_MOCK_USER_ROLE,
  EXPO_PUBLIC_MOCK_USER_PASSWORD: process.env.EXPO_PUBLIC_MOCK_USER_PASSWORD,
  EXPO_PUBLIC_MOCK_ADMIN_ID: process.env.EXPO_PUBLIC_MOCK_ADMIN_ID,
  EXPO_PUBLIC_MOCK_ADMIN_EMAIL: process.env.EXPO_PUBLIC_MOCK_ADMIN_EMAIL,
  EXPO_PUBLIC_MOCK_ADMIN_FIRSTNAME: process.env.EXPO_PUBLIC_MOCK_ADMIN_FIRSTNAME,
  EXPO_PUBLIC_MOCK_ADMIN_LASTNAME: process.env.EXPO_PUBLIC_MOCK_ADMIN_LASTNAME,
  EXPO_PUBLIC_MOCK_ADMIN_ROLE: process.env.EXPO_PUBLIC_MOCK_ADMIN_ROLE,
  EXPO_PUBLIC_MOCK_ADMIN_PASSWORD: process.env.EXPO_PUBLIC_MOCK_ADMIN_PASSWORD,
  EXPO_PUBLIC_FIREBASE_API_KEY: process.env.EXPO_PUBLIC_FIREBASE_API_KEY,
  EXPO_PUBLIC_FIREBASE_AUTH_DOMAIN: process.env.EXPO_PUBLIC_FIREBASE_AUTH_DOMAIN,
  EXPO_PUBLIC_FIREBASE_PROJECT_ID: process.env.EXPO_PUBLIC_FIREBASE_PROJECT_ID,
  EXPO_PUBLIC_FIREBASE_STORAGE_BUCKET: process.env.EXPO_PUBLIC_FIREBASE_STORAGE_BUCKET,
  EXPO_PUBLIC_FIREBASE_MESSAGING_SENDER_ID: process.env.EXPO_PUBLIC_FIREBASE_MESSAGING_SENDER_ID,
  EXPO_PUBLIC_FIREBASE_APP_ID: process.env.EXPO_PUBLIC_FIREBASE_APP_ID,
  EXPO_PUBLIC_FIREBASE_MEASUREMENT_ID: process.env.EXPO_PUBLIC_FIREBASE_MEASUREMENT_ID,
};

const parsed = envSchema.safeParse(raw);

if (!parsed.success) {
  const issues = parsed.error.format();
  throw new Error(`Invalid environment configuration:\n${JSON.stringify(issues, null, 2)}`);
}

export const config = parsed.data;

export type AppConfig = typeof config;
