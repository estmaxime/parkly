import { Feather, MaterialCommunityIcons } from '@expo/vector-icons';
import { Stack, useFocusEffect, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useMemo, useState } from 'react';
import {
  ActivityIndicator,
  Image,
  type ImageSourcePropType,
  Pressable,
  ScrollView,
  Text,
  View,
} from 'react-native';
import { SafeAreaView, useSafeAreaInsets } from 'react-native-safe-area-context';

import {
  DeleteListingModal,
  MANAGE_DANGER,
  ManageBottomBar,
  ManageSpotHeader,
} from '@/components/parking/manage-spot-controls';
import { useDevice } from '@/hooks/use-device';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import {
  deleteOwnerParkingListing,
  getOwnerParkingSpotDetails,
  type OwnerParkingSpotDetails,
} from '@/services/parking';
import { normalizeError } from '@/utils/error';
import { formatPrice } from '@/utils/explore';

type ManageRouteParams = {
  id?: string | string[];
};

type QuickEditTarget = 'photos' | 'pricing' | 'rules';

const FALLBACK_HERO_IMAGE = require('@/assets/images/garage-spot.png');

const QUICK_EDIT_ITEMS: {
  icon: keyof typeof Feather.glyphMap;
  label: string;
  target: QuickEditTarget;
}[] = [
  { icon: 'image', label: 'Photos', target: 'photos' },
  { icon: 'dollar-sign', label: 'Pricing', target: 'pricing' },
  { icon: 'sliders', label: 'Rules', target: 'rules' },
];

function readParkingId(value: string | string[] | undefined): string | null {
  if (Array.isArray(value)) {
    return value[0] ?? null;
  }

  return value ?? null;
}

function getHeroSource(detail: OwnerParkingSpotDetails | null): ImageSourcePropType {
  const coverPhoto = detail?.photos.find((photo) => photo.isCover) ?? detail?.photos[0];

  if (coverPhoto?.localImage) {
    return coverPhoto.localImage;
  }

  if (coverPhoto?.url) {
    return { uri: coverPhoto.url };
  }

  if (detail?.photoUrls[0]) {
    return { uri: detail.photoUrls[0] };
  }

  return FALLBACK_HERO_IMAGE;
}

