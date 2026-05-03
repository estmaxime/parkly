import { Feather } from '@expo/vector-icons';
import { type Href, useFocusEffect, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  ActivityIndicator,
  Animated,
  Keyboard,
  type NativeScrollEvent,
  type NativeSyntheticEvent,
  Pressable,
  ScrollView,
  Text,
  TextInput,
  View,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { OwnerParkingSpotCard } from '@/components/parking/owner-parking-spot-card';
import { useDevice } from '@/hooks/use-device';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { listOwnerParkingSpots, type OwnerParkingSpot } from '@/services/parking';
import { parkingApi } from '@/store/api/parking-api';
import { useAppDispatch, useAppSelector } from '@/store/hooks';
import { normalizeError } from '@/utils/error';
import { isNearScrollEnd } from '@/utils/scroll';

type OwnerAccessStatus = 'checking' | 'allowed' | 'denied';

const CREATE_LISTING_ROUTE = '/parking/create-listing' as Href;
const OWNER_PARKINGS_PAGE_LIMIT = 10;

function matchesSearchQuery(spot: OwnerParkingSpot, query: string): boolean {
  const normalizedQuery = query.trim().toLowerCase();
  if (!normalizedQuery) return true;
  return [spot.title, spot.addressShort, spot.searchText]
    .filter((v): v is string => typeof v === 'string' && v.length > 0)
    .some((v) => v.toLowerCase().includes(normalizedQuery));
}

type SkeletonCardProps = {
  backgroundColor: string;
  borderColor: string;
  isTablet: boolean;
  placeholderColor: string;
  width?: number;
};

function SkeletonCard({
  backgroundColor,
  borderColor,
  isTablet,
  placeholderColor,
  width,
}: SkeletonCardProps) {
  const opacity = useRef(new Animated.Value(0.5)).current;

  useEffect(() => {
    const loop = Animated.loop(
      Animated.sequence([
        Animated.timing(opacity, { toValue: 1, duration: 650, useNativeDriver: true }),
        Animated.timing(opacity, { toValue: 0.4, duration: 650, useNativeDriver: true }),
      ]),
    );
    loop.start();
    return () => loop.stop();
  }, [opacity]);

  const thumbnailSize = isTablet ? 112 : 92;
  const pad = isTablet ? 14 : 12;

  return (
    <Animated.View
      style={{
        backgroundColor,
        borderColor,
        borderRadius: 12,
        borderWidth: 1,
        marginBottom: 16,
        opacity,
        overflow: 'hidden',
        width,
      }}
    >
      <View style={{ alignItems: 'flex-start', flexDirection: 'row', padding: pad }}>
        <View
          style={{
            backgroundColor: placeholderColor,
            borderRadius: 8,
            height: thumbnailSize,
            width: thumbnailSize,
          }}
        />
        <View style={{ flex: 1, marginLeft: pad }}>
          <View
            style={{
              backgroundColor: placeholderColor,
              borderRadius: 4,
              height: isTablet ? 18 : 16,
              width: '68%',
            }}
          />
          <View
            style={{
              backgroundColor: placeholderColor,
              borderRadius: 4,
              height: isTablet ? 13 : 12,
              marginTop: 6,
              width: '44%',
            }}
          />
          <View
            style={{
              backgroundColor: placeholderColor,
              borderRadius: 4,
              height: isTablet ? 15 : 14,
              marginTop: 10,
              width: '36%',
            }}
          />
        </View>
      </View>
      <View style={{ alignItems: 'flex-end', paddingBottom: 12, paddingHorizontal: 12 }}>
        <View
          style={{
            backgroundColor: placeholderColor,
            borderRadius: 8,
            height: isTablet ? 30 : 28,
            width: 80,
          }}
        />
      </View>
    </Animated.View>
  );
}

export default function OwnerParkingSpotsTab() {
  const router = useRouter();
  const { theme } = useParklyTheme();
  const { isTablet, screenWidth } = useDevice();
  const authUser = useAppSelector((state) => state.auth?.user ?? null);
  const dispatch = useAppDispatch();

  const [accessStatus, setAccessStatus] = useState<OwnerAccessStatus>('checking');
  const [spots, setSpots] = useState<OwnerParkingSpot[]>([]);
  const [photoUrlMap, setPhotoUrlMap] = useState<Record<string, string>>({});
  const [searchQuery, setSearchQuery] = useState('');
  const [isLoading, setIsLoading] = useState(true);
  const [isLoadingMore, setIsLoadingMore] = useState(false);
  const [hasMoreSpots, setHasMoreSpots] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loadMoreError, setLoadMoreError] = useState<string | null>(null);
  const isLoadingMoreRef = useRef(false);
  const loadOwnerRequestIdRef = useRef(0);

  const layout = useMemo(() => {
    const horizontalInset = isTablet ? 24 : 20;
    const availableWidth = Math.max(screenWidth - horizontalInset * 2, 0);
    const contentMaxWidth = isTablet ? Math.min(availableWidth, 1120) : undefined;
    const resolvedWidth = contentMaxWidth ?? availableWidth;
    const isGrid = isTablet && resolvedWidth >= 720;
    const cardGap = 16;
    return {
      cardWidth: isGrid ? Math.floor((resolvedWidth - cardGap) / 2) : undefined,
      contentMaxWidth,
      horizontalInset,
      isGrid,
      titleFontSize: isTablet ? 30 : 24,
    };
  }, [isTablet, screenWidth]);

  const filteredSpots = useMemo(
    () => spots.filter((spot) => matchesSearchQuery(spot, searchQuery)),
    [searchQuery, spots],
  );
  const hasOwnerSpots = spots.length > 0;

  const loadOwnerParkingSpots = useCallback(async () => {
    if (!authUser?.id || authUser.role !== 'parking_owner') {
      setAccessStatus('denied');
      setSpots([]);
      setHasMoreSpots(false);
      setIsLoading(false);
      return;
    }

    const requestId = ++loadOwnerRequestIdRef.current;
    setIsLoading(true);
    setError(null);
    setLoadMoreError(null);

    try {
      setAccessStatus('allowed');
      const nextSpots = await listOwnerParkingSpots(
        authUser.id,
        {
          limit: OWNER_PARKINGS_PAGE_LIMIT,
          offset: 0,
        },
        true,
      );
      if (requestId !== loadOwnerRequestIdRef.current) return;

      const uniquePhotoIds = [
        ...new Set(
          nextSpots
            .map((spot) => spot.coverPhotoId)
            .filter((id): id is string => typeof id === 'string' && id.trim().length > 0),
        ),
      ];

      const urlMap: Record<string, string> = {};
      if (uniquePhotoIds.length > 0) {
        const settled = await Promise.allSettled(
          uniquePhotoIds.map((photoId) =>
            dispatch(parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate(photoId)),
          ),
        );
        if (requestId !== loadOwnerRequestIdRef.current) return;
        settled.forEach((result, i) => {
          const photoId = uniquePhotoIds[i];
          if (
            result.status === 'fulfilled' &&
            'data' in result.value &&
            typeof result.value.data === 'string' &&
            result.value.data &&
            photoId
          ) {
            urlMap[photoId] = result.value.data;
          }
        });
      }

      setSpots(nextSpots);
      setHasMoreSpots(nextSpots.length === OWNER_PARKINGS_PAGE_LIMIT);
      setPhotoUrlMap(urlMap);
    } catch (loadError) {
      if (requestId === loadOwnerRequestIdRef.current) {
        setError(normalizeError(loadError).message);
      }
    } finally {
      if (requestId === loadOwnerRequestIdRef.current) {
        setIsLoading(false);
      }
    }
  }, [authUser?.id, authUser?.role, dispatch]);

  const loadMoreOwnerParkingSpots = useCallback(async () => {
    if (!authUser?.id || isLoadingMore || isLoadingMoreRef.current || !hasMoreSpots) {
      return;
    }

    isLoadingMoreRef.current = true;
    setIsLoadingMore(true);
    setLoadMoreError(null);

    try {
      const nextSpots = await listOwnerParkingSpots(authUser.id, {
        limit: OWNER_PARKINGS_PAGE_LIMIT,
        offset: spots.length,
      });
      setSpots((currentSpots) => {
        const currentIds = new Set(currentSpots.map((spot) => spot.id));
        const newSpots = nextSpots.filter((spot) => !currentIds.has(spot.id));
        return [...currentSpots, ...newSpots];
      });
      setHasMoreSpots(nextSpots.length === OWNER_PARKINGS_PAGE_LIMIT);
    } catch (loadError) {
      setLoadMoreError(normalizeError(loadError).message);
    } finally {
      isLoadingMoreRef.current = false;
      setIsLoadingMore(false);
    }
  }, [authUser?.id, hasMoreSpots, isLoadingMore, spots.length]);

  const handleOwnerParkingScroll = useCallback(
    (event: NativeSyntheticEvent<NativeScrollEvent>) => {
      if (isNearScrollEnd(event.nativeEvent)) {
        void loadMoreOwnerParkingSpots();
      }
    },
    [loadMoreOwnerParkingSpots],
  );

  useFocusEffect(
    useCallback(() => {
      void loadOwnerParkingSpots();
    }, [loadOwnerParkingSpots]),
  );

  useEffect(() => {
    if (accessStatus === 'denied') {
      router.replace('/(tabs)/profile');
    }
  }, [accessStatus, router]);

  const handleAddParkingPress = () => {
    router.push(CREATE_LISTING_ROUTE);
  };
  const handleManageSpotPress = (spot: OwnerParkingSpot) => {
    router.push({
      pathname: '/parking/manage/[id]',
      params: { id: spot.id },
    });
  };

  if (accessStatus === 'denied') {
    return (
      <SafeAreaView
        testID="owner-parking-spots-screen"
        className="flex-1 items-center justify-center px-6"
        style={{ backgroundColor: theme.background }}
        edges={['top']}
      >
        <StatusBar style={theme.statusBarStyle} />
        <Text
          testID="owner-parking-access-denied"
          className="text-center font-bold"
          style={{ color: theme.textPrimary, fontSize: isTablet ? 22 : 18 }}
        >
          Parking owner access only
        </Text>
        <Text
          className="mt-3 text-center"
          style={{ color: theme.textSecondary, fontSize: isTablet ? 15 : 14 }}
        >
          This area is available only to users with the parking_owner role.
        </Text>
      </SafeAreaView>
    );
  }

  return (
    <SafeAreaView
      testID="owner-parking-spots-screen"
      className="flex-1"
      style={{ backgroundColor: theme.background }}
      edges={['top']}
    >
      <StatusBar style={theme.statusBarStyle} />

      {/* Fixed header — title + add button + search */}
      <View
        style={{
          borderBottomColor: theme.surfaceBorder,
          borderBottomWidth: hasOwnerSpots ? 1 : 0,
          paddingHorizontal: layout.horizontalInset,
          paddingTop: isTablet ? 20 : 16,
          paddingBottom: hasOwnerSpots ? 16 : 0,
        }}
      >
        <View className="flex-row items-center justify-between">
          <Text
            className="font-bold"
            style={{
              color: theme.textPrimary,
              fontSize: layout.titleFontSize,
              lineHeight: isTablet ? 38 : 32,
            }}
          >
            My Parking Spots
          </Text>

          <Pressable
            testID="owner-parking-add-button"
            accessibilityRole="button"
            accessibilityLabel="Add parking spot"
            className="items-center justify-center rounded-full"
            style={({ pressed }) => ({
              backgroundColor: theme.surface,
              borderColor: theme.surfaceBorder,
              borderWidth: 1,
              height: isTablet ? 44 : 40,
              opacity: pressed ? 0.72 : 1,
              width: isTablet ? 44 : 40,
            })}
            onPress={handleAddParkingPress}
          >
            <Feather name="plus" size={isTablet ? 25 : 22} color={theme.accent} />
          </Pressable>
        </View>

        {hasOwnerSpots && (
          <View
            className="mt-4 flex-row items-center rounded-[8px]"
            style={{
              backgroundColor: theme.inputBackground,
              height: isTablet ? 52 : 44,
              paddingHorizontal: isTablet ? 16 : 12,
            }}
          >
            <Feather name="search" size={isTablet ? 20 : 18} color={theme.textSecondary} />
            <TextInput
              testID="owner-parking-search-input"
              value={searchQuery}
              onChangeText={setSearchQuery}
              onSubmitEditing={() => Keyboard.dismiss()}
              className="ml-3 flex-1 py-2"
              style={{
                color: theme.textPrimary,
                fontSize: isTablet ? 15 : 14,
                lineHeight: isTablet ? 22 : 20,
              }}
              placeholder="Search by name or address"
              placeholderTextColor={theme.textSecondary}
              autoCapitalize="none"
              autoCorrect={false}
              returnKeyType="search"
            />
          </View>
        )}
      </View>

      {/* Scrollable content */}
      <ScrollView
        testID="owner-parking-scroll"
        keyboardShouldPersistTaps="handled"
        showsVerticalScrollIndicator={false}
        contentContainerStyle={{
          flexGrow: 1,
          paddingBottom: isTablet ? 48 : 36,
          paddingHorizontal: layout.horizontalInset,
          paddingTop: isTablet ? 20 : 16,
        }}
        scrollEventThrottle={16}
        onScroll={handleOwnerParkingScroll}
      >
        {isLoading ? (
          <View
            testID="owner-parking-loading"
            style={
              layout.isGrid
                ? { flexDirection: 'row', flexWrap: 'wrap', justifyContent: 'space-between' }
                : undefined
            }
          >
            {[1, 2, 3].map((i) => (
              <SkeletonCard
                key={i}
                backgroundColor={theme.surface}
                borderColor={theme.surfaceBorder}
                isTablet={isTablet}
                placeholderColor={theme.inputBackground}
                width={layout.cardWidth}
              />
            ))}
          </View>
        ) : error ? (
          <View
            testID="owner-parking-error"
            className="rounded-[12px] border px-5 py-6"
            style={{ backgroundColor: theme.surface, borderColor: theme.surfaceBorder }}
          >
            <Text
              className="text-center font-bold"
              style={{ color: theme.textPrimary, fontSize: isTablet ? 17 : 16 }}
            >
              Parking spots unavailable
            </Text>
            <Text
              className="mt-2 text-center"
              style={{ color: theme.textSecondary, fontSize: isTablet ? 14 : 13 }}
            >
              {error}
            </Text>
            <Pressable
              testID="owner-parking-retry-button"
              accessibilityRole="button"
              className="mt-5"
              style={({ pressed }) => ({
                alignSelf: 'center',
                opacity: pressed ? 0.72 : 1,
              })}
              onPress={() => void loadOwnerParkingSpots()}
            >
              <View
                className="items-center justify-center rounded-[8px] border"
                style={{
                  backgroundColor: theme.surface,
                  borderColor: theme.accent,
                  minHeight: isTablet ? 38 : 34,
                  minWidth: isTablet ? 156 : 132,
                  paddingHorizontal: isTablet ? 20 : 18,
                  paddingVertical: isTablet ? 8 : 7,
                }}
              >
                <Text
                  className="font-bold"
                  style={{
                    color: theme.accent,
                    fontSize: isTablet ? 14 : 13,
                    lineHeight: isTablet ? 20 : 18,
                  }}
                >
                  Try Again
                </Text>
              </View>
            </Pressable>
          </View>
        ) : !hasOwnerSpots ? (
          <View
            testID="owner-parking-empty-state"
            className="flex-1 items-center justify-center"
            style={{
              alignSelf: 'center',
              maxWidth: isTablet ? 360 : 320,
              paddingBottom: isTablet ? 112 : 96,
              width: '100%',
            }}
          >
            <Text
              className="text-center font-bold"
              style={{
                color: theme.textPrimary,
                fontSize: isTablet ? 24 : 20,
                lineHeight: isTablet ? 32 : 28,
              }}
            >
              No parking requests
            </Text>
            <Text
              className="mt-4 text-center"
              style={{
                color: theme.textSecondary,
                fontSize: isTablet ? 15 : 14,
                lineHeight: isTablet ? 23 : 22,
              }}
            >
              Your parking spots will be here
            </Text>
            <Pressable
              testID="owner-parking-create-button"
              accessibilityRole="button"
              accessibilityLabel="Create parking"
              className="mt-9"
              style={({ pressed }) => ({
                opacity: pressed ? 0.72 : 1,
              })}
              onPress={handleAddParkingPress}
            >
              <View
                className="items-center justify-center rounded-[15px] border"
                style={{
                  backgroundColor: theme.surface,
                  borderColor: theme.surfaceBorder,
                  height: isTablet ? 44 : 40,
                  width: isTablet ? 212 : 182,
                }}
              >
                <Text
                  className="font-bold"
                  style={{
                    color: theme.accent,
                    fontSize: isTablet ? 15 : 14,
                    lineHeight: isTablet ? 22 : 20,
                  }}
                >
                  Create Parking
                </Text>
              </View>
            </Pressable>
          </View>
        ) : filteredSpots.length > 0 ? (
          <View
            testID={layout.isGrid ? 'owner-parking-grid' : 'owner-parking-list'}
            style={
              layout.isGrid
                ? { flexDirection: 'row', flexWrap: 'wrap', justifyContent: 'space-between' }
                : undefined
            }
          >
            {filteredSpots.map((spot) => (
              <OwnerParkingSpotCard
                key={spot.id}
                testID={`owner-parking-card-${spot.id}`}
                isTablet={isTablet}
                spot={spot}
                resolvedPhotoUrl={spot.coverPhotoId ? photoUrlMap[spot.coverPhotoId] : undefined}
                width={layout.cardWidth}
                onManagePress={handleManageSpotPress}
              />
            ))}
            {isLoadingMore ? (
              <View
                testID="owner-parking-loading-more"
                className="mb-4 mt-1 flex-row items-center justify-center"
                style={{ width: '100%' }}
              >
                <ActivityIndicator size="small" color={theme.accent} />
                <Text
                  className="ml-2 font-medium"
                  style={{ color: theme.textSecondary, fontSize: isTablet ? 14 : 13 }}
                >
                  Loading more spots...
                </Text>
              </View>
            ) : null}
            {loadMoreError ? (
              <Text
                testID="owner-parking-load-more-error"
                className="mb-4 text-center"
                style={{ color: theme.dangerText, fontSize: isTablet ? 13 : 12, width: '100%' }}
              >
                {loadMoreError}
              </Text>
            ) : null}
          </View>
        ) : (
          <View
            testID="owner-parking-search-empty-state"
            className="rounded-[12px] border px-5 py-7"
            style={{ backgroundColor: theme.surface, borderColor: theme.surfaceBorder }}
          >
            <Text className="text-center" style={{ color: theme.textSecondary }}>
              No parking spots match your search.
            </Text>
          </View>
        )}
      </ScrollView>
    </SafeAreaView>
  );
}
