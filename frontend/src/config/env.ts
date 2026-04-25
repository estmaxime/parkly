import { z } from 'zod';

const APP_SCHEME = 'com.dimondev.parkly';
const LOCAL_IPV4_REGEX =
  /^(127\.0\.0\.1|10\.\d{1,3}\.\d{1,3}\.\d{1,3}|192\.168\.\d{1,3}\.\d{1,3}|172\.(1[6-9]|2\d|3[0-1])\.\d{1,3}\.\d{1,3})$/;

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
    EXPO_PUBLIC_AUTH_MODE: z.enum(['mock', 'http']).default('mock'),
    EXPO_PUBLIC_PARKING_MODE: z.enum(['mock', 'http']).default('mock'),
    EXPO_PUBLIC_APP_ENV: z
      .enum(['development', 'staging', 'production', 'test'])
      .default('development'),
    EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS: z.string().optional(),
    EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_ANDROID: z.string().optional(),
    EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI: z.string().optional(),
    EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH: z.string().optional(),
    EXPO_PUBLIC_MOCK_USER_ID: z.string().min(1),
    EXPO_PUBLIC_MOCK_USER_EMAIL: z.string().email(),
    EXPO_PUBLIC_MOCK_USER_FIRSTNAME: z.string().min(1),
    EXPO_PUBLIC_MOCK_USER_LASTNAME: z.string().min(1),
    EXPO_PUBLIC_MOCK_USER_ROLE: z.enum(['normal_user', 'parking_owner', 'admin']),
    EXPO_PUBLIC_MOCK_USER_PASSWORD: z.string().min(6),
    EXPO_PUBLIC_MOCK_ADMIN_ID: z.string().min(1),
    EXPO_PUBLIC_MOCK_ADMIN_EMAIL: z.string().email(),
    EXPO_PUBLIC_MOCK_ADMIN_FIRSTNAME: z.string().min(1),
    EXPO_PUBLIC_MOCK_ADMIN_LASTNAME: z.string().min(1),
    EXPO_PUBLIC_MOCK_ADMIN_ROLE: z.literal('admin'),
    EXPO_PUBLIC_MOCK_ADMIN_PASSWORD: z.string().min(6),
    EXPO_PUBLIC_FIREBASE_API_KEY: z.string().optional(),
    EXPO_PUBLIC_FIREBASE_AUTH_DOMAIN: z.string().optional(),
    EXPO_PUBLIC_FIREBASE_PROJECT_ID: z.string().optional(),
    EXPO_PUBLIC_FIREBASE_STORAGE_BUCKET: z.string().optional(),
    EXPO_PUBLIC_FIREBASE_MESSAGING_SENDER_ID: z.string().optional(),
    EXPO_PUBLIC_FIREBASE_APP_ID: z.string().optional(),
    EXPO_PUBLIC_FIREBASE_MEASUREMENT_ID: z.string().optional(),
  })
  .superRefine((data, ctx) => {
    if (
      (data.EXPO_PUBLIC_AUTH_MODE === 'http' || data.EXPO_PUBLIC_PARKING_MODE === 'http') &&
      !data.EXPO_PUBLIC_API_URL
    ) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message:
          'EXPO_PUBLIC_API_URL is required when EXPO_PUBLIC_AUTH_MODE or EXPO_PUBLIC_PARKING_MODE is "http".',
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

        if (!isHttps && !(parsedUrl.protocol === 'http:' && isLocal)) {
          ctx.addIssue({
            code: z.ZodIssueCode.custom,
            message:
              'EXPO_PUBLIC_API_URL must use HTTPS unless the host is localhost/private-network for development.',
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
  EXPO_PUBLIC_AUTH_MODE: process.env.EXPO_PUBLIC_AUTH_MODE,
  EXPO_PUBLIC_PARKING_MODE:
    process.env.EXPO_PUBLIC_PARKING_MODE ?? process.env.EXPO_PUBLIC_AUTH_MODE,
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
