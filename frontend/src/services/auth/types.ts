export interface LoginInput {
  email: string;
  password: string;
}

export interface RegisterInput {
  full_name: string;
  email: string;
  password: string;
}

export interface RefreshInput {
  refreshToken: string;
}

export interface AuthUser {
  id: string;
  email: string;
  full_name: string;
}

export interface AuthSession {
  user: AuthUser;
  accessToken: string;
  refreshToken: string;
}

export interface ApiError {
  message: string;
  code?: string;
  status?: number;
}

export interface AuthRepository {
  signUp(input: RegisterInput): Promise<AuthSession>;
  signIn(input: LoginInput): Promise<AuthSession>;
  refresh(input: RefreshInput): Promise<AuthSession>;
  signOut(): Promise<void>;
}
