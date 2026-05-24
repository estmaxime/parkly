describe('auth device id', () => {
  afterEach(() => {
    jest.resetModules();
    jest.dontMock('expo-crypto');
    jest.dontMock('expo-secure-store');
  });

  function loadDeviceIdModule({
    getItemAsync = jest.fn<Promise<string | null>, []>(async () => null),
    setItemAsync = jest.fn<Promise<void>, []>(async () => undefined),
  }: {
    getItemAsync?: jest.Mock<Promise<string | null>, []>;
    setItemAsync?: jest.Mock<Promise<void>, []>;
  } = {}) {
    jest.resetModules();
    jest.doMock('expo-crypto', () => ({
      randomUUID: jest.fn(() => 'device-uuid'),
    }));
    jest.doMock('expo-secure-store', () => ({
      WHEN_UNLOCKED_THIS_DEVICE_ONLY: 'WHEN_UNLOCKED_THIS_DEVICE_ONLY',
      getItemAsync,
      setItemAsync,
    }));

    return jest.requireActual(
      '@/services/auth/device-id',
    ) as typeof import('@/services/auth/device-id');
  }

  it('returns and caches a stored device id', async () => {
    const getItemAsync = jest.fn(async () => 'stored-device-id');
    const { getAuthDeviceId } = loadDeviceIdModule({ getItemAsync });

    await expect(getAuthDeviceId()).resolves.toBe('stored-device-id');
    await expect(getAuthDeviceId()).resolves.toBe('stored-device-id');
    expect(getItemAsync).toHaveBeenCalledTimes(1);
  });

  it('keeps the generated device id when secure storage read and write fail', async () => {
    const getItemAsync = jest.fn(async () => {
      throw new Error('secure store unavailable');
    });
    const setItemAsync = jest.fn(async () => {
      throw new Error('secure store unavailable');
    });
    const { getAuthDeviceId } = loadDeviceIdModule({ getItemAsync, setItemAsync });

    await expect(getAuthDeviceId()).resolves.toBe('parkly-device-uuid');
    await expect(getAuthDeviceId()).resolves.toBe('parkly-device-uuid');
    expect(setItemAsync).toHaveBeenCalledTimes(1);
  });
});
