const isDev = process.env.NODE_ENV !== 'production';

type LogArgs = Parameters<typeof console.log>;

export const logger = {
  log(...args: LogArgs): void {
    // eslint-disable-next-line no-console
    console.log('[LOG]', ...args);
  },
  debug(...args: LogArgs): void {
    if (isDev) {
      // eslint-disable-next-line no-console
      console.log('[DEBUG]', ...args);
    }
  },
  info(...args: LogArgs): void {
    if (isDev) {
      // eslint-disable-next-line no-console
      console.log('[INFO]', ...args);
    }
  },
  warn(...args: LogArgs): void {
    if (isDev) {
      console.warn('[WARN]', ...args);
    }
  },
  error(...args: LogArgs): void {
    if (isDev) {
      console.warn('[ERROR]', ...args);
    }
  },
};
