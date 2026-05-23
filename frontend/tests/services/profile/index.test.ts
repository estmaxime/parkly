/* eslint-disable @typescript-eslint/no-require-imports */

type ApiMode = 'http' | 'mock';

function importProfileService(apiMode: ApiMode = 'mock'): typeof import('@/services/profile') {
  jest.resetModules();
  jest.doMock('@/config/env', () => ({
    config: {
      EXPO_PUBLIC_API_MODE: apiMode,
      EXPO_PUBLIC_API_URL: undefined,
    },
  }));
  jest.doMock('@/services/firebase/utils', () => ({
    reportError: jest.fn(),
  }));
  jest.doMock('@/store/store', () => ({
    store: {
      dispatch: jest.fn(),
    },
  }));

  return require('@/services/profile') as typeof import('@/services/profile');
}

describe('profile service facade', () => {
  afterEach(() => {
    jest.useRealTimers();
    jest.resetModules();
    jest.clearAllMocks();
  });

  it('delegates profile actions to the configured repository', async () => {
    jest.useFakeTimers();
    const service = importProfileService();

    const profilePromise = service.getUserProfile('mock-user-1');
    await jest.runAllTimersAsync();
    const profile = await profilePromise;

    expect(profile).toMatchObject({
      id: 'mock-user-1',
      firstname: 'Alex',
      role: 'parking_owner',
    });

    const namePromise = service.updateUserProfileName(
      'mock-user-1',
      { firstname: 'Jordan', lastname: 'Miles' },
      profile,
    );
    await jest.runAllTimersAsync();
    const renamedProfile = await namePromise;

    expect(renamedProfile).toMatchObject({
      firstname: 'Jordan',
      lastname: 'Miles',
    });

    const avatarPromise = service.updateUserProfileAvatar('mock-user-1', {
      uri: 'file:///local/avatar.png',
    });
    await jest.runAllTimersAsync();

    await expect(avatarPromise).resolves.toMatchObject({
      avatarUrl: 'file:///local/avatar.png',
    });

    const rolePromise = service.updateUserProfileRole(
      'mock-user-1',
      { role: 'normal_user' },
      renamedProfile,
    );
    await jest.runAllTimersAsync();

    await expect(rolePromise).resolves.toMatchObject({
      role: 'normal_user',
    });
  });

  it('creates an HTTP repository when API mode is http', () => {
    const service = importProfileService('http');
    const { HttpProfileRepository } =
      require('@/services/profile/http-profile-repository') as typeof import('@/services/profile/http-profile-repository');

    expect(service.getProfileRepository()).toBeInstanceOf(HttpProfileRepository);
  });
});
