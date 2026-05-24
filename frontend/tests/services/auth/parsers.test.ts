import {
  asRecord,
  extractMessageFromResponse,
  extractStringField,
  parseAuthSession,
  parseAuthTokens,
} from '@/services/auth/parsers';

describe('auth parsers', () => {
  it('narrows records and extracts the first non-empty string field', () => {
    expect(asRecord(null)).toBeNull();
    expect(asRecord('value')).toBeNull();
    expect(asRecord({ id: 'user-1' })).toEqual({ id: 'user-1' });
    expect(extractStringField({ a: '', b: '  ', c: 'value' }, ['a', 'b', 'c'])).toBe('value');
    expect(extractStringField({ a: 1 }, ['a'])).toBeNull();
  });

  it('extracts response messages from direct and attached fields', () => {
    expect(extractMessageFromResponse(null, 'Fallback')).toBe('Fallback');
    expect(extractMessageFromResponse({}, 'Fallback')).toBe('Fallback');
    expect(extractMessageFromResponse({ error: 'Direct error' }, 'Fallback')).toBe('Direct error');
    expect(
      extractMessageFromResponse({ attached: { message: 'Attached message' } }, 'Fallback'),
    ).toBe('Attached message');
    expect(extractMessageFromResponse({ attached: { error: 'Attached error' } }, 'Fallback')).toBe(
      'Attached error',
    );
    expect(extractMessageFromResponse({ attached: {} }, 'Fallback')).toBe('Fallback');
  });

  it('parses auth sessions from direct, nested, and fallback user fields', () => {
    expect(
      parseAuthSession({
        accessToken: 'access-token',
        refreshToken: 'refresh-token',
        user: {
          ID: 'user-1',
          Email: 'user@parkly.app',
          Firstname: 'Test',
          Lastname: 'User',
          role: 'admin',
          avatar: 'avatar.jpg',
        },
      }),
    ).toEqual({
      accessToken: 'access-token',
      refreshToken: 'refresh-token',
      user: {
        id: 'user-1',
        email: 'user@parkly.app',
        firstname: 'Test',
        lastname: 'User',
        role: 'admin',
        avatarUrl: 'avatar.jpg',
      },
    });

    expect(
      parseAuthSession(
        {
          attached: {
            access_token: 'access-token',
            refresh_token: 'refresh-token',
            userId: 'user-2',
            role: 'bad-role',
          },
        },
        {
          email: 'fallback@parkly.app',
          firstname: 'Fallback',
          lastname: 'User',
          role: 'admin',
          avatarUrl: 'fallback.jpg',
        },
      ),
    ).toEqual({
      accessToken: 'access-token',
      refreshToken: 'refresh-token',
      user: {
        id: 'user-2',
        email: 'fallback@parkly.app',
        firstname: 'Fallback',
        lastname: 'User',
        role: 'normal_user',
        avatarUrl: 'fallback.jpg',
      },
    });
  });

  it('returns null for invalid auth session payloads', () => {
    expect(parseAuthSession(null)).toBeNull();
    expect(parseAuthSession({ attached: null })).toBeNull();
    expect(parseAuthSession({ access_token: 'access-token' })).toBeNull();
    expect(parseAuthSession({ access_token: 'access-token', refresh_token: 'refresh-token' })).toBe(
      null,
    );
  });

  it('parses the backend login token payload from the response envelope', () => {
    expect(
      parseAuthTokens({
        message: 'logged in successfully',
        attached: {
          access_token: 'access-token',
          refresh_token: 'refresh-token',
          user_id: 'user-1',
          role: 'admin',
        },
      }),
    ).toEqual({
      accessToken: 'access-token',
      refreshToken: 'refresh-token',
      userId: 'user-1',
      role: 'admin',
    });
  });

  it('parses token payloads from direct fields and nested user ids', () => {
    expect(
      parseAuthTokens({
        accessToken: 'access-token',
        refreshToken: 'refresh-token',
        role: 'parking_owner',
        user: {
          ID: 'user-3',
        },
      }),
    ).toEqual({
      accessToken: 'access-token',
      refreshToken: 'refresh-token',
      userId: 'user-3',
      role: 'parking_owner',
    });

    expect(
      parseAuthTokens({
        accessToken: 'access-token',
        refreshToken: 'refresh-token',
        role: 'bad-role',
        userId: 'user-4',
      }),
    ).toEqual({
      accessToken: 'access-token',
      refreshToken: 'refresh-token',
      userId: 'user-4',
      role: 'normal_user',
    });

    expect(
      parseAuthTokens({
        accessToken: 'access-token',
        refreshToken: 'refresh-token',
        userId: 'user-5',
      }),
    ).toEqual({
      accessToken: 'access-token',
      refreshToken: 'refresh-token',
      userId: 'user-5',
      role: 'normal_user',
    });
  });

  it('returns null for invalid auth token payloads', () => {
    expect(parseAuthTokens(null)).toBeNull();
    expect(parseAuthTokens({ access_token: 'access-token' })).toBeNull();
    expect(parseAuthTokens({ access_token: 'access-token', refresh_token: 'refresh-token' })).toBe(
      null,
    );
  });
});
