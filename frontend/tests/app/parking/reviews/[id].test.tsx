import { configureStore } from '@reduxjs/toolkit';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import { Provider } from 'react-redux';

import ParkingReviewsScreen from '@/app/parking/reviews/[id]';
import type { ParkingReview, ParkingSpotDetail } from '@/services/parking';
import { authReducer, type AuthState } from '@/store/slices/auth-slice';

const mockBack = jest.fn();
const mockGetParkingSpotDetail = jest.fn();
const mockGetParkingReviews = jest.fn();
let mockRouteParams: { id?: string; title?: string } = {
  id: '1',
  title: 'Secure Driveway near Stadium',
};

jest.mock('expo-router', () => ({
  Stack: {
    Screen: () => null,
  },
  useLocalSearchParams: () => mockRouteParams,
  useRouter: () => ({
    back: mockBack,
  }),
}));

jest.mock('react-native-safe-area-context', () => ({
  useSafeAreaInsets: () => ({
    top: 0,
    right: 0,
    bottom: 0,
    left: 0,
  }),
}));

jest.mock('@/services/parking', () => ({
  getParkingReviews: (...args: unknown[]) => mockGetParkingReviews(...args),
  getParkingSpotDetail: (...args: unknown[]) => mockGetParkingSpotDetail(...args),
}));

const mockGetProfileInitiate = jest.fn(() => async () => ({ data: null }));
const mockGetAvatarDownloadUrlInitiate = jest.fn(() => async () => ({ data: '' }));

jest.mock('@/store/api/profile-api', () => ({
  profileApi: {
    endpoints: {
      getProfile: {
        initiate: mockGetProfileInitiate,
      },
      getAvatarDownloadUrl: {
        initiate: mockGetAvatarDownloadUrlInitiate,
      },
    },
  },
}));

const detail: ParkingSpotDetail = {
  id: '1',
  title: 'Downtown Secure Garage #42',
  addressShort: '123 Cyberpunk Ave, Neo City',
  addressFull: '123 Cyberpunk Ave, Neo City',
  description: 'Secure downtown parking.',
  latitude: 37,
  longitude: -122,
  priceFrom: 12,
  pricingMode: 'per_hour',
  ratingAvg: 4.8,
  ratingCount: 6,
  distanceMeters: 100,
  photoUrls: [],
  owner: {
    id: 'owner-1',
    name: 'Owner',
    avatarUrl: null,
    photoId: null,
    isOnline: true,
    statusLabel: 'Online now',
  },
  features: [],
  availabilityLabel: 'Available Now',
};

const reviews: ParkingReview[] = [
  {
    id: 'review-1',
    parkingId: '1',
    rating: 5,
    comment: 'Review one',
    createdAt: '2026-04-24T10:00:00.000Z',
    relativeTimeLabel: 'Today',
    author: {
      id: 'user-1',
      name: 'Alex D.',
      avatarUrl: null,
    },
    isVerified: true,
    tags: ['Easy to find'],
  },
  {
    id: 'review-2',
    parkingId: '1',
    rating: 4,
    comment: 'Review two',
    createdAt: '2026-04-23T10:00:00.000Z',
    relativeTimeLabel: '1 day ago',
    author: {
      id: 'user-2',
      name: 'Sarah M.',
      avatarUrl: null,
    },
    isVerified: true,
    tags: ['Clean'],
  },
  {
    id: 'review-3',
    parkingId: '1',
    rating: 5,
    comment: 'Review three',
    createdAt: '2026-04-22T10:00:00.000Z',
    relativeTimeLabel: '2 days ago',
    author: {
      id: 'user-3',
      name: 'Mike R.',
      avatarUrl: null,
    },
    isVerified: false,
    tags: [],
  },
  {
    id: 'review-4',
    parkingId: '1',
    rating: 3,
    comment: 'Review four',
    createdAt: '2026-04-21T10:00:00.000Z',
    relativeTimeLabel: '3 days ago',
    author: {
      id: 'user-4',
      name: 'Jessica T.',
      avatarUrl: null,
    },
    isVerified: true,
    tags: [],
  },
  {
    id: 'review-5',
    parkingId: '1',
    rating: 5,
    comment: 'Review five',
    createdAt: '2026-04-20T10:00:00.000Z',
    relativeTimeLabel: '4 days ago',
    author: {
      id: 'user-5',
      name: 'Nina K.',
      avatarUrl: null,
    },
    isVerified: true,
    tags: [],
  },
  {
    id: 'review-6',
    parkingId: '1',
    rating: 4,
    comment: 'Review six',
    createdAt: '2026-04-19T10:00:00.000Z',
    relativeTimeLabel: '5 days ago',
    author: {
      id: 'user-6',
      name: 'Omar P.',
      avatarUrl: null,
    },
    isVerified: false,
    tags: [],
  },
];

