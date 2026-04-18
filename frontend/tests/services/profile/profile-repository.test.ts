import { _resetProfileRepository, getProfileRepository } from '@/services/profile';
import { HttpProfileRepository } from '@/services/profile/http-profile-repository';
import { MockProfileRepository } from '@/services/profile/mock-profile-repository';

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

describe('HttpProfileRepository', () => {
  it('throws with the backend message when profile fetch fails', async () => {
    const mockDispatch = jest.fn().mockResolvedValue({
      error: { status: 404, data: { message: 'User not found' } },
    });

    const repository = new HttpProfileRepository(mockDispatch as never);

    await expect(repository.getProfile('missing-user')).rejects.toThrow('User not found');
  });

  it('throws with the backend message when profile update fails', async () => {
    const mockDispatch = jest.fn().mockResolvedValue({
      error: { status: 400, data: { message: 'Invalid profile update' } },
    });

    const repository = new HttpProfileRepository(mockDispatch as never);

    await expect(
      repository.updateName('mock-user-1', {
        firstname: 'A',
        lastname: 'B',
      }),
    ).rejects.toThrow('Invalid profile update');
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

  it('persists updated names', async () => {
    const updatePromise = repository.updateName('mock-user-1', {
      firstname: 'Jordan',
      lastname: 'Miles',
    });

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
    const updatePromise = repository.updateName('mock-user-1', {
      firstname: 'J',
      lastname: 'Miles',
    });

    const expectation = expect(updatePromise).rejects.toThrow(
      'First name must be at least 2 characters',
    );

    await jest.runAllTimersAsync();
    await expectation;
  });
});
