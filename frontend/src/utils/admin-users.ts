import type { AdminUser } from '@/services/admin';
import type { AuthUserRole } from '@/services/auth/types';

export function getDisplayName(user: AdminUser): string {
  return `${user.firstname} ${user.lastname}`.trim() || user.email;
}

export function getRoleLabel(role: AuthUserRole): string {
  if (role === 'parking_owner') {
    return 'HOST';
  }

  if (role === 'admin') {
    return 'ADMIN';
  }

  return 'DRIVER';
}

export function getErrorMessage(error: unknown, fallback: string): string {
  return error instanceof Error && error.message ? error.message : fallback;
}
