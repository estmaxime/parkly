import type { FieldPath, FieldValues, UseFormSetError } from 'react-hook-form';

import type { NormalizedError } from '@/utils/error';

const FIELD_LABELS: Record<string, string> = {
  confirmPassword: 'Confirm password',
  email: 'Email',
  firstname: 'First name',
  firstName: 'First name',
  fullName: 'Full name',
  lastname: 'Last name',
  lastName: 'Last name',
  password: 'Password',
};

type FieldAliases<TFieldValues extends FieldValues> = Partial<
  Record<FieldPath<TFieldValues>, readonly string[]>
>;

function normalizeKey(value: string): string {
  return value.replace(/[^a-zA-Z0-9]/g, '').toLowerCase();
}

function getFieldLabel(field: string): string {
  return FIELD_LABELS[field] ?? field.replace(/_/g, ' ');
}

function buildFieldLookup<TFieldValues extends FieldValues>(aliases: FieldAliases<TFieldValues>) {
  const lookup = new Map<string, FieldPath<TFieldValues>>();

  (Object.entries(aliases) as [FieldPath<TFieldValues>, readonly string[] | undefined][]).forEach(
    ([field, fieldAliases]) => {
      lookup.set(normalizeKey(field), field);

      fieldAliases?.forEach((alias) => {
        lookup.set(normalizeKey(alias), field);
      });
    },
  );

  return lookup;
}

export function getAuthErrorTitle(error: NormalizedError | null, fallback: string): string {
  if (!error) return fallback;

  if (error.status === 401) {
    return 'Check your credentials';
  }

  if (error.status === 409) {
    return 'Account already exists';
  }

  if (error.status === 422 || error.status === 400) {
    return 'Check the highlighted fields';
  }

  if (error.status != null && error.status >= 500) {
    return 'Server is unavailable';
  }

  if (error.code === 'FETCH_ERROR' || error.code === 'TIMEOUT_ERROR') {
    return 'Connection problem';
  }

  return fallback;
}

export function getAuthErrorDetails<TFieldValues extends FieldValues>(
  error: NormalizedError | null,
  aliases: FieldAliases<TFieldValues>,
): string[] {
  if (!error?.fieldErrors) return [];

  const lookup = buildFieldLookup(aliases);

  return Object.entries(error.fieldErrors)
    .map(([field, message]) => {
      const mappedField = lookup.get(normalizeKey(field)) ?? field;
      return `${getFieldLabel(mappedField)}: ${message}`;
    })
    .filter((message, index, all) => all.indexOf(message) === index);
}

export function applyAuthFieldErrors<TFieldValues extends FieldValues>(
  error: NormalizedError,
  aliases: FieldAliases<TFieldValues>,
  setError: UseFormSetError<TFieldValues>,
): void {
  if (!error.fieldErrors) return;

  const lookup = buildFieldLookup(aliases);

  Object.entries(error.fieldErrors).forEach(([field, message]) => {
    const mappedField = lookup.get(normalizeKey(field));

    if (!mappedField) {
      return;
    }

    setError(mappedField, {
      type: 'server',
      message,
    });
  });
}
