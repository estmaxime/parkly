import { z } from 'zod';

const envSchema = z
  .object({
    EXPO_PUBLIC_API_URL: z.string().url().optional(),
    EXPO_PUBLIC_AUTH_MODE: z.enum(['mock', 'http']).default('mock'),
    EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS: z.string().optional(),
    EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_ANDROID: z.string().optional(),
    EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI: z.string().optional(),
    EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH: z.string().optional(),
  })
  .refine((data) => data.EXPO_PUBLIC_AUTH_MODE !== 'http' || !!data.EXPO_PUBLIC_API_URL, {
    message: 'EXPO_PUBLIC_API_URL is required when EXPO_PUBLIC_AUTH_MODE is "http"',
    path: ['EXPO_PUBLIC_API_URL'],
  });

const raw = {
  EXPO_PUBLIC_API_URL: process.env.EXPO_PUBLIC_API_URL,
  EXPO_PUBLIC_AUTH_MODE: process.env.EXPO_PUBLIC_AUTH_MODE,
  EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS: process.env.EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS,
  EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_ANDROID:
    process.env.EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_ANDROID,
  EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI: process.env.EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI,
  EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH: process.env.EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH,
};

const parsed = envSchema.safeParse(raw);

if (!parsed.success) {
  const issues = parsed.error.format();
  throw new Error(`Invalid environment configuration:\n${JSON.stringify(issues, null, 2)}`);
}

export const config = parsed.data;

export type AppConfig = typeof config;
