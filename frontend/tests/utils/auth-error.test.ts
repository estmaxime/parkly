import type { FieldValues, UseFormSetError } from 'react-hook-form';

import { applyAuthFieldErrors, getAuthErrorDetails, getAuthErrorTitle } from '@/utils/auth-error';
import type { NormalizedError } from '@/utils/error';

type AuthFields = {
  email: string;
  firstName: string;
  password: string;
};

describe('auth error helpers', () => {
  it.each([
    [null, 'Fallback'],
    [{ status: 401, message: 'Unauthorized' }, 'Check your credentials'],
    [{ status: 409, message: 'Conflict' }, 'Account already exists'],
    [{ status: 400, message: 'Bad request' }, 'Check the highlighted fields'],
    [{ status: 422, message: 'Validation failed' }, 'Check the highlighted fields'],
    [{ status: 500, message: 'Server failed' }, 'Server is unavailable'],
    [{ status: 499, message: 'Client closed' }, 'Fallback'],
    [{ code: 'FETCH_ERROR', message: 'Fetch failed' }, 'Connection problem'],
    [{ code: 'TIMEOUT_ERROR', message: 'Timed out' }, 'Connection problem'],
    [{ status: 418, message: 'Teapot' }, 'Fallback'],
  ] satisfies [NormalizedError | null, string][])(
    'returns the expected title for %#',
    (error, title) => {
      expect(getAuthErrorTitle(error, 'Fallback')).toBe(title);
    },
  );

  it('formats field error details with aliases, readable labels, and de-duplication', () => {
    expect(getAuthErrorDetails<AuthFields>(null, {})).toEqual([]);
    expect(getAuthErrorDetails<AuthFields>({ message: 'No fields' }, {})).toEqual([]);

    expect(
      getAuthErrorDetails<AuthFields>(
        {
          message: 'Validation failed',
          fieldErrors: {
            email_address: 'Use a valid email',
            first_name: 'Required',
            firstName: 'Required',
            profile_name: 'Required',
          },
        },
        {
          email: ['email_address', 'email-address'],
          firstName: ['first_name'],
          password: undefined,
        },
      ),
    ).toEqual(['Email: Use a valid email', 'First name: Required', 'profile name: Required']);
  });

  it('applies mapped server field errors to react-hook-form', () => {
    const setError = jest.fn<void, Parameters<UseFormSetError<AuthFields>>>();

    applyAuthFieldErrors<AuthFields>(
      {
        message: 'Validation failed',
        fieldErrors: {
          email_address: 'Use a valid email',
          ignored: 'No matching field',
          password: 'Too short',
        },
      },
      {
        email: ['email_address'],
        password: [],
      },
      setError as UseFormSetError<AuthFields>,
    );

    expect(setError).toHaveBeenCalledTimes(2);
    expect(setError).toHaveBeenNthCalledWith(1, 'email', {
      message: 'Use a valid email',
      type: 'server',
    });
    expect(setError).toHaveBeenNthCalledWith(2, 'password', {
      message: 'Too short',
      type: 'server',
    });
  });

  it('does nothing when there are no field errors to apply', () => {
    const setError = jest.fn<void, Parameters<UseFormSetError<FieldValues>>>();

    applyAuthFieldErrors({ message: 'No fields' }, {}, setError);

    expect(setError).not.toHaveBeenCalled();
  });
});
