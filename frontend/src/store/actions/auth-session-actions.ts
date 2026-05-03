import { createAction } from '@reduxjs/toolkit';

import type { AuthSession } from '@/services/auth/types';

export const sessionRefreshed = createAction<AuthSession>('auth/sessionRefreshed');
export const sessionExpired = createAction('auth/sessionExpired');
