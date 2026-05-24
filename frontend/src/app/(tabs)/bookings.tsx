import { useFocusEffect } from '@react-navigation/native';
import { type Href, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useState } from 'react';
import { ActivityIndicator, Alert, Pressable, ScrollView, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { BookingsActiveHeroCard } from '@/components/bookings/bookings-active-hero-card';
import { BookingsEmptyState } from '@/components/bookings/bookings-empty-state';
import { BookingsOwnerItem } from '@/components/bookings/bookings-owner-item';
import { BookingsPastItem } from '@/components/bookings/bookings-past-item';
import { BookingsUpcomingItem } from '@/components/bookings/bookings-upcoming-item';
import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { ScreenErrorState } from '@/components/ui/screen-error-state';
import { useOwnerMode } from '@/hooks/use-owner-mode';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import {
  type ActiveBooking,
  confirmOwnerBooking,
  getActiveBooking,
  getOwnerBookings,
  getPastBookings,
  getUpcomingBookings,
  type OwnerBooking,
  type PastBooking,
  type PastBookingStatus,
  rejectOwnerBooking,
  type UpcomingBooking,
} from '@/services/bookings';
import { getChatRepository } from '@/services/chat';
import { parkingApi } from '@/store/api/parking-api';
import { useAppDispatch } from '@/store/hooks';
import { normalizeError } from '@/utils/error';

type Tab = 'upcoming' | 'past';
type OwnerTab = 'requests' | 'upcoming' | 'past';
type PastFilter = 'all' | PastBookingStatus;

const PAST_FILTERS: { label: string; value: PastFilter }[] = [
  { label: 'All', value: 'all' },
  { label: 'Completed', value: 'completed' },
  { label: 'Canceled', value: 'canceled' },
  { label: 'Rejected', value: 'rejected' },
];

export function readBookingHostId(booking: ActiveBooking | null): string | null {
  if (!booking) {
    return null;
  }

  const hostId = 'hostId' in booking ? booking.hostId : null;
  return typeof hostId === 'string' && hostId.trim().length > 0 ? hostId : null;
}

export default function BookingsScreen() {
  const router = useRouter();
  const { theme } = useParklyTheme();
  const { isOwnerMode } = useOwnerMode();

  // Driver state
  const [activeTab, setActiveTab] = useState<Tab>('upcoming');
  const [pastFilter, setPastFilter] = useState<PastFilter>('all');
  const [activeBooking, setActiveBooking] = useState<ActiveBooking | null>(null);
  const [upcomingBookings, setUpcomingBookings] = useState<UpcomingBooking[]>([]);
  const [pastBookings, setPastBookings] = useState<PastBooking[]>([]);

  // Owner state
  const [ownerTab, setOwnerTab] = useState<OwnerTab>('requests');
  const [ownerBookings, setOwnerBookings] = useState<OwnerBooking[]>([]);

  const [isLoading, setIsLoading] = useState(true);
  const [isContactLoading, setIsContactLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [ownerActionError, setOwnerActionError] = useState<string | null>(null);

  const dispatch = useAppDispatch();
  const [bookingPhotoUrlMap, setBookingPhotoUrlMap] = useState<Record<string, string>>({});

  const resolveBookingPhotoUrls = useCallback(
    async (
      bookings: {
        id: string;
        thumbnailUrl?: string | null;
        photoUrl?: string | null;
        photoId?: string | null;
        coverPhotoId?: string | null;
      }[],
    ) => {
      const candidates = bookings
        .map((booking) => ({
          bookingId: booking.id,
          candidate:
            booking.thumbnailUrl ??
            booking.photoUrl ??
            booking.coverPhotoId ??
            booking.photoId ??
            null,
        }))
        .filter(
          (item): item is { bookingId: string; candidate: string } =>
            typeof item.candidate === 'string' && item.candidate.trim().length > 0,
        );

      const nextMap: Record<string, string> = {};

      const idsToResolve = candidates.filter((item) => {
        if (item.candidate.startsWith('http://') || item.candidate.startsWith('https://')) {
          nextMap[item.bookingId] = item.candidate;
          return false;
        }

        return true;
      });

      if (idsToResolve.length > 0) {
        const settled = await Promise.allSettled(
          idsToResolve.map((item) =>
            dispatch(parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate(item.candidate)),
          ),
        );

        settled.forEach((result, index) => {
          const bookingId = idsToResolve[index]?.bookingId;

          if (
            bookingId &&
            result.status === 'fulfilled' &&
            'data' in result.value &&
            typeof result.value.data === 'string' &&
            result.value.data.length > 0
          ) {
            nextMap[bookingId] = result.value.data;
          }
        });
      }

      return nextMap;
    },
    [dispatch],
  );

  const loadBookings = useCallback(async () => {
    setIsLoading(true);
    setError(null);
    setOwnerActionError(null);

    try {
      if (isOwnerMode) {
        const all = await getOwnerBookings();
        const photoMap = await resolveBookingPhotoUrls(all);

        setBookingPhotoUrlMap(photoMap);
        setOwnerBookings(all);
      } else {
        const [active, upcoming, past] = await Promise.all([
          getActiveBooking(),
          getUpcomingBookings(),
          getPastBookings(),
        ]);

        const photoMap = await resolveBookingPhotoUrls([
          ...(active ? [active] : []),
          ...upcoming,
          ...past,
        ]);

        setBookingPhotoUrlMap(photoMap);
        setActiveBooking(active);
        setUpcomingBookings(upcoming);
        setPastBookings(past);
      }
    } catch (err) {
      setError(normalizeError(err).message);
    } finally {
      setIsLoading(false);
    }
  }, [isOwnerMode, resolveBookingPhotoUrls]);

  useFocusEffect(
    useCallback(() => {
      void loadBookings();
    }, [loadBookings]),
  );

  const handleConfirmBooking = useCallback(
    async (bookingId: string) => {
      const booking = ownerBookings.find((item) => item.id === bookingId);
      if (!booking || booking.status !== 'pending') {
        await loadBookings();
        return;
      }
      try {
        setOwnerActionError(null);
        await confirmOwnerBooking(bookingId);
        await loadBookings();
        setOwnerTab('upcoming');
      } catch (nextError) {
        const message = normalizeError(nextError, 'Booking request could not be updated.').message;
        await loadBookings();
        setOwnerActionError(message);
      }
    },
    [loadBookings, ownerBookings],
  );

  const handleRejectBooking = useCallback(
    async (bookingId: string) => {
      const booking = ownerBookings.find((item) => item.id === bookingId);

      if (!booking || booking.status !== 'pending') {
        await loadBookings();
        return;
      }
      try {
        setOwnerActionError(null);
        await rejectOwnerBooking(bookingId);
        await loadBookings();
        setOwnerTab('past');
      } catch (nextError) {
        const message = normalizeError(nextError, 'Booking request could not be updated.').message;
        await loadBookings();
        setOwnerActionError(message);
      }
    },
    [loadBookings, ownerBookings],
  );

  const handleMessageDriver = useCallback(
    async (booking: OwnerBooking) => {
      if (!booking.renterId) {
        return;
      }

      try {
        const conversation = await getChatRepository().getOrCreateConversation(booking.renterId);
        router.push(`/chat/${conversation.id}` as Href);
      } catch {
        Alert.alert('Unable to open chat', 'Please try again in a moment.');
      }
    },
    [router],
  );

  const handleContactOwner = useCallback(
    async (booking: ActiveBooking) => {
      const hostId = readBookingHostId(booking);

      if (!hostId || isContactLoading) {
        Alert.alert('Unable to open chat', 'Owner information is unavailable for this booking.');
        return;
      }

      setIsContactLoading(true);

      try {
        const conversation = await getChatRepository().getOrCreateConversation(hostId);
        router.push(`/chat/${conversation.id}` as Href);
      } catch {
        Alert.alert('Unable to open chat', 'Please try again in a moment.');
      } finally {
        setIsContactLoading(false);
      }
    },
    [isContactLoading, router],
  );

  const ownerRequests = ownerBookings.filter((b) => b.status === 'pending');
  const ownerUpcoming = ownerBookings.filter((b) => b.status === 'confirmed');
  const ownerPast = ownerBookings.filter(
    (b) => b.status === 'completed' || b.status === 'canceled' || b.status === 'rejected',
  );

  const filteredPast =
    pastFilter === 'all' ? pastBookings : pastBookings.filter((b) => b.status === pastFilter);

  const hasUpcomingContent = activeBooking !== null || upcomingBookings.length > 0;
  const hasSecondaryActiveBooking = upcomingBookings.some((booking) => booking.status === 'active');
  const secondaryBookingsTitle = hasSecondaryActiveBooking ? 'More Bookings' : 'Upcoming';

  const handleBookAgain = useCallback(
    (booking: PastBooking) => {
      router.push({
        pathname: '/booking/book-now',
        params: {
          addressShort: booking.addressFull,
          id: booking.parkingId,
          parkingId: booking.parkingId,
          photoUrl: booking.thumbnailUrl ?? '',
          title: booking.parkingTitle,
        },
      } as unknown as Href);
    },
    [router],
  );

  const handleOpenBookingDetails = useCallback(
    (booking: ActiveBooking | UpcomingBooking | PastBooking) => {
      router.push({
        pathname: '/booking/[id]',
        params: {
          id: booking.id,
        },
      } as unknown as Href);
    },
    [router],
  );

  const renderSegmentedTabs = () => (
    <View
      className="flex-row rounded-[12px]"
      style={{
        backgroundColor: theme.surface,
        borderColor: 'transparent',
        borderWidth: 0,
        padding: 4,
      }}
    >
      {(['upcoming', 'past'] as Tab[]).map((tab) => {
        const isActive = activeTab === tab;

        return (
          <Pressable
            key={tab}
            testID={`bookings-driver-tab-${tab}`}
            accessibilityRole="tab"
            accessibilityState={{ selected: isActive }}
            className="flex-1"
            style={
              /* istanbul ignore next -- React Native owns visual pressed-state callbacks. */
              ({ pressed }) => ({
                opacity: pressed && !isActive ? 0.7 : 1,
              })
            }
            onPress={() => setActiveTab(tab)}
          >
            <View
              className="items-center justify-center rounded-[8px] py-2"
              style={{
                backgroundColor: isActive ? theme.accent : 'transparent',
                shadowColor: theme.accent,
                shadowOffset: { width: 0, height: 1 },
                shadowOpacity: isActive ? 0.16 : 0,
                shadowRadius: 2,
                elevation: isActive ? 2 : 0,
              }}
            >
              <Text
                style={{
                  color: isActive ? theme.accentText : theme.textSecondary,
                  fontWeight: '600',
                  fontSize: 14,
                  lineHeight: 20,
                }}
              >
                {tab === 'upcoming' ? 'Upcoming' : 'Past'}
              </Text>
            </View>
          </Pressable>
        );
      })}
    </View>
  );

  const sharedLoadingView = (
    <View testID="bookings-loading" className="flex-1 items-center justify-center">
      <ActivityIndicator size="large" color={theme.accent} />
      <Text className="mt-4 text-center" style={{ color: theme.textSecondary }}>
        Loading bookings...
      </Text>
    </View>
  );

  const sharedErrorView = (
    <ScreenErrorState
      testID="bookings-error"
      title="Unable to load bookings"
      message={error ?? 'Bookings are unavailable.'}
      actionLabel="Try again"
      actionTestID="bookings-retry-button"
      onAction={() => void loadBookings()}
    />
  );

  if (isOwnerMode) {
    const ownerTabList: { key: OwnerTab; label: string }[] = [
      {
        key: 'requests',
        label: ownerRequests.length > 0 ? `Requests (${ownerRequests.length})` : 'Requests',
      },
      { key: 'upcoming', label: 'Upcoming' },
      { key: 'past', label: 'Past' },
    ];

    const ownerDisplayed =
      ownerTab === 'requests' ? ownerRequests : ownerTab === 'upcoming' ? ownerUpcoming : ownerPast;

    return (
      <SafeAreaView
        testID="bookings-screen"
        className="flex-1"
        style={{ backgroundColor: theme.background }}
        edges={['top']}
      >
        <StatusBar style={theme.statusBarStyle} />

        <View
          style={{
            backgroundColor: theme.background,
            borderBottomColor: theme.surfaceBorder,
            borderBottomWidth: 1,
            gap: 16,
            paddingBottom: 17,
            paddingHorizontal: 20,
            paddingTop: 16,
          }}
        >
          <Text
            className="font-bold"
            style={{
              color: theme.textPrimary,
              fontSize: 24,
              fontWeight: '700',
              letterSpacing: -0.6,
              lineHeight: 32,
            }}
          >
            Bookings
          </Text>

          <View
            className="flex-row rounded-[12px]"
            style={{ backgroundColor: theme.surface, padding: 4 }}
          >
            {ownerTabList.map(({ key, label }) => {
              const isActive = ownerTab === key;

              return (
                <Pressable
                  key={key}
                  testID={`bookings-owner-tab-${key}`}
                  accessibilityRole="tab"
                  accessibilityState={{ selected: isActive }}
                  className="flex-1"
                  style={
                    /* istanbul ignore next -- React Native owns visual pressed-state callbacks. */
                    ({ pressed }) => ({ opacity: pressed && !isActive ? 0.7 : 1 })
                  }
                  onPress={() => setOwnerTab(key)}
                >
                  <View
                    className="items-center justify-center rounded-[8px] py-2"
                    style={{
                      backgroundColor: isActive ? theme.accent : 'transparent',
                      elevation: isActive ? 2 : 0,
                      shadowColor: theme.accent,
                      shadowOffset: { width: 0, height: 1 },
                      shadowOpacity: isActive ? 0.16 : 0,
                      shadowRadius: 2,
                    }}
                  >
                    <Text
                      style={{
                        color: isActive ? theme.accentText : theme.textSecondary,
                        fontSize: 14,
                        fontWeight: '600',
                        lineHeight: 20,
                      }}
                    >
                      {label}
                    </Text>
                  </View>
                </Pressable>
              );
            })}
          </View>
        </View>

        {isLoading ? (
          sharedLoadingView
        ) : error ? (
          sharedErrorView
        ) : ownerDisplayed.length === 0 ? (
          <View className="flex-1 items-center justify-center">
            <Text style={{ color: theme.textSecondary, fontSize: 14 }}>
              {ownerTab === 'requests'
                ? 'No pending requests.'
                : ownerTab === 'upcoming'
                  ? 'No upcoming bookings.'
                  : 'No past bookings.'}
            </Text>
          </View>
        ) : (
          <ScrollView
            testID="bookings-owner-list"
            showsVerticalScrollIndicator={false}
            contentContainerStyle={{
              gap: 24,
              paddingBottom: 40,
              paddingHorizontal: 20,
              paddingTop: 20,
            }}
          >
            {ownerActionError ? (
              <InlineErrorBanner
                testID="bookings-owner-action-error"
                title="Booking request unavailable"
                message={ownerActionError}
                onDismiss={() => setOwnerActionError(null)}
              />
            ) : null}

            {ownerDisplayed.map((booking) => (
              <BookingsOwnerItem
                key={booking.id}
                booking={{
                  ...booking,
                  thumbnailUrl: bookingPhotoUrlMap[booking.id] ?? booking.thumbnailUrl,
                }}
                confirmTestID={`bookings-owner-confirm-${booking.id}`}
                messageTestID={`bookings-owner-message-${booking.id}`}
                onConfirm={handleConfirmBooking}
                onMessageDriver={handleMessageDriver}
                onReject={handleRejectBooking}
                rejectTestID={`bookings-owner-reject-${booking.id}`}
                testID={`bookings-owner-item-${booking.id}`}
              />
            ))}
          </ScrollView>
        )}
      </SafeAreaView>
    );
  }

  return (
    <SafeAreaView
      testID="bookings-screen"
      className="flex-1"
      style={{ backgroundColor: theme.background }}
      edges={['top']}
    >
      <StatusBar style={theme.statusBarStyle} />

      <View
        style={{
          backgroundColor: theme.background,
          borderBottomColor: theme.surfaceBorder,
          borderBottomWidth: 1,
          gap: 16,
          paddingBottom: 17,
          paddingHorizontal: 16,
          paddingTop: 16,
        }}
      >
        <View className="flex-row items-center justify-between">
          <Text
            className="font-bold"
            style={{
              color: theme.textPrimary,
              fontSize: 24,
              fontWeight: '700',
              letterSpacing: -0.6,
              lineHeight: 32,
            }}
          >
            My Bookings
          </Text>
        </View>

        {renderSegmentedTabs()}
      </View>

      {isLoading ? (
        sharedLoadingView
      ) : error ? (
        sharedErrorView
      ) : activeTab === 'upcoming' ? (
        hasUpcomingContent ? (
          <ScrollView
            testID="bookings-upcoming-list"
            showsVerticalScrollIndicator={false}
            contentContainerStyle={{
              gap: 24,
              paddingBottom: 36,
              paddingHorizontal: 16,
              paddingTop: 24,
            }}
          >
            {activeBooking ? (
              <View style={{ gap: 12 }}>
                <View className="flex-row items-center justify-between px-1">
                  <Text
                    className="font-bold uppercase"
                    style={{
                      color: theme.textSecondary,
                      fontSize: 14,
                      letterSpacing: 0.7,
                      lineHeight: 20,
                    }}
                  >
                    Active Now
                  </Text>
                  <View style={{ height: 8, width: 8 }}>
                    <View
                      className="absolute rounded-full opacity-75"
                      style={{
                        backgroundColor: theme.accent,
                        bottom: 0,
                        left: 0,
                        right: 0,
                        top: 0,
                      }}
                    />
                    <View
                      className="rounded-full"
                      style={{ backgroundColor: theme.accent, height: 8, width: 8 }}
                    />
                  </View>
                </View>

                <BookingsActiveHeroCard
                  booking={{
                    ...activeBooking,
                    thumbnailUrl:
                      bookingPhotoUrlMap[activeBooking.id] ?? activeBooking.thumbnailUrl,
                  }}
                  contactTestID={`booking-active-contact-${activeBooking.id}`}
                  detailsTestID={`booking-active-details-${activeBooking.id}`}
                  onDetailsPress={() => handleOpenBookingDetails(activeBooking)}
                  onContactPress={() => {
                    void handleContactOwner(activeBooking);
                  }}
                  testID={`booking-active-card-${activeBooking.id}`}
                />
              </View>
            ) : null}

            {upcomingBookings.length > 0 ? (
              <View style={{ gap: 12 }}>
                <Text
                  className="px-1 font-bold uppercase"
                  style={{
                    color: theme.textSecondary,
                    fontSize: 14,
                    letterSpacing: 0.7,
                    lineHeight: 20,
                  }}
                >
                  {secondaryBookingsTitle}
                </Text>

                {upcomingBookings.map((booking) => (
                  <BookingsUpcomingItem
                    key={booking.id}
                    booking={{
                      ...booking,
                      thumbnailUrl: bookingPhotoUrlMap[booking.id] ?? booking.thumbnailUrl,
                    }}
                    onPress={handleOpenBookingDetails}
                    testID={`booking-upcoming-item-${booking.id}`}
                  />
                ))}
              </View>
            ) : null}
          </ScrollView>
        ) : (
          <BookingsEmptyState />
        )
      ) : (
        <ScrollView
          testID="bookings-past-list"
          showsVerticalScrollIndicator={false}
          contentContainerStyle={{
            gap: 24,
            paddingBottom: 40,
            paddingHorizontal: 16,
            paddingTop: 16,
          }}
        >
          <ScrollView
            horizontal
            showsHorizontalScrollIndicator={false}
            contentContainerStyle={{ gap: 8 }}
            style={{ flexGrow: 0 }}
          >
            {PAST_FILTERS.map((filter) => {
              const isActive = pastFilter === filter.value;

              return (
                <Pressable
                  key={filter.value}
                  testID={`bookings-past-filter-${filter.value}`}
                  accessibilityRole="button"
                  accessibilityState={{ selected: isActive }}
                  style={
                    /* istanbul ignore next -- React Native owns visual pressed-state callbacks. */
                    ({ pressed }) => ({
                      opacity: pressed && !isActive ? 0.7 : 1,
                    })
                  }
                  onPress={() => setPastFilter(filter.value)}
                >
                  <View
                    className="rounded-full px-4"
                    style={{
                      alignItems: 'center',
                      backgroundColor: isActive ? theme.accent : theme.surface,
                      borderColor: isActive ? theme.accent : theme.surface,
                      borderWidth: 1,
                      justifyContent: 'center',
                      paddingVertical: 7,
                      shadowColor: theme.accent,
                      shadowOffset: { width: 0, height: 1 },
                      shadowOpacity: isActive ? 0.2 : 0,
                      shadowRadius: 2,
                      elevation: isActive ? 2 : 0,
                    }}
                  >
                    <Text
                      style={{
                        color: isActive ? theme.accentText : theme.textPrimary,
                        fontWeight: isActive ? '600' : '500',
                        fontSize: 14,
                        lineHeight: 20,
                      }}
                    >
                      {filter.label}
                    </Text>
                  </View>
                </Pressable>
              );
            })}
          </ScrollView>

          {filteredPast.length === 0 ? (
            <View className="items-center py-16">
              <Text style={{ color: theme.textSecondary, fontSize: 14 }}>
                No {pastFilter === 'all' ? '' : pastFilter} bookings yet.
              </Text>
            </View>
          ) : (
            filteredPast.map((booking) => (
              <BookingsPastItem
                key={booking.id}
                booking={{
                  ...booking,
                  thumbnailUrl: bookingPhotoUrlMap[booking.id] ?? booking.thumbnailUrl,
                }}
                bookAgainTestID={`booking-past-book-again-${booking.id}`}
                onBookAgainPress={handleBookAgain}
                onViewDetailsPress={handleOpenBookingDetails}
                testID={`booking-past-item-${booking.id}`}
                viewDetailsTestID={`booking-past-details-${booking.id}`}
              />
            ))
          )}
        </ScrollView>
      )}
    </SafeAreaView>
  );
}
