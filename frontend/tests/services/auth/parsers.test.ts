import { parseAuthTokens } from '@/services/auth/parsers';

describe('auth parsers', () => {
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
});
