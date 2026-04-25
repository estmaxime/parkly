import { Feather } from '@expo/vector-icons';
import { Redirect, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useEffect, useMemo, useState } from 'react';
import { Pressable, ScrollView, Text, TextInput, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import {
  AdminUserRow,
  type DeleteMode,
  DeleteUserModal,
  EmptyUsersState,
  ErrorUsersState,
  FilterChip,
  getErrorMessage,
  LoadingUsersState,
  PAGE_LIMIT,
  SCREEN_BG,
  USER_FILTERS,
  type UserFilter,
} from '@/components/admin/admin-users';
import {
  type AdminUser,
  deleteAdminUser,
  getAdminUsers,
  type GetAdminUsersParams,
} from '@/services/admin';
import { useAppSelector } from '@/store/hooks';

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
