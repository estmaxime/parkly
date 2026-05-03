import { AppError, getFieldErrorMessages, normalizeError, toAppError } from '@/utils/error';

describe('normalizeError', () => {
  it('parses Swagger API error envelopes', () => {
    expect(
      normalizeError({
        status: 409,
        data: {
          error: 'email_exists',
          message: 'Email already exists',
        },
      }),
    ).toEqual({
      code: undefined,
      fieldErrors: undefined,
      message: 'Email already exists',
      status: 409,
    });
  });

  it('parses nested attached response envelopes', () => {
    expect(
      normalizeError({
        data: {
          attached: {
            error: 'Invalid refresh token',
          },
        },
        status: 401,
      }),
    ).toMatchObject({
      message: 'Invalid refresh token',
      status: 401,
    });
  });

  it('preserves validation field errors', () => {
    const normalized = normalizeError({
      data: {
        message: 'Validation failed',
        errors: {
          email: 'Enter a valid email address',
          password: ['Password must be at least 8 characters'],
        },
      },
      status: 400,
    });

    expect(normalized).toMatchObject({
      fieldErrors: {
        email: 'Enter a valid email address',
        password: 'Password must be at least 8 characters',
      },
      message: 'Validation failed',
      status: 400,
    });
    expect(getFieldErrorMessages(normalized)).toEqual([
      'email: Enter a valid email address',
      'password: Password must be at least 8 characters',
    ]);
  });

  it.each([
    [400, 'Some information needs to be corrected.'],
    [401, 'Sign in again to continue.'],
    [403, 'You do not have permission to perform this action.'],
    [404, 'The requested item could not be found.'],
    [409, 'This action conflicts with existing data.'],
    [422, 'Some information needs to be corrected.'],
    [500, 'The server is unavailable. Try again shortly.'],
  ])('uses a status fallback for %s responses without messages', (status, message) => {
    expect(normalizeError({ status, data: {} }, 'Fallback').message).toBe(message);
  });

  it('handles RTK Query network and parsing errors', () => {
    expect(normalizeError({ status: 'FETCH_ERROR', error: 'TypeError: Failed to fetch' })).toEqual({
      message: 'Network request failed. Check your connection and try again.',
      code: undefined,
      fieldErrors: undefined,
      status: undefined,
    });

    expect(normalizeError({ status: 'PARSING_ERROR', error: 'Unexpected token' }).message).toBe(
      'The server returned an invalid response. Try again.',
    );
  });

  it('wraps normalized values in AppError instances', () => {
    const error = toAppError({ status: 403, data: { message: 'Forbidden' } });

    expect(error).toBeInstanceOf(AppError);
    expect(error.message).toBe('Forbidden');
    expect(error.status).toBe(403);
    expect(normalizeError(error)).toMatchObject({
      message: 'Forbidden',
      status: 403,
    });
  });

  it('falls back for unknown thrown values', () => {
    expect(normalizeError(null, 'Fallback message')).toEqual({ message: 'Fallback message' });
    expect(normalizeError('').message).toBe('An unexpected error occurred');
  });
});
