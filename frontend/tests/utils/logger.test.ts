type LoggerModule = typeof import('@/utils/logger');

function setNodeEnv(nodeEnv: string | undefined) {
  Object.assign(process.env, { NODE_ENV: nodeEnv });
}

function loadLogger(nodeEnv: string): LoggerModule {
  jest.resetModules();
  setNodeEnv(nodeEnv);

  // eslint-disable-next-line @typescript-eslint/no-require-imports
  return require('@/utils/logger') as LoggerModule;
}

describe('logger', () => {
  const originalNodeEnv = process.env.NODE_ENV;
  let logSpy: jest.SpyInstance;
  let warnSpy: jest.SpyInstance;

  beforeEach(() => {
    logSpy = jest.spyOn(console, 'log').mockImplementation(() => undefined);
    warnSpy = jest.spyOn(console, 'warn').mockImplementation(() => undefined);
  });

  afterEach(() => {
    logSpy.mockRestore();
    warnSpy.mockRestore();
    setNodeEnv(originalNodeEnv);
    jest.resetModules();
  });

  it('logs every level in non-production environments', () => {
    const { logger } = loadLogger('test');

    logger.log('plain');
    logger.debug('debug');
    logger.info('info');
    logger.warn('warn');
    logger.error('error');

    expect(logSpy).toHaveBeenCalledWith('[LOG]', 'plain');
    expect(logSpy).toHaveBeenCalledWith('[DEBUG]', 'debug');
    expect(logSpy).toHaveBeenCalledWith('[INFO]', 'info');
    expect(warnSpy).toHaveBeenCalledWith('[WARN]', 'warn');
    expect(warnSpy).toHaveBeenCalledWith('[ERROR]', 'error');
  });

  it('suppresses dev-only logs in production', () => {
    const { logger } = loadLogger('production');

    logger.log('plain');
    logger.debug('debug');
    logger.info('info');
    logger.warn('warn');
    logger.error('error');

    expect(logSpy).toHaveBeenCalledTimes(1);
    expect(logSpy).toHaveBeenCalledWith('[LOG]', 'plain');
    expect(warnSpy).not.toHaveBeenCalled();
  });
});
