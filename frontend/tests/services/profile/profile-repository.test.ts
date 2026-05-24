import { _resetProfileRepository, getProfileRepository } from '@/services/profile';
import { HttpProfileRepository } from '@/services/profile/http-profile-repository';
import { MockProfileRepository } from '@/services/profile/mock-profile-repository';
import { profileApi } from '@/store/api/profile-api';

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_MODE: 'mock',
    EXPO_PUBLIC_API_URL: undefined,
  },
}));

jest.mock('@/services/firebase/utils', () => ({
  reportError: jest.fn(),
}));

describe('getProfileRepository — mode selection', () => {
  beforeEach(() => {
    _resetProfileRepository();
  });

  it('returns MockProfileRepository when mode is "mock"', () => {
    const repository = getProfileRepository();
    expect(repository).toBeInstanceOf(MockProfileRepository);
  });

  it('returns the same instance on repeated calls', () => {
    const first = getProfileRepository();
    const second = getProfileRepository();

    expect(first).toBe(second);
  });

  it('returns a fresh instance after reset', () => {
    const first = getProfileRepository();
    _resetProfileRepository();
    const second = getProfileRepository();

    expect(first).not.toBe(second);
  });
});

const MOCK_CURRENT_PROFILE = {
  id: 'mock-user-1',
  email: 'test@parkly.app',
  firstname: 'Alex',
  lastname: 'Rivera',
  role: 'parking_owner' as const,
  photoId: null,
  avatarUrl: null,
  createdAt: '2023-04-21T08:30:00Z',
};

describe('HttpProfileRepository', () => {
  afterEach(() => {
    jest.restoreAllMocks();
  });

  it('throws with the backend message when profile fetch fails', async () => {
    const mockDispatch = jest.fn().mockResolvedValue({
      error: { status: 404, data: { message: 'User not found' } },
    });

    const repository = new HttpProfileRepository(mockDispatch as never);

    await expect(repository.getProfile('missing-user')).rejects.toThrow('User not found');
  });

  it('returns a null avatar URL when the profile has no photo id', async () => {
    const profile = {
      ...MOCK_CURRENT_PROFILE,
      photoId: null,
      avatarUrl: 'https://cdn.parkly.test/stale.png',
    };
    const mockDispatch = jest.fn().mockResolvedValueOnce({ data: profile });
    const repository = new HttpProfileRepository(mockDispatch as never);

    await expect(repository.getProfile('mock-user-1')).resolves.toEqual({
      ...profile,
      avatarUrl: null,
    });

    expect(mockDispatch).toHaveBeenCalledTimes(1);
  });

  it('returns a null avatar URL when avatar download lookup has no URL', async () => {
    const profile = {
      ...MOCK_CURRENT_PROFILE,
      photoId: 'avatar-photo-1',
      avatarUrl: null,
    };
    const mockDispatch = jest
      .fn()
      .mockResolvedValueOnce({ data: profile })
      .mockResolvedValueOnce({ data: '' });
    const repository = new HttpProfileRepository(mockDispatch as never);

    await expect(repository.getProfile('mock-user-1')).resolves.toEqual({
      ...profile,
      avatarUrl: null,
    });

    expect(mockDispatch).toHaveBeenCalledTimes(2);
  });

  it('throws with the backend message when profile update fails', async () => {
    const mockDispatch = jest.fn().mockResolvedValue({
      error: { status: 400, data: { message: 'Invalid profile update' } },
    });

    const repository = new HttpProfileRepository(mockDispatch as never);

    await expect(
      repository.updateName('mock-user-1', { firstname: 'A', lastname: 'B' }, MOCK_CURRENT_PROFILE),
    ).rejects.toThrow('Invalid profile update');
  });

  it('updates the cached profile after a successful name change', async () => {
    const mockDispatch = jest.fn().mockResolvedValue({});
    const upsertQueryDataSpy = jest.spyOn(profileApi.util, 'upsertQueryData');
    const repository = new HttpProfileRepository(mockDispatch as never);

    await expect(
      repository.updateName(
        'mock-user-1',
        { firstname: 'Jordan', lastname: 'Miles' },
        MOCK_CURRENT_PROFILE,
      ),
    ).resolves.toEqual({
      ...MOCK_CURRENT_PROFILE,
      firstname: 'Jordan',
      lastname: 'Miles',
    });

    expect(upsertQueryDataSpy).toHaveBeenCalledWith('getProfile', 'mock-user-1', {
      ...MOCK_CURRENT_PROFILE,
      firstname: 'Jordan',
      lastname: 'Miles',
    });
  });

  it('throws with the backend message when avatar update fails', async () => {
    const mockDispatch = jest.fn().mockResolvedValue({
      error: { status: 400, data: { message: 'Unsupported image format' } },
    });

    const repository = new HttpProfileRepository(mockDispatch as never);

    await expect(
      repository.updateAvatar('mock-user-1', {
        uri: 'file:///local/avatar.gif',
        name: 'avatar.gif',
        type: 'image/gif',
      }),
    ).rejects.toThrow('Unsupported image format');
  });

  it('throws with the backend message when role update fails', async () => {
    const mockDispatch = jest.fn().mockResolvedValue({
      error: { status: 400, data: { message: 'Invalid user role' } },
    });

    const repository = new HttpProfileRepository(mockDispatch as never);

    await expect(
      repository.updateRole('mock-user-1', { role: 'parking_owner' }, MOCK_CURRENT_PROFILE),
    ).rejects.toThrow('Invalid user role');
  });

  it('updates the role and returns the patched profile', async () => {
    const mockDispatch = jest.fn().mockResolvedValue({});
    const repository = new HttpProfileRepository(mockDispatch as never);

    await expect(
      repository.updateRole('mock-user-1', { role: 'normal_user' }, MOCK_CURRENT_PROFILE),
    ).resolves.toEqual({
      ...MOCK_CURRENT_PROFILE,
      role: 'normal_user',
    });
  });

  it('updates the cached profile after a successful role change', async () => {
    const mockDispatch = jest.fn().mockResolvedValue({});
    const upsertQueryDataSpy = jest.spyOn(profileApi.util, 'upsertQueryData');
    const repository = new HttpProfileRepository(mockDispatch as never);

    await expect(
      repository.updateRole('mock-user-1', { role: 'normal_user' }, MOCK_CURRENT_PROFILE),
    ).resolves.toEqual({
      ...MOCK_CURRENT_PROFILE,
      role: 'normal_user',
    });

    expect(upsertQueryDataSpy).toHaveBeenCalledWith('getProfile', 'mock-user-1', {
      ...MOCK_CURRENT_PROFILE,
      role: 'normal_user',
    });
  });

  it('updates the avatar and returns the refreshed profile', async () => {
    const refreshedProfile = {
      id: 'mock-user-1',
      email: 'test@parkly.app',
      firstname: 'Alex',
      lastname: 'Rivera',
      role: 'parking_owner' as const,
      photoId: 'avatar-photo-1',
      avatarUrl: null,
      createdAt: '2023-04-21T08:30:00Z',
    };
    const refreshedProfileWithAvatar = {
      ...refreshedProfile,
      avatarUrl: 'https://cdn.parkly.test/avatar.png',
    };
    const mockDispatch = jest
      .fn()
      .mockResolvedValueOnce({})
      .mockResolvedValueOnce({ data: refreshedProfile })
      .mockResolvedValueOnce({ data: 'https://cdn.parkly.test/avatar.png' });

    const repository = new HttpProfileRepository(mockDispatch as never);

    await expect(
      repository.updateAvatar('mock-user-1', {
        uri: 'file:///local/avatar.png',
        name: 'avatar.png',
        type: 'image/png',
      }),
    ).resolves.toEqual(refreshedProfileWithAvatar);

    expect(mockDispatch).toHaveBeenCalledTimes(4);
  });
});

