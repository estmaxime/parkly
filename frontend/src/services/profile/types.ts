export type ProfileRole = 'normal_user' | 'parking_owner' | 'admin';

export interface ProfileUser {
  id: string;
  email: string;
  firstname: string;
  lastname: string;
  role: ProfileRole;
  avatarUrl: string | null;
  createdAt: string | null;
}

export interface UpdateProfileNameInput {
  firstname: string;
  lastname: string;
}

export interface ProfileRepository {
  getProfile(userId: string): Promise<ProfileUser>;
  updateName(userId: string, input: UpdateProfileNameInput): Promise<ProfileUser>;
}
