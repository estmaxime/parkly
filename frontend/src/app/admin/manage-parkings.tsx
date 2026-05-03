import { Feather } from '@expo/vector-icons';
import { type Href, Redirect, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { NativeScrollEvent, NativeSyntheticEvent } from 'react-native';
import { ActivityIndicator, Pressable, ScrollView, Text, TextInput, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { AdminDeleteParkingModal } from '@/components/admin/admin-delete-parking-modal';
import { AdminParkingCard } from '@/components/admin/admin-parking-card';
import { AdminParkingEmptyState } from '@/components/admin/admin-parking-empty-state';
import { ParklyTheme } from '@/constants/theme';
import {
  type AdminParkingListing,
  deleteAdminParkingListing,
  getAdminParkingListings,
} from '@/services/admin';
import { useAppSelector } from '@/store/hooks';
import { getErrorMessage } from '@/utils/error';
import { isNearScrollEnd } from '@/utils/scroll';

const PARKINGS_PAGE_LIMIT = 50;

export default function AdminManageParkingsScreen() {
  const isAdmin = useAppSelector((state) => state.auth.user?.role === 'admin');
  const router = useRouter();
  const [parkings, setParkings] = useState<AdminParkingListing[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [isLoadingMore, setIsLoadingMore] = useState(false);
  const [hasMoreParkings, setHasMoreParkings] = useState(false);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [loadMoreError, setLoadMoreError] = useState<string | null>(null);
  const [selectedParking, setSelectedParking] = useState<AdminParkingListing | null>(null);
  const [removeRelatedReservations, setRemoveRelatedReservations] = useState(false);
  const [isDeleting, setIsDeleting] = useState(false);
  const [deleteError, setDeleteError] = useState<string | null>(null);
  const [isSearchVisible, setIsSearchVisible] = useState(false);
  const [searchQuery, setSearchQuery] = useState('');
  const isLoadingMoreRef = useRef(false);
  const loadParkingsRequestIdRef = useRef(0);

  const loadParkings = useCallback(async () => {
    if (!isAdmin) {
      return;
    }

    const requestId = ++loadParkingsRequestIdRef.current;
    setIsLoading(true);
    setLoadError(null);
    setLoadMoreError(null);

    try {
      const nextParkings = await getAdminParkingListings({
        limit: PARKINGS_PAGE_LIMIT,
        offset: 0,
      });
      if (requestId !== loadParkingsRequestIdRef.current) {
        return;
      }
      setParkings(nextParkings);
      setHasMoreParkings(nextParkings.length === PARKINGS_PAGE_LIMIT);
    } catch (error) {
      if (requestId === loadParkingsRequestIdRef.current) {
        setLoadError(getErrorMessage(error, 'Parking listings could not be loaded.'));
      }
    } finally {
      if (requestId === loadParkingsRequestIdRef.current) {
        setIsLoading(false);
      }
    }
  }, [isAdmin]);

  const loadMoreParkings = useCallback(async () => {
    if (!isAdmin || isLoadingMore || isLoadingMoreRef.current || !hasMoreParkings) {
      return;
    }

    isLoadingMoreRef.current = true;
    setIsLoadingMore(true);
    setLoadMoreError(null);

    try {
      const nextParkings = await getAdminParkingListings({
        limit: PARKINGS_PAGE_LIMIT,
        offset: parkings.length,
      });
      setParkings((currentParkings) => {
        const currentIds = new Set(currentParkings.map((parking) => parking.id));
        const newParkings = nextParkings.filter((parking) => !currentIds.has(parking.id));
        return [...currentParkings, ...newParkings];
      });
      setHasMoreParkings(nextParkings.length === PARKINGS_PAGE_LIMIT);
    } catch (error) {
      setLoadMoreError(getErrorMessage(error, 'Parking listings could not be loaded.'));
    } finally {
      isLoadingMoreRef.current = false;
      setIsLoadingMore(false);
    }
  }, [hasMoreParkings, isAdmin, isLoadingMore, parkings.length]);

  const handleParkingsScroll = useCallback(
    (event: NativeSyntheticEvent<NativeScrollEvent>) => {
      if (isNearScrollEnd(event.nativeEvent)) {
        void loadMoreParkings();
      }
    },
    [loadMoreParkings],
  );

  useEffect(() => {
    void loadParkings();
  }, [loadParkings]);

  const filteredParkings = useMemo(() => {
    const normalizedQuery = searchQuery.trim().toLowerCase();
    if (!normalizedQuery) {
      return parkings;
    }

    return parkings.filter((parking) => {
      const haystack = `${parking.title} ${parking.addressShort} ${parking.searchText ?? ''}`;
      return haystack.toLowerCase().includes(normalizedQuery);
    });
  }, [parkings, searchQuery]);

  const handleBack = () => {
    if (router.canGoBack()) {
      router.back();
      return;
    }

    router.replace('/admin' as Href);
  };

  const handleDeletePress = (parking: AdminParkingListing) => {
    setSelectedParking(parking);
    setRemoveRelatedReservations(false);
    setDeleteError(null);
  };

  const handleDeleteCancel = () => {
    if (isDeleting) {
      return;
    }

    setSelectedParking(null);
    setRemoveRelatedReservations(false);
    setDeleteError(null);
  };

  const handleDeleteConfirm = async () => {
    if (!selectedParking) {
      return;
    }

    setIsDeleting(true);
    setDeleteError(null);

    try {
      await deleteAdminParkingListing(selectedParking.id, { removeRelatedReservations });
      setParkings((currentParkings) =>
        currentParkings.filter((parking) => parking.id !== selectedParking.id),
      );
      setSelectedParking(null);
      setRemoveRelatedReservations(false);
    } catch (error) {
      setDeleteError(getErrorMessage(error, 'Parking listing could not be deleted.'));
    } finally {
      setIsDeleting(false);
    }
  };

  if (!isAdmin) {
    return <Redirect href="/profile" />;
  }

  return (
    <SafeAreaView
      testID="admin-manage-parkings-screen"
      className="flex-1"
      style={{ backgroundColor: ParklyTheme.exploreBackground }}
      edges={['top']}
    >
      <StatusBar style="light" />

      <View className="px-6 py-5">
        <View className="flex-row items-center justify-between">
          <Pressable
            testID="admin-parkings-back"
            accessibilityLabel="Go back"
            accessibilityRole="button"
            className="size-10 items-center justify-center rounded-full"
            hitSlop={8}
            onPress={handleBack}
          >
            <Feather name="arrow-left" size={22} color={ParklyTheme.textPrimary} />
          </Pressable>

          <Text className="text-center text-[18px] font-bold text-parkly-text-primary">
            Manage Parkings
          </Text>

          <Pressable
            testID="admin-parkings-search-toggle"
            accessibilityLabel="Search parkings"
            accessibilityRole="button"
            className="size-10 items-center justify-center rounded-full"
            hitSlop={8}
            onPress={() => setIsSearchVisible((value) => !value)}
          >
            <Feather name="search" size={22} color={ParklyTheme.textPrimary} />
          </Pressable>
        </View>

        {isSearchVisible ? (
          <TextInput
            testID="admin-parkings-search-input"
            autoCapitalize="none"
            className="mt-4 h-12 rounded-full border px-4 text-[14px] text-parkly-text-primary"
            placeholder="Search parking spots"
            placeholderTextColor={ParklyTheme.textSecondary}
            returnKeyType="search"
            value={searchQuery}
            onChangeText={setSearchQuery}
            style={{
              backgroundColor: ParklyTheme.inputBackground,
              borderColor: ParklyTheme.inputBorder,
            }}
          />
        ) : null}
      </View>

      {isLoading ? (
        <View testID="admin-parkings-loading" className="flex-1 items-center justify-center pb-24">
          <ActivityIndicator color={ParklyTheme.accent} />
        </View>
      ) : loadError ? (
        <View
          testID="admin-parkings-error"
          className="flex-1 items-center justify-center px-6 pb-24"
        >
          <Text className="text-center text-[16px] font-semibold text-parkly-text-primary">
            {loadError}
          </Text>
          <Pressable
            accessibilityRole="button"
            className="mt-5 h-12 items-center justify-center rounded-xl px-8"
            onPress={loadParkings}
            style={{ backgroundColor: '#10480F' }}
          >
            <Text className="text-[14px] font-bold" style={{ color: ParklyTheme.accent }}>
              Retry
            </Text>
          </Pressable>
        </View>
      ) : filteredParkings.length === 0 ? (
        <AdminParkingEmptyState
          isSearching={searchQuery.trim().length > 0 && parkings.length > 0}
        />
      ) : (
        <ScrollView
          testID="admin-parkings-list"
          showsVerticalScrollIndicator={false}
          contentContainerStyle={{
            paddingHorizontal: 24,
            paddingTop: 24,
            paddingBottom: 48,
            gap: 16,
          }}
          scrollEventThrottle={16}
          onScroll={handleParkingsScroll}
        >
          {filteredParkings.map((parking) => (
            <AdminParkingCard
              key={parking.id}
              testID={`admin-parking-card-${parking.id}`}
              parking={parking}
              onDeletePress={handleDeletePress}
            />
          ))}
          {isLoadingMore ? (
            <View
              testID="admin-parkings-loading-more"
              className="mt-1 flex-row items-center justify-center"
            >
              <ActivityIndicator size="small" color={ParklyTheme.accent} />
              <Text className="ml-2 text-[13px] font-medium text-parkly-text-secondary">
                Loading more parkings...
              </Text>
            </View>
          ) : null}
          {loadMoreError ? (
            <Text
              testID="admin-parkings-load-more-error"
              className="text-center text-[12px] text-parkly-text-secondary"
            >
              {loadMoreError}
            </Text>
          ) : null}
        </ScrollView>
      )}

      <AdminDeleteParkingModal
        parking={selectedParking}
        removeRelatedReservations={removeRelatedReservations}
        isDeleting={isDeleting}
        errorMessage={deleteError}
        onCancel={handleDeleteCancel}
        onConfirm={handleDeleteConfirm}
        onToggleRemoveRelated={() => setRemoveRelatedReservations((value) => !value)}
      />
    </SafeAreaView>
  );
}