describe('MockProfileRepository', () => {
  let repository: MockProfileRepository;

  beforeEach(() => {
    repository = new MockProfileRepository();
    jest.useFakeTimers();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('returns the seeded mock profile', async () => {
    const profilePromise = repository.getProfile('mock-user-1');

    await jest.runAllTimersAsync();

    await expect(profilePromise).resolves.toMatchObject({
      firstname: 'Alex',
      lastname: 'Rivera',
      email: 'test@parkly.app',
      role: 'parking_owner',
    });
  });

  it('returns the seeded mock profile with the requested fallback user id', async () => {
    const profilePromise = repository.getProfile('another-user');

    await jest.runAllTimersAsync();

    await expect(profilePromise).resolves.toMatchObject({
      id: 'another-user',
      firstname: 'Alex',
      lastname: 'Rivera',
    });
  });

  it('persists updated names', async () => {
    const updatePromise = repository.updateName(
      'mock-user-1',
      { firstname: 'Jordan', lastname: 'Miles' },
      MOCK_CURRENT_PROFILE,
    );

    await jest.runAllTimersAsync();
    await expect(updatePromise).resolves.toMatchObject({
      firstname: 'Jordan',
      lastname: 'Miles',
    });

    const profilePromise = repository.getProfile('mock-user-1');
    await jest.runAllTimersAsync();

    await expect(profilePromise).resolves.toMatchObject({
      firstname: 'Jordan',
      lastname: 'Miles',
    });
  });

  it('rejects invalid names', async () => {
    const updatePromise = repository.updateName(
      'mock-user-1',
      { firstname: 'J', lastname: 'Miles' },
      MOCK_CURRENT_PROFILE,
    );

    const expectation = expect(updatePromise).rejects.toThrow(
      'First name must be at least 2 characters',
    );

    await jest.runAllTimersAsync();
    await expectation;
  });

  it('persists updated avatar images', async () => {
    const updatePromise = repository.updateAvatar('mock-user-1', {
      uri: 'file:///local/avatar.png',
      name: 'avatar.png',
      type: 'image/png',
    });

    await jest.runAllTimersAsync();
    await expect(updatePromise).resolves.toMatchObject({
      avatarUrl: 'file:///local/avatar.png',
    });

    const profilePromise = repository.getProfile('mock-user-1');
    await jest.runAllTimersAsync();

    await expect(profilePromise).resolves.toMatchObject({
      avatarUrl: 'file:///local/avatar.png',
    });
  });

  it('rejects missing avatar images', async () => {
    const updatePromise = repository.updateAvatar('mock-user-1', {
      uri: '   ',
    });

    const expectation = expect(updatePromise).rejects.toThrow('Avatar image is required');

    await jest.runAllTimersAsync();
    await expectation;
  });

  it('persists updated roles', async () => {
    const updatePromise = repository.updateRole(
      'mock-user-1',
      { role: 'normal_user' },
      MOCK_CURRENT_PROFILE,
    );

    await jest.runAllTimersAsync();
    await expect(updatePromise).resolves.toMatchObject({
      role: 'normal_user',
    });

    const profilePromise = repository.getProfile('mock-user-1');
    await jest.runAllTimersAsync();

    await expect(profilePromise).resolves.toMatchObject({
      role: 'normal_user',
    });
  });
});
