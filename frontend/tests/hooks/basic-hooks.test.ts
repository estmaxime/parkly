type Selector<T> = (state: unknown) => T;

function loadDeviceHook(width: number, height: number) {
  jest.resetModules();
  jest.doMock('react-native', () => ({
    useWindowDimensions: () => ({
      fontScale: 1,
      height,
      scale: 2,
      width,
    }),
  }));

  // eslint-disable-next-line @typescript-eslint/no-require-imports
  return require('@/hooks/use-device') as typeof import('@/hooks/use-device');
}

function loadOwnerModeHook(state: unknown) {
  jest.resetModules();
  jest.doMock('@/store/hooks', () => ({
    useAppSelector: <T>(selector: Selector<T>) => selector(state),
  }));

  // eslint-disable-next-line @typescript-eslint/no-require-imports
  return require('@/hooks/use-owner-mode') as typeof import('@/hooks/use-owner-mode');
}

function loadParklyThemeHook(
  state: unknown,
  systemColorScheme: 'dark' | 'light' | null | undefined,
) {
  jest.resetModules();
  jest.doMock('react', () => ({
    ...jest.requireActual('react'),
    useMemo: <T>(factory: () => T) => factory(),
  }));
  jest.doMock('react-native', () => ({
    useColorScheme: () => systemColorScheme,
  }));
  jest.doMock('@/store/hooks', () => ({
    useAppSelector: <T>(selector: Selector<T>) => selector(state),
  }));
  jest.doMock('@/constants/theme', () => ({
    DEFAULT_APPEARANCE_PREFERENCE: 'dark',
    applyParklyTheme: (appearancePreference: string) => ({ appearancePreference }),
    getParklyNavigationTheme: (appearancePreference: string) => ({ appearancePreference }),
  }));

  // eslint-disable-next-line @typescript-eslint/no-require-imports
  return require('@/hooks/use-parkly-theme') as typeof import('@/hooks/use-parkly-theme');
}

describe('basic hooks', () => {
  afterEach(() => {
    jest.dontMock('react');
    jest.dontMock('react-native');
    jest.dontMock('@/constants/theme');
    jest.dontMock('@/store/hooks');
    jest.resetModules();
  });

  it('describes phone and tablet dimensions', () => {
    expect(loadDeviceHook(390, 844).useDevice()).toMatchObject({
      isLandscape: false,
      isLargeTablet: false,
      isTablet: false,
      longestSide: 844,
      shortestSide: 390,
    });

    expect(loadDeviceHook(1366, 1024).useDevice()).toMatchObject({
      isLandscape: true,
      isLargeTablet: true,
      isTablet: true,
      longestSide: 1366,
      shortestSide: 1024,
    });
  });

  it('resolves owner mode for missing users, admins, and owner preferences', () => {
    expect(loadOwnerModeHook({}).useOwnerMode()).toEqual({
      isOwnerMode: false,
      userId: null,
    });

    expect(
      loadOwnerModeHook({
        auth: {
          profileModePreferences: { admin: 'owner' },
          user: { id: 'admin', role: 'admin' },
        },
      }).useOwnerMode(),
    ).toEqual({
      isOwnerMode: false,
      userId: 'admin',
    });

    expect(
      loadOwnerModeHook({
        auth: {
          profileModePreferences: { owner: 'owner' },
          user: { id: 'owner', role: 'parking_owner' },
        },
      }).useOwnerMode(),
    ).toEqual({
      isOwnerMode: true,
      userId: 'owner',
    });

    expect(
      loadOwnerModeHook({
        auth: {
          profileModePreferences: {},
          user: { id: 'owner', role: 'parking_owner' },
        },
      }).useOwnerMode(),
    ).toEqual({
      isOwnerMode: true,
      userId: 'owner',
    });

    expect(
      loadOwnerModeHook({
        auth: {
          profileModePreferences: { owner: 'driver' },
          user: { id: 'owner', role: 'parking_owner' },
        },
      }).useOwnerMode(),
    ).toEqual({
      isOwnerMode: false,
      userId: 'owner',
    });

    expect(
      loadOwnerModeHook({
        auth: {
          profileModePreferences: {},
          user: { id: 'driver', role: 'normal_user' },
        },
      }).useOwnerMode(),
    ).toEqual({
      isOwnerMode: false,
      userId: 'driver',
    });
  });

  it('uses system theme unless a custom theme is stored', () => {
    expect(
      loadParklyThemeHook(
        {
          theme: {
            appearancePreference: 'dark',
            hasCustomAppearancePreference: false,
          },
        },
        'light',
      ).useParklyTheme(),
    ).toMatchObject({
      appearancePreference: 'light',
      hasCustomAppearancePreference: false,
    });

    expect(
      loadParklyThemeHook(
        {
          theme: {
            appearancePreference: 'light',
            hasCustomAppearancePreference: false,
          },
        },
        null,
      ).useParklyTheme(),
    ).toMatchObject({
      appearancePreference: 'dark',
      hasCustomAppearancePreference: false,
    });

    expect(
      loadParklyThemeHook(
        {
          theme: {
            appearancePreference: 'light',
            hasCustomAppearancePreference: true,
          },
        },
        'dark',
      ).useParklyTheme(),
    ).toMatchObject({
      appearancePreference: 'light',
      hasCustomAppearancePreference: true,
    });

    expect(loadParklyThemeHook({}, undefined).useParklyTheme()).toMatchObject({
      appearancePreference: 'dark',
      hasCustomAppearancePreference: false,
    });
  });
});