function renderParkingReviewsScreen(currentUserId = 'user-current') {
  const preloadedState: { auth: AuthState } = {
    auth: {
      status: 'authenticated',
      user: {
        id: currentUserId,
        email: 'user@parkly.app',
        firstname: 'Test',
        lastname: 'User',
        role: 'normal_user',
      },
      accessToken: 'access-token',
      refreshToken: 'refresh-token',
      profileModePreferences: {},
      error: null,
      isHydrated: true,
    },
  };

  const store = configureStore({
    reducer: { auth: authReducer },
    preloadedState,
  });

  return render(
    <Provider store={store}>
      <ParkingReviewsScreen />
    </Provider>,
  );
}

async function flushParkingReviewsEffects() {
  await act(async () => {
    await Promise.resolve();
    await Promise.resolve();
    await Promise.resolve();
  });
}

describe('ParkingReviewsScreen', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockRouteParams = {
      id: '1',
      title: 'Secure Driveway near Stadium',
    };
    mockGetProfileInitiate.mockImplementation(() => async () => ({ data: null }));
    mockGetAvatarDownloadUrlInitiate.mockImplementation(() => async () => ({ data: '' }));
    mockGetParkingSpotDetail.mockResolvedValue(detail);
    mockGetParkingReviews.mockResolvedValue(reviews);
  });

  it('loads the parking summary and first review batch', async () => {
    renderParkingReviewsScreen();
    await flushParkingReviewsEffects();

    await waitFor(() => {
      expect(screen.getByText('Downtown Secure Garage #42')).toBeTruthy();
    });

    expect(mockGetParkingSpotDetail).toHaveBeenCalledWith('1');
    expect(mockGetParkingReviews).toHaveBeenCalledWith('1');
    expect(screen.getByText('Alex D.')).toBeTruthy();
    expect(screen.getByText('Jessica T.')).toBeTruthy();
    expect(screen.queryByText('Nina K.')).toBeNull();
  });

  it('reveals the next review batch when the list reaches the bottom', async () => {
    renderParkingReviewsScreen();
    await flushParkingReviewsEffects();

    await waitFor(() => {
      expect(screen.getByText('Jessica T.')).toBeTruthy();
    });

    act(() => {
      screen.getByTestId('parking-reviews-list').props.onEndReached();
    });

    expect(screen.getByText('Nina K.')).toBeTruthy();
    expect(screen.getByText('Omar P.')).toBeTruthy();
  });

  it('goes back from the top bar', async () => {
    renderParkingReviewsScreen();
    await flushParkingReviewsEffects();

    await waitFor(() => {
      expect(screen.getByTestId('parking-reviews-back-button')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('parking-reviews-back-button'));
    expect(mockBack).toHaveBeenCalledTimes(1);
  });

  it('renders the missing parking state when the route has no id', () => {
    mockRouteParams = {};

    renderParkingReviewsScreen();

    fireEvent.press(screen.getByText('Go back'));
    expect(mockBack).toHaveBeenCalledTimes(1);
    expect(mockGetParkingSpotDetail).not.toHaveBeenCalled();
    expect(mockGetParkingReviews).not.toHaveBeenCalled();
  });
});