export default function ManageSpotScreen() {
  const router = useRouter();
  const params = useLocalSearchParams<ManageRouteParams>();
  const parkingId = readParkingId(params.id);
  const insets = useSafeAreaInsets();
  const { isTablet } = useDevice();
  const { theme } = useParklyTheme();

  const [detail, setDetail] = useState<OwnerParkingSpotDetails | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [isDeleteModalVisible, setDeleteModalVisible] = useState(false);
  const [isDeleting, setIsDeleting] = useState(false);

  const contentMaxWidth = isTablet ? 430 : undefined;
  const bottomPadding = Math.max(insets.bottom, 16) + 126;
  const heroSource = useMemo(() => getHeroSource(detail), [detail]);

  const loadDetails = useCallback(async () => {
    if (!parkingId) {
      setError('Parking spot ID is missing.');
      setIsLoading(false);
      return;
    }

    setIsLoading(true);
    setError(null);

    try {
      setDetail(await getOwnerParkingSpotDetails(parkingId));
    } catch (loadError) {
      setError(normalizeError(loadError).message);
    } finally {
      setIsLoading(false);
    }
  }, [parkingId]);

  useFocusEffect(
    useCallback(() => {
      void loadDetails();
    }, [loadDetails]),
  );

  const navigateToEdit = (target: QuickEditTarget) => {
    if (!parkingId) return;

    if (target === 'photos') {
      router.push({
        pathname: '/parking/manage/[id]/photos',
        params: { id: parkingId },
      });
      return;
    }

    if (target === 'pricing') {
      router.push({
        pathname: '/parking/manage/[id]/pricing',
        params: { id: parkingId },
      });
      return;
    }

    router.push({
      pathname: '/parking/manage/[id]/rules',
      params: { id: parkingId },
    });
  };

  const handleConfirmDelete = async () => {
    if (!parkingId || isDeleting) {
      return;
    }

    setIsDeleting(true);
    setError(null);

    try {
      await deleteOwnerParkingListing(parkingId);
      setDeleteModalVisible(false);
      router.replace('/(tabs)/owner-parking-spots');
    } catch (deleteError) {
      setError(normalizeError(deleteError).message);
    } finally {
      setIsDeleting(false);
    }
  };

  return (
    <SafeAreaView
      testID="manage-spot-screen"
      className="flex-1"
      style={{ backgroundColor: theme.background }}
      edges={['top']}
    >
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style={theme.statusBarStyle} />
      <ManageSpotHeader title="Manage Spot" onBack={() => router.back()} />

      {isLoading ? (
        <View className="flex-1 items-center justify-center px-6">
          <ActivityIndicator size="large" color={theme.accent} />
          <Text className="mt-4 text-center" style={{ color: theme.textSecondary }}>
            Loading parking spot...
          </Text>
        </View>
      ) : error && !detail ? (
        <View className="flex-1 items-center justify-center px-6">
          <View
            className="w-full rounded-[16px] border p-5"
            style={{
              backgroundColor: theme.surface,
              borderColor: theme.surfaceBorder,
              maxWidth: contentMaxWidth,
            }}
          >
            <Text
              className="text-center font-bold"
              style={{ color: theme.textPrimary, fontSize: 18, lineHeight: 26 }}
            >
              Parking spot unavailable
            </Text>
            <Text
              className="mt-2 text-center"
              style={{ color: theme.textSecondary, fontSize: 14, lineHeight: 22 }}
            >
              {error}
            </Text>
            <Pressable
              accessibilityRole="button"
              className="mt-5"
              style={({ pressed }) => ({ alignSelf: 'center', opacity: pressed ? 0.72 : 1 })}
              onPress={() => void loadDetails()}
            >
              <View
                className="items-center justify-center rounded-[12px] border px-5 py-2"
                style={{ borderColor: theme.accent }}
              >
                <Text className="font-bold" style={{ color: theme.accent }}>
                  Try Again
                </Text>
              </View>
            </Pressable>
          </View>
        </View>
      ) : detail ? (
        <>
          <ScrollView
            showsVerticalScrollIndicator={false}
            contentContainerStyle={{
              alignItems: 'center',
              paddingBottom: bottomPadding,
              paddingHorizontal: 16,
              paddingTop: 24,
            }}
          >
            <View style={{ gap: 32, maxWidth: contentMaxWidth, width: '100%' }}>
              <View
                className="overflow-hidden rounded-[40px]"
                style={{
                  backgroundColor: theme.surface,
                  shadowColor: '#000',
                  shadowOpacity: 0.35,
                  shadowRadius: 24,
                }}
              >
                <Image
                  source={heroSource}
                  resizeMode="cover"
                  style={{ height: isTablet ? 320 : 288, width: '100%' }}
                />
                <View
                  className="absolute bottom-0 left-0 right-0 p-5"
                  style={{ backgroundColor: 'rgba(6,25,10,0.34)' }}
                >
                  <View className="self-start rounded-full bg-black px-3 py-1">
                    <Text className="font-bold" style={{ color: '#ffffff', fontSize: 14 }}>
                      {formatPrice(detail.hourlyRate)}
                      <Text style={{ fontSize: 12, opacity: 0.8 }}>/hr</Text>
                    </Text>
                  </View>
                  <Text
                    className="mt-3 font-bold"
                    style={{ color: theme.textPrimary, fontSize: 24, lineHeight: 30 }}
                  >
                    {detail.title}
                  </Text>
                  <View className="mt-1 flex-row items-center" style={{ gap: 12 }}>
                    <View className="flex-row items-center" style={{ gap: 4 }}>
                      <MaterialCommunityIcons name="star" size={15} color={theme.accent} />
                      <Text
                        className="font-medium"
                        style={{ color: theme.textPrimary, fontSize: 14, lineHeight: 20 }}
                      >
                        {detail.ratingCount > 0 ? detail.ratingAvg.toFixed(1) : 'New'}
                      </Text>
                    </View>
                    <View
                      className="rounded-full"
                      style={{ backgroundColor: theme.textSecondary, height: 4, width: 4 }}
                    />
                    <View className="flex-row items-center" style={{ gap: 4 }}>
                      <Feather name="calendar" size={14} color={theme.textPrimary} />
                      <Text
                        className="font-medium"
                        style={{ color: theme.textPrimary, fontSize: 14, lineHeight: 20 }}
                      >
                        {detail.totalBookings} Bookings
                      </Text>
                    </View>
                  </View>
                </View>
              </View>

              <View style={{ gap: 16 }}>
                <Text
                  className="font-bold"
                  style={{ color: theme.textPrimary, fontSize: 18, lineHeight: 28 }}
                >
                  Quick Edit
                </Text>
                <View className="flex-row flex-wrap" style={{ gap: 12 }}>
                  {QUICK_EDIT_ITEMS.map((item) => (
                    <View key={item.target} style={{ flexBasis: '47%', flexGrow: 1 }}>
                      <Pressable
                        testID={`manage-spot-${item.target}-button`}
                        accessibilityRole="button"
                        accessibilityLabel={`Edit ${item.label}`}
                        style={({ pressed }) => ({ opacity: pressed ? 0.72 : 1 })}
                        onPress={() => navigateToEdit(item.target)}
                      >
                        <View
                          className="justify-between rounded-[32px] border p-4"
                          style={{
                            backgroundColor: theme.surface,
                            borderColor: theme.surfaceBorder,
                            height: 128,
                          }}
                        >
                          <Feather name={item.icon} size={34} color={theme.accent} />
                          <Text
                            className="font-semibold"
                            style={{ color: theme.textPrimary, fontSize: 16, lineHeight: 24 }}
                          >
                            {item.label}
                          </Text>
                        </View>
                      </Pressable>
                    </View>
                  ))}
                </View>
              </View>

              {error ? (
                <Text style={{ color: theme.error, fontSize: 13, lineHeight: 18 }}>{error}</Text>
              ) : null}
            </View>
          </ScrollView>

          <ManageBottomBar>
            <Pressable
              testID="manage-spot-delete-button"
              accessibilityRole="button"
              accessibilityLabel="Delete listing"
              style={({ pressed }) => ({ opacity: pressed ? 0.72 : 1 })}
              onPress={() => setDeleteModalVisible(true)}
            >
              <View
                className="items-center justify-center rounded-full"
                style={{
                  backgroundColor: MANAGE_DANGER,
                  minHeight: 56,
                }}
              >
                <Text
                  className="font-bold"
                  style={{ color: '#ffffff', fontSize: 16, lineHeight: 24 }}
                >
                  Delete Listing
                </Text>
              </View>
            </Pressable>
          </ManageBottomBar>

          <DeleteListingModal
            visible={isDeleteModalVisible}
            isDeleting={isDeleting}
            onCancel={() => setDeleteModalVisible(false)}
            onConfirm={() => void handleConfirmDelete()}
          />
        </>
      ) : null}
    </SafeAreaView>
  );
}
