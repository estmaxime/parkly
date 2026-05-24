import { Feather } from '@expo/vector-icons';
import { Redirect, useFocusEffect, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useMemo, useRef, useState } from 'react';
import type { NativeScrollEvent, NativeSyntheticEvent } from 'react-native';
import { ActivityIndicator, Pressable, ScrollView, Text, TextInput, View } from 'react-native';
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
  USER_FILTERS,
  type UserFilter,
} from '@/components/admin/admin-users';
import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import {
  type AdminUser,
  deleteAdminUser,
  getAdminUsers,
  type GetAdminUsersParams,
} from '@/services/admin';
import { useAppSelector } from '@/store/hooks';
import { isNearScrollEnd } from '@/utils/scroll';

export default function AdminManageUsersScreen() {
  const { theme } = useParklyTheme();
  const router = useRouter();
  const isAdmin = useAppSelector((state) => state.auth.user?.role === 'admin');

  const [activeFilter, setActiveFilter] = useState<UserFilter>('all');
  const [search, setSearch] = useState('');
  const [users, setUsers] = useState<AdminUser[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [isLoadingMore, setIsLoadingMore] = useState(false);
  const [hasMoreUsers, setHasMoreUsers] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [loadMoreError, setLoadMoreError] = useState<string | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<AdminUser | null>(null);
  const [deleteMode, setDeleteMode] = useState<DeleteMode>('userOnly');
  const [deleteError, setDeleteError] = useState<string | null>(null);
  const [isDeleting, setIsDeleting] = useState(false);
  const isLoadingMoreRef = useRef(false);
  const loadUsersRequestIdRef = useRef(0);

  const activeRole = useMemo(
    () => USER_FILTERS.find((filter) => filter.key === activeFilter)?.role,
    [activeFilter],
  );

  const baseRequestParams = useMemo<GetAdminUsersParams>(
    () => ({
      ...(activeRole ? { role: activeRole } : {}),
      ...(search.trim() ? { search: search.trim() } : {}),
    }),
    [activeRole, search],
  );

  const loadUsers = useCallback(async () => {
    if (!isAdmin) {
      return;
    }

    const requestId = ++loadUsersRequestIdRef.current;
    setIsLoading(true);
    setErrorMessage(null);
    setLoadMoreError(null);

    try {
      const nextUsers = await getAdminUsers({
        ...baseRequestParams,
        limit: PAGE_LIMIT,
        offset: 0,
      });

      if (requestId !== loadUsersRequestIdRef.current) {
        return;
      }

      setUsers(nextUsers);
      setHasMoreUsers(nextUsers.length === PAGE_LIMIT);
    } catch (error) {
      if (requestId === loadUsersRequestIdRef.current) {
        setErrorMessage(getErrorMessage(error, 'Users could not be loaded.'));
      }
    } finally {
      if (requestId === loadUsersRequestIdRef.current) {
        setIsLoading(false);
      }
    }
  }, [baseRequestParams, isAdmin]);

  const loadMoreUsers = useCallback(async () => {
    if (!isAdmin || isLoadingMore || isLoadingMoreRef.current || !hasMoreUsers) {
      return;
    }

    isLoadingMoreRef.current = true;
    setIsLoadingMore(true);
    setLoadMoreError(null);

    try {
      const nextUsers = await getAdminUsers({
        ...baseRequestParams,
        limit: PAGE_LIMIT,
        offset: users.length,
      });

      setUsers((currentUsers) => {
        const currentIds = new Set(currentUsers.map((user) => user.id));
        const newUsers = nextUsers.filter((user) => !currentIds.has(user.id));
        return [...currentUsers, ...newUsers];
      });
      setHasMoreUsers(nextUsers.length === PAGE_LIMIT);
    } catch (error) {
      setLoadMoreError(getErrorMessage(error, 'Users could not be loaded.'));
    } finally {
      isLoadingMoreRef.current = false;
      setIsLoadingMore(false);
    }
  }, [baseRequestParams, hasMoreUsers, isAdmin, isLoadingMore, users.length]);

  const handleUsersScroll = useCallback(
    (event: NativeSyntheticEvent<NativeScrollEvent>) => {
      if (isNearScrollEnd(event.nativeEvent)) {
        void loadMoreUsers();
      }
    },
    [loadMoreUsers],
  );

  useFocusEffect(
    useCallback(() => {
      void loadUsers();
    }, [loadUsers]),
  );

  const openDeleteModal = (user: AdminUser) => {
    setDeleteTarget(user);
    setDeleteMode('userOnly');
    setDeleteError(null);
  };

  const closeDeleteModal = () => {
    /* istanbul ignore next -- delete modal close controls are disabled while deletion is in progress. */
    if (isDeleting) {
      return;
    }

    setDeleteTarget(null);
    setDeleteError(null);
  };

  const confirmDelete = async () => {
    /* istanbul ignore next -- the confirm button is only rendered when a delete target exists. */
    if (!deleteTarget) {
      return;
    }

    setIsDeleting(true);
    setDeleteError(null);

    try {
      await deleteAdminUser(deleteTarget.id, {
        deleteListingsWithBookings: deleteMode === 'userWithListings',
      });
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
      style={{ backgroundColor: theme.background }}
    >
      <StatusBar style={theme.statusBarStyle} />

      <View
        className="h-[73px] justify-center px-4"
        style={{
          backgroundColor: theme.background,
          borderBottomColor: theme.surfaceBorder,
          borderBottomWidth: 1,
        }}
      >
        <Pressable
          testID="admin-manage-users-back"
          accessibilityLabel="Go back"
          accessibilityRole="button"
          className="z-10 size-12 items-center justify-center rounded-full"
          onPress={() => router.back()}
          style={
            /* istanbul ignore next -- React Native owns visual pressed-state callbacks. */
            ({ pressed }) => ({ opacity: pressed ? 0.65 : 1 })
          }
        >
          <Feather name="arrow-left" size={22} color={theme.textPrimary} />
        </Pressable>

        <Text
          className="absolute left-16 right-16 text-center font-bold"
          pointerEvents="none"
          style={{
            color: theme.textPrimary,
            fontSize: 18,
            letterSpacing: -0.45,
            lineHeight: 23,
          }}
        >
          Users
        </Text>
      </View>

      <ScrollView
        testID="admin-users-scroll"
        keyboardShouldPersistTaps="handled"
        showsVerticalScrollIndicator={false}
        contentContainerStyle={{ paddingBottom: 56 }}
        scrollEventThrottle={16}
        onScroll={handleUsersScroll}
      >
        <View className="px-4 pt-4">
          <View
            className="h-[46px] flex-row items-center rounded-[12px] border px-3"
            style={{
              backgroundColor: theme.inputBackground,
              borderColor: theme.inputBorder,
            }}
          >
            <Feather name="search" size={18} color={theme.textSecondary} />
            <TextInput
              testID="admin-users-search"
              autoCapitalize="none"
              autoCorrect={false}
              className="ml-3 min-w-0 flex-1 p-0 text-[14px]"
              onChangeText={setSearch}
              placeholder="Search users..."
              placeholderTextColor={theme.textSecondary}
              returnKeyType="search"
              value={search}
              style={{ color: theme.textPrimary }}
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

            {isLoadingMore ? (
              <View
                testID="admin-users-loading-more"
                className="mb-4 mt-3 flex-row items-center justify-center"
              >
                <ActivityIndicator size="small" color={theme.accent} />
                <Text
                  className="ml-2 font-medium"
                  style={{ color: theme.textSecondary, fontSize: 13, lineHeight: 18 }}
                >
                  Loading more users...
                </Text>
              </View>
            ) : null}

            {loadMoreError ? (
              <View testID="admin-users-load-more-error" className="mb-4">
                <InlineErrorBanner
                  title="More users unavailable"
                  message={loadMoreError}
                  actionLabel="Try again"
                  onAction={() => void loadMoreUsers()}
                />
              </View>
            ) : null}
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
