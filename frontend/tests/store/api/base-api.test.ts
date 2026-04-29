import { prefixApiUrl } from '@/store/api/base-api';

describe('base API path prefixing', () => {
  it('prefixes relative backend paths with the live /api namespace', () => {
    expect(prefixApiUrl('/auth/register', 'http://localhost:8080')).toBe('/api/auth/register');
    expect(prefixApiUrl('parkings', 'http://localhost:8080')).toBe('/api/parkings');
  });

  it('does not duplicate the prefix when it is already present', () => {
    expect(prefixApiUrl('/api/auth/register', 'http://localhost:8080')).toBe('/api/auth/register');
  });

  it('does not add the path prefix when the base URL already includes it', () => {
    expect(prefixApiUrl('/auth/register', 'http://localhost:8080/api')).toBe('/auth/register');
  });

  it('leaves absolute URLs unchanged', () => {
    expect(prefixApiUrl('https://example.com/auth/register', 'http://localhost:8080')).toBe(
      'https://example.com/auth/register',
    );
  });
});
