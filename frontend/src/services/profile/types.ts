export type ProfileRole = 'normal_user' | 'parking_owner' | 'admin';

export interface ProfileUser {
  id: string;
  email: string;
  firstname: string;
  lastname: string;
  role: ProfileRole;
  photoId: string | null;
  avatarUrl: string | null;
  createdAt: string | null;
}

export interface UpdateProfileNameInput {
  firstname: string;
  lastname: string;
}

export interface UpdateProfileAvatarInput {
  fileName?: string | null;
  mimeType?: string | null;
  name?: string | null;
  type?: string | null;
  uri: string;
}

export interface UpdateProfileRoleInput {
  role: Extract<ProfileRole, 'normal_user' | 'parking_owner'>;
}

export interface ProfileRepository {
  getProfile(userId: string): Promise<ProfileUser>;
  updateName(
    userId: string,
    input: UpdateProfileNameInput,
    currentProfile: ProfileUser,
  ): Promise<ProfileUser>;
  updateAvatar(userId: string, input: UpdateProfileAvatarInput): Promise<ProfileUser>;
  updateRole(
    userId: string,
    input: UpdateProfileRoleInput,
    currentProfile: ProfileUser,
  ): Promise<ProfileUser>;
}
