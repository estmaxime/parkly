export interface LoginInput {
  email: string;
  password: string;
}

export interface LoginRequest extends LoginInput {
  device_id: string;
}

export interface RegisterInput {
  firstname: string;
  lastname: string;
  email: string;
  password: string;
}

export interface RegisterRequest extends RegisterInput {
  device_id: string;
}

export interface RefreshInput {
  refreshToken: string;
}

export interface RefreshRequest {
  device_id: string;
  refresh_token: string;
}

export interface LogoutRequest {
  device_id: string;
  refresh_token: string;
}

export interface GoogleOAuthLoginRequest {
  device_id: string;
  id_token: string;
}

export interface SignOutInput {
  refreshToken?: string | null;
}

export const AUTH_USER_ROLES = ['normal_user', 'parking_owner', 'admin'] as const;

export type AuthUserRole = (typeof AUTH_USER_ROLES)[number];

export function isAuthUserRole(value: unknown): value is AuthUserRole {
  return typeof value === 'string' && (AUTH_USER_ROLES as readonly string[]).includes(value);
}

export interface LoginRequestBody extends LoginInput {
  device_id: string;
}

export interface RegisterRequestBody extends RegisterInput {
  device_id: string;
  role?: 'normal_user' | 'parking_owner';
}

export interface RefreshRequestBody {
  device_id: string;
  refresh_token: string;
}

export interface LogoutRequestBody {
  device_id: string;
  refresh_token: string;
}

export interface AuthUser {
  id: string;
  email: string;
  firstname: string;
  lastname: string;
  role: AuthUserRole;
  avatarUrl?: string | null;
}

export interface AuthSession {
  user: AuthUser;
  accessToken: string;
  refreshToken: string;
}

export interface AuthTokens {
  accessToken: string;
  refreshToken: string;
  userId: string;
  role: AuthUserRole;
}

export interface ApiError {
  message: string;
  code?: string;
  status?: number;
}

export interface AuthRepository {
  signUp(input: RegisterInput): Promise<AuthSession>;
  signIn(input: LoginInput): Promise<AuthSession>;
  signInWithGoogle(): Promise<AuthSession>;
  refresh(input: RefreshInput): Promise<AuthSession>;
  signOut(input?: SignOutInput): Promise<void>;
}
