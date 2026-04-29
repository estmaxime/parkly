const isDev = process.env.NODE_ENV !== 'production';

type LogArgs = Parameters<typeof console.warn>;

export const logger = {
  debug(...args: LogArgs): void {
    if (isDev) {
      console.warn('[DEBUG]', ...args);
    }
  },
  info(...args: LogArgs): void {
    if (isDev) {
      console.warn('[INFO]', ...args);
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
