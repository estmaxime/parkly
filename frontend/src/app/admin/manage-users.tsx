import { Feather, MaterialCommunityIcons } from '@expo/vector-icons';
import { Redirect, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useEffect, useMemo, useState } from 'react';
import {
  ActivityIndicator,
  Image,
  Modal,
  Pressable,
  ScrollView,
  Text,
  TextInput,
  View,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { ParklyTheme } from '@/constants/theme';
import {
  type AdminUser,
  deleteAdminUser,
  getAdminUsers,
  type GetAdminUsersParams,
} from '@/services/admin';
import type { AuthUserRole } from '@/services/auth/types';
import { useAppSelector } from '@/store/hooks';

const PAGE_LIMIT = 50;
const SCREEN_BG = '#06280D';
const DANGER_RED = '#FF1717';
const DANGER_BG = '#210606';

type UserFilter = 'all' | 'drivers' | 'owners';
type DeleteMode = 'userOnly' | 'userWithListings';

const USER_FILTERS: { key: UserFilter; label: string; role?: AuthUserRole }[] = [
  { key: 'all', label: 'All' },
  { key: 'drivers', label: 'Drivers', role: 'normal_user' },
  { key: 'owners', label: 'Owners', role: 'parking_owner' },
];

function getDisplayName(user: AdminUser): string {
  return `${user.firstname} ${user.lastname}`.trim() || user.email;
}

function getRoleLabel(role: AuthUserRole): string {
  if (role === 'parking_owner') {
    return 'HOST';
  }

  if (role === 'admin') {
    return 'ADMIN';
  }

  return 'DRIVER';
}

function getErrorMessage(error: unknown, fallback: string): string {
  return error instanceof Error && error.message ? error.message : fallback;
}

function UserAvatar({ size = 48, user }: { size?: number; user: AdminUser }) {
  if (user.avatarUrl) {
    return (
      <Image
        accessibilityIgnoresInvertColors
        className="rounded-full border border-parkly-surface-border bg-white"
        source={{ uri: user.avatarUrl }}
        style={{ height: size, width: size }}
      />
    );
  }

  return (
    <View
      className="items-center justify-center rounded-full border border-parkly-surface-border bg-parkly-input-bg"
      style={{ height: size, width: size }}
    >
      <Feather name="user" size={Math.round(size * 0.38)} color="#9AA79F" />
    </View>
  );
}

function FilterChip({
  isActive,
  label,
  onPress,
  testID,
}: {
  isActive: boolean;
  label: string;
  onPress: () => void;
  testID: string;
}) {
  return (
    <Pressable
      testID={testID}
      accessibilityRole="button"
      accessibilityState={{ selected: isActive }}
      className={`h-9 items-center justify-center rounded-full px-5 ${
        isActive ? 'bg-parkly-accent' : 'border border-parkly-surface-border bg-parkly-input-bg'
      }`}
      onPress={onPress}
      style={
        isActive
          ? {
              shadowColor: ParklyTheme.accent,
              shadowOffset: { width: 0, height: 0 },
              shadowOpacity: 0.3,
              shadowRadius: 10,
              elevation: 4,
            }
          : undefined
      }
    >
      <Text
        className={`text-[14px] ${isActive ? 'font-bold text-parkly-accent-text' : 'font-medium text-parkly-text-secondary'}`}
      >
        {label}
      </Text>
    </Pressable>
  );
}

function AdminUserRow({
  onDeletePress,
  user,
}: {
  onDeletePress: (user: AdminUser) => void;
  user: AdminUser;
}) {
  return (
    <View
      testID={`admin-user-row-${user.id}`}
      className="mb-2 w-full flex-row items-center justify-between rounded-[12px] p-3"
    >
      <View className="min-w-0 flex-1 flex-row items-center">
        <UserAvatar user={user} />

        <View className="ml-4 min-w-0 flex-1">
          <Text
            className="text-[16px] font-semibold leading-6 text-parkly-text-primary"
            numberOfLines={1}
          >
            {getDisplayName(user)}
          </Text>
          <Text
            className="text-[12px] font-medium leading-4 text-parkly-text-secondary"
            numberOfLines={1}
          >
            {user.email}
          </Text>
        </View>
      </View>

      <Pressable
        testID={`admin-delete-user-${user.id}`}
        accessibilityLabel={`Delete ${getDisplayName(user)}`}
        accessibilityRole="button"
        className="ml-3 flex-row items-center rounded-[8px] px-[13px] py-[7px]"
        onPress={() => onDeletePress(user)}
        style={{ backgroundColor: DANGER_BG }}
      >
        <Feather name="trash-2" size={12} color={DANGER_RED} />
        <Text className="ml-1 text-[12px] font-semibold leading-4" style={{ color: DANGER_RED }}>
          Delete
        </Text>
      </Pressable>
    </View>
  );
}

function EmptyUsersState() {
  return (
    <View
      testID="admin-users-empty"
      className="min-h-[520px] items-center justify-center px-8 pb-20"
    >
      <View className="mb-6 size-24 items-center justify-center rounded-full bg-parkly-input-bg">
        <MaterialCommunityIcons name="account-off-outline" size={42} color="#9AA79F" />
      </View>
      <Text className="text-center text-[20px] font-bold leading-7 text-parkly-text-primary">
        No users found
      </Text>
      <Text className="max-w-[310px] text-center text-[16px] leading-6 text-parkly-text-secondary">
        When users register, they will appear here.
      </Text>
    </View>
  );
}

function LoadingUsersState() {
  return (
    <View className="min-h-[420px] items-center justify-center">
      <ActivityIndicator testID="admin-users-loading" color={ParklyTheme.accent} />
    </View>
  );
}

function ErrorUsersState({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <View className="min-h-[420px] items-center justify-center px-8">
      <Text
        testID="admin-users-error"
        className="text-center text-[14px] text-parkly-text-secondary"
      >
        {message}
      </Text>
      <Pressable
        accessibilityRole="button"
        className="mt-4 rounded-full bg-parkly-accent px-5 py-2"
        onPress={onRetry}
      >
        <Text className="text-[14px] font-bold text-parkly-accent-text">Retry</Text>
      </Pressable>
    </View>
  );
}

function DeleteModeOption({
  description,
  isSelected,
  onPress,
  testID,
  title,
}: {
  description: string;
  isSelected: boolean;
  onPress: () => void;
  testID: string;
  title: string;
}) {
  return (
    <Pressable
      testID={testID}
      accessibilityRole="radio"
      accessibilityState={{ checked: isSelected }}
      className="w-full flex-row items-start rounded-[12px] border p-[13px]"
      onPress={onPress}
      style={{
        backgroundColor: ParklyTheme.inputBackground,
        borderColor: isSelected ? '#A8B4AD' : '#6D7D73',
      }}
    >
      <View className="h-[22px] justify-center">
        <View
          className="size-[16px] items-center justify-center rounded-full border"
          style={{ borderColor: isSelected ? ParklyTheme.accent : '#A8B4AD' }}
        >
          {isSelected ? <View className="size-[8px] rounded-full bg-parkly-accent" /> : null}
        </View>
      </View>

      <View className="ml-3 min-w-0 flex-1">
        <Text className="text-[14px] font-semibold leading-5 text-parkly-text-primary">
          {title}
        </Text>
        <Text className="mt-[3px] text-[11px] leading-[14px] text-parkly-text-secondary">
          {description}
        </Text>
      </View>
    </Pressable>
  );
}

function DeleteUserModal({
  deleteMode,
  errorMessage,
  isDeleting,
  onCancel,
  onConfirm,
  onModeChange,
  user,
}: {
  deleteMode: DeleteMode;
  errorMessage: string | null;
  isDeleting: boolean;
  onCancel: () => void;
  onConfirm: () => void;
  onModeChange: (mode: DeleteMode) => void;
  user: AdminUser | null;
}) {
  return (
    <Modal animationType="fade" onRequestClose={onCancel} transparent visible={user != null}>
      <View
        testID="admin-delete-user-modal"
        className="flex-1 items-center justify-center px-4"
        style={{ backgroundColor: 'rgba(6, 40, 13, 0.94)' }}
      >
        {user ? (
          <View
            className="w-full max-w-[384px] rounded-[16px] border bg-[#06280D] p-px"
            style={{
              borderColor: '#A8B4AD',
              shadowColor: '#000000',
              shadowOffset: { width: 0, height: 25 },
              shadowOpacity: 0.25,
              shadowRadius: 50,
              elevation: 10,
            }}
          >
            <Pressable
              testID="admin-delete-modal-close"
              accessibilityLabel="Close delete user confirmation"
              accessibilityRole="button"
              className="absolute right-4 top-4 z-10 size-8 items-center justify-center"
              disabled={isDeleting}
              onPress={onCancel}
            >
              <Feather name="x" size={18} color="#A8B4AD" />
            </Pressable>

            <View className="h-6 items-center justify-center pt-3">
              <View className="h-1 w-10 rounded-full bg-[#A8B4AD]" />
            </View>

            <View className="gap-5 px-6 pb-6 pt-2">
              <View className="items-center">
                <View className="size-14 items-center justify-center rounded-full border-2 border-parkly-accent">
                  <Feather name="alert-triangle" size={28} color={ParklyTheme.accent} />
                </View>
              </View>

              <View className="items-center gap-2">
                <Text className="text-center text-[20px] font-bold leading-7 tracking-[-0.5px] text-parkly-text-primary">
                  Delete user?
                </Text>
                <Text className="max-w-[296px] text-center text-[12px] font-medium leading-[19.5px] text-parkly-text-secondary">
                  This action cannot be undone. This will permanently remove the user account and
                  associated data.
                </Text>
              </View>

              <View className="w-full flex-row items-center rounded-[12px] border border-white/10 bg-[#08240F] px-[13px] py-[13px]">
                <UserAvatar size={40} user={user} />

                <View className="ml-3 min-w-0 flex-1">
                  <Text
                    className="text-[14px] font-semibold leading-5 text-parkly-text-primary"
                    numberOfLines={1}
                  >
                    {getDisplayName(user)}
                  </Text>
                  <Text
                    className="text-[12px] leading-4 text-parkly-text-secondary"
                    numberOfLines={1}
                  >
                    {user.email}
                  </Text>
                </View>

                <View className="ml-3 rounded border border-[#A8B4AD] px-[9px] py-[2px]">
                  <Text className="text-[10px] font-bold uppercase tracking-[0.5px] text-parkly-text-secondary">
                    {getRoleLabel(user.role)}
                  </Text>
                </View>
              </View>

              <View className="gap-3">
                <DeleteModeOption
                  testID="admin-delete-user-only-option"
                  description="Keep listings active but remove user access. Listings will need to be reassigned."
                  isSelected={deleteMode === 'userOnly'}
                  onPress={() => onModeChange('userOnly')}
                  title="Delete user only"
                />
                <DeleteModeOption
                  testID="admin-delete-user-listings-option"
                  description="Remove user and all associated parking spots from the platform permanently."
                  isSelected={deleteMode === 'userWithListings'}
                  onPress={() => onModeChange('userWithListings')}
                  title="Delete user + listings"
                />
              </View>

              {errorMessage ? (
                <Text
                  testID="admin-delete-user-error"
                  className="text-center text-[12px] font-medium text-parkly-error"
                >
                  {errorMessage}
                </Text>
              ) : null}

              <View className="flex-row gap-3 pt-1">
                <Pressable
                  testID="admin-delete-cancel"
                  accessibilityRole="button"
                  className="h-16 flex-1 items-center justify-center rounded-[12px] border"
                  disabled={isDeleting}
                  onPress={onCancel}
                  style={{ borderColor: '#A8B4AD', opacity: isDeleting ? 0.55 : 1 }}
                >
                  <Text className="text-[14px] font-semibold text-parkly-accent">Cancel</Text>
                </Pressable>

                <Pressable
                  testID="admin-delete-confirm"
                  accessibilityRole="button"
                  className="h-16 flex-1 flex-row items-center justify-center rounded-[12px] px-4"
                  disabled={isDeleting}
                  onPress={onConfirm}
                  style={{
                    backgroundColor: DANGER_RED,
                    opacity: isDeleting ? 0.7 : 1,
                    shadowColor: DANGER_RED,
                    shadowOffset: { width: 0, height: 0 },
                    shadowOpacity: 0.4,
                    shadowRadius: 20,
                    elevation: 6,
                  }}
                >
                  <Feather name="trash-2" size={14} color="#FFFFFF" />
                  <Text className="ml-4 text-center text-[14px] font-bold leading-5 text-white">
                    {isDeleting ? 'Deleting...' : 'Delete\nAccount'}
                  </Text>
                </Pressable>
              </View>
            </View>
          </View>
        ) : null}
      </View>
    </Modal>
  );
}

export default function AdminManageUsersScreen() {
  const router = useRouter();
  const isAdmin = useAppSelector((state) => state.auth.user?.role === 'admin');
  const [activeFilter, setActiveFilter] = useState<UserFilter>('all');
  const [search, setSearch] = useState('');
  const [users, setUsers] = useState<AdminUser[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<AdminUser | null>(null);
  const [deleteMode, setDeleteMode] = useState<DeleteMode>('userOnly');
  const [deleteError, setDeleteError] = useState<string | null>(null);
  const [isDeleting, setIsDeleting] = useState(false);

  const activeRole = useMemo(
    () => USER_FILTERS.find((filter) => filter.key === activeFilter)?.role,
    [activeFilter],
  );

  const requestParams = useMemo<GetAdminUsersParams>(
    () => ({
      limit: PAGE_LIMIT,
      offset: 0,
      ...(activeRole ? { role: activeRole } : {}),
      ...(search.trim() ? { search: search.trim() } : {}),
    }),
    [activeRole, search],
  );

  const loadUsers = useCallback(async () => {
    if (!isAdmin) {
      return;
    }

    setIsLoading(true);
    setErrorMessage(null);

    try {
      const nextUsers = await getAdminUsers(requestParams);
      setUsers(nextUsers);
    } catch (error) {
      setErrorMessage(getErrorMessage(error, 'Users could not be loaded.'));
    } finally {
      setIsLoading(false);
    }
  }, [isAdmin, requestParams]);

  useEffect(() => {
    let isCancelled = false;

    async function run() {
      if (!isAdmin) {
        return;
      }

      setIsLoading(true);
      setErrorMessage(null);

      try {
        const nextUsers = await getAdminUsers(requestParams);
        if (!isCancelled) {
          setUsers(nextUsers);
        }
      } catch (error) {
        if (!isCancelled) {
          setErrorMessage(getErrorMessage(error, 'Users could not be loaded.'));
        }
      } finally {
        if (!isCancelled) {
          setIsLoading(false);
        }
      }
    }

    void run();

    return () => {
      isCancelled = true;
    };
  }, [isAdmin, requestParams]);

  const openDeleteModal = (user: AdminUser) => {
    setDeleteTarget(user);
    setDeleteMode('userOnly');
    setDeleteError(null);
  };

  const closeDeleteModal = () => {
    if (isDeleting) {
      return;
    }

    setDeleteTarget(null);
    setDeleteError(null);
  };

  const confirmDelete = async () => {
    if (!deleteTarget) {
      return;
    }

    setIsDeleting(true);
    setDeleteError(null);

    try {
      await deleteAdminUser(deleteTarget.id);
      setUsers((currentUsers) => currentUsers.filter((user) => user.id !== deleteTarget.id));
      setDeleteTarget(null);
    } catch (error) {
      setDeleteError(getErrorMessage(error, 'User could not be deleted.'));
    } finally {
      setIsDeleting(false);
    }
  };

  if (!isAdmin) {
    return <Redirect href="/profile" />;
  }

  const hasUsers = users.length > 0;

  return (
    <SafeAreaView
      testID="admin-manage-users-screen"
      className="flex-1"
      edges={['top']}
      style={{ backgroundColor: SCREEN_BG }}
    >
      <StatusBar style="light" />

      <View className="h-[73px] justify-center border-b border-parkly-surface-border px-4">
        <Pressable
          testID="admin-manage-users-back"
          accessibilityLabel="Go back"
          accessibilityRole="button"
          className="z-10 size-12 items-center justify-center rounded-full"
          onPress={() => router.back()}
        >
          <Feather name="arrow-left" size={22} color="#FFFFFF" />
        </Pressable>
        <Text
          className="absolute left-16 right-16 text-center text-[18px] font-bold leading-[23px] tracking-[-0.45px] text-parkly-text-primary"
          pointerEvents="none"
        >
          Users
        </Text>
      </View>

      <ScrollView
        keyboardShouldPersistTaps="handled"
        showsVerticalScrollIndicator={false}
        contentContainerStyle={{ paddingBottom: 56 }}
      >
        <View className="px-4 pt-4">
          <View className="h-[46px] flex-row items-center rounded-[12px] border border-parkly-input-border bg-parkly-input-bg px-3">
            <Feather name="search" size={18} color="#9AA79F" />
            <TextInput
              testID="admin-users-search"
              autoCapitalize="none"
              autoCorrect={false}
              className="ml-3 min-w-0 flex-1 p-0 text-[14px] text-parkly-text-primary"
              onChangeText={setSearch}
              placeholder="Search users..."
              placeholderTextColor="#9AA79F"
              returnKeyType="search"
              value={search}
            />
          </View>

          <ScrollView
            horizontal
            showsHorizontalScrollIndicator={false}
            className="mt-4"
            contentContainerStyle={{ gap: 8, paddingBottom: 4 }}
          >
            {USER_FILTERS.map((filter) => (
              <FilterChip
                key={filter.key}
                testID={`admin-users-filter-${filter.key}`}
                isActive={activeFilter === filter.key}
                label={filter.label}
                onPress={() => setActiveFilter(filter.key)}
              />
            ))}
          </ScrollView>
        </View>

        {isLoading ? (
          <LoadingUsersState />
        ) : errorMessage ? (
          <ErrorUsersState message={errorMessage} onRetry={loadUsers} />
        ) : hasUsers ? (
          <View className="mt-[22px] px-2">
            {users.map((user) => (
              <AdminUserRow key={user.id} onDeletePress={openDeleteModal} user={user} />
            ))}
          </View>
        ) : (
          <EmptyUsersState />
        )}
      </ScrollView>

      <DeleteUserModal
        deleteMode={deleteMode}
        errorMessage={deleteError}
        isDeleting={isDeleting}
        onCancel={closeDeleteModal}
        onConfirm={confirmDelete}
        onModeChange={setDeleteMode}
        user={deleteTarget}
      />
    </SafeAreaView>
  );
}
