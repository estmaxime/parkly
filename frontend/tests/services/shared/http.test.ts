import { resolveBackendUrl } from '@/services/shared/http';

describe('resolveBackendUrl', () => {
  it('keeps /api-prefixed paths stable when the base URL already includes /api', () => {
    expect(resolveBackendUrl('/api/chat/ws', 'http://localhost:8080/api').toString()).toBe(
      'http://localhost:8080/api/chat/ws',
    );
  });

  it('resolves root-style paths under the /api base path when needed', () => {
    expect(resolveBackendUrl('/users/123', 'http://localhost:8080/api').toString()).toBe(
      'http://localhost:8080/api/users/123',
    );
  });

  it('keeps root /api paths working when the base URL is the bare host', () => {
    expect(resolveBackendUrl('/api/users/123', 'http://localhost:8080').toString()).toBe(
      'http://localhost:8080/api/users/123',
    );
  });

  it('resolves relative paths under the /api base path', () => {
    expect(resolveBackendUrl('auth/login', 'http://localhost:8080/api').toString()).toBe(
      'http://localhost:8080/api/auth/login',
    );
  });
});
