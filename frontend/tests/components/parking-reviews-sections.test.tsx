import { fireEvent, render, screen } from '@testing-library/react-native';
import React from 'react';
import { ActivityIndicator } from 'react-native';

import {
  MissingParkingState,
  ReviewCard,
  ReviewsFilterBar,
  ReviewsFooter,
  ReviewsHeader,
  ReviewsTopBar,
} from '@/components/parking-reviews/parking-reviews-sections';
import { getParklyTheme } from '@/constants/theme';
import type { ParkingReview } from '@/services/parking';

const mockUseParklyTheme = jest.fn();

jest.mock('react-native', () => {
  const ReactActual = jest.requireActual<typeof import('react')>('react');
  const actual = jest.requireActual<typeof import('react-native')>('react-native');

  const Pressable = ({
    children,
    style,
    ...props
  }: {
    children?: React.ReactNode;
    style?: ((state: { pressed: boolean }) => unknown) | unknown;
  }) =>
    ReactActual.createElement(
      actual.View,
      {
        ...props,
        pressableStyle: style,
        style: typeof style === 'function' ? style({ pressed: false }) : style,
      },
      children,
    );

  return new Proxy(actual, {
    get(target, property, receiver) {
      if (property === 'Pressable') {
        return Pressable;
      }

      return Reflect.get(target, property, receiver);
    },
  });
});

jest.mock('expo-image', () => ({
  Image: 'Image',
}));

jest.mock('expo-router', () => ({
  Stack: {
    Screen: () => null,
  },
}));

jest.mock('expo-status-bar', () => ({
  StatusBar: () => null,
}));

jest.mock('@/components/parking/parking-cover-photo-image', () => ({
  ParkingCoverPhotoImage: ({ photoId }: { photoId?: string | null }) => {
    const ReactActual = jest.requireActual<typeof import('react')>('react');
    const { View: MockView } = jest.requireActual<typeof import('react-native')>('react-native');

    return ReactActual.createElement(MockView, {
      testID: 'mock-cover-photo',
      dataPhotoId: photoId ?? null,
    });
  },
}));

jest.mock('@/hooks/use-parkly-theme', () => ({
  useParklyTheme: () => mockUseParklyTheme(),
}));

const review = (overrides: Partial<ParkingReview> = {}): ParkingReview => ({
  id: 'review-1',
  parkingId: 'parking-1',
  rating: 5,
  comment: 'Great spot.',
  createdAt: '2026-04-22T10:00:00.000Z',
  relativeTimeLabel: 'Today',
  author: {
    id: 'user-1',
    name: 'Alex Rivera',
    avatarUrl: null,
  },
  isVerified: true,
  tags: [],
  ...overrides,
});

function expectPressedOpacity(testID: string, opacity: number) {
  const pressableStyle = screen.getByTestId(testID).props.pressableStyle;

  expect(pressableStyle({ pressed: true })).toEqual(expect.objectContaining({ opacity }));
  expect(pressableStyle({ pressed: false })).toEqual(expect.objectContaining({ opacity: 1 }));
  fireEvent(screen.getByTestId(testID), 'pressIn');
  fireEvent(screen.getByTestId(testID), 'pressOut');
}

describe('parking review section components', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockUseParklyTheme.mockReturnValue({ theme: getParklyTheme('dark') });
  });

  it('renders top bar and header summaries with empty and non-empty distributions', () => {
    const onBack = jest.fn();
    const topBar = render(<ReviewsTopBar onBack={onBack} topInset={12} />);

    expectPressedOpacity('parking-reviews-back-button', 0.65);
    fireEvent.press(topBar.getByTestId('parking-reviews-back-button'));
    expect(onBack).toHaveBeenCalledTimes(1);
    topBar.unmount();

    const populatedHeader = render(
      <ReviewsHeader
        average={4.6}
        count={12}
        distribution={[
          { stars: 5, count: 10 },
          { stars: 4, count: 2 },
          { stars: 3, count: 0 },
          { stars: 2, count: 0 },
          { stars: 1, count: 0 },
        ]}
        summary={{
          id: 'parking-1',
          title: 'Downtown Garage',
          addressShort: 'Main Street',
          photoUrl: 'https://cdn.test/cover.jpg',
          ratingAvg: 4.6,
          ratingCount: 12,
        }}
      />,
    );

    expect(populatedHeader.getByText('Downtown Garage')).toBeTruthy();
    expect(populatedHeader.getByTestId('mock-cover-photo')).toBeTruthy();
    populatedHeader.unmount();

    const emptyHeader = render(
      <ReviewsHeader
        average={0}
        count={0}
        distribution={[
          { stars: 5, count: 0 },
          { stars: 4, count: 0 },
          { stars: 3, count: 0 },
          { stars: 2, count: 0 },
          { stars: 1, count: 0 },
        ]}
        summary={{
          id: 'parking-1',
          title: 'Empty Garage',
          addressShort: 'Side Street',
          photoUrl: null,
          ratingAvg: 0,
          ratingCount: 0,
        }}
      />,
    );
    expect(emptyHeader.getByText('Empty Garage')).toBeTruthy();
  });

  it('runs filter and sort callbacks for all chip branches', () => {
    const onSelectRating = jest.fn();
    const onToggleSort = jest.fn();
    const { rerender } = render(
      <ReviewsFilterBar
        selectedRating={null}
        sortMode="recent"
        onSelectRating={onSelectRating}
        onToggleSort={onToggleSort}
      />,
    );

    expectPressedOpacity('parking-reviews-sort-button', 0.72);
    expectPressedOpacity('parking-reviews-filter-all', 0.72);
    expectPressedOpacity('parking-reviews-filter-5', 0.72);

    fireEvent.press(screen.getByTestId('parking-reviews-sort-button'));
    fireEvent.press(screen.getByTestId('parking-reviews-filter-all'));
    fireEvent.press(screen.getByTestId('parking-reviews-filter-5'));

    expect(onToggleSort).toHaveBeenCalledTimes(1);
    expect(onSelectRating).toHaveBeenNthCalledWith(1, null);
    expect(onSelectRating).toHaveBeenNthCalledWith(2, 5);

    rerender(
      <ReviewsFilterBar
        selectedRating={5}
        sortMode="rating"
        onSelectRating={onSelectRating}
        onToggleSort={onToggleSort}
      />,
    );
    expect(screen.getByText('Sort: Top')).toBeTruthy();
  });

  it('renders review avatars and tag branches', () => {
    const { rerender } = render(
      <ReviewCard
        review={review({
          tags: ['Easy access'],
        })}
      />,
    );

    expect(screen.getByText('AR')).toBeTruthy();
    expect(screen.getByText('Easy access')).toBeTruthy();

    rerender(
      <ReviewCard
        review={review({
          id: 'review-2',
          author: {
            id: 'user-2',
            name: 'Image User',
            avatarUrl: 'https://cdn.test/avatar.jpg',
          },
          rating: 2,
          tags: [],
        })}
      />,
    );

    expect(screen.getByText('Image User')).toBeTruthy();
    expect(screen.queryByText('Easy access')).toBeNull();
  });

  it('renders every footer state', () => {
    const onRetry = jest.fn();
    const { rerender } = render(
      <ReviewsFooter
        errorMessage={null}
        hasVisibleReviews={false}
        isLoading
        onRetry={onRetry}
        selectedRating={null}
      />,
    );

    expect(screen.getByTestId('parking-reviews-loading')).toBeTruthy();

    rerender(
      <ReviewsFooter
        errorMessage="Reviews offline"
        hasVisibleReviews={false}
        isLoading={false}
        onRetry={onRetry}
        selectedRating={null}
      />,
    );
    fireEvent.press(screen.getByTestId('parking-reviews-retry-button'));
    expect(onRetry).toHaveBeenCalledTimes(1);

    rerender(
      <ReviewsFooter
        errorMessage={null}
        hasVisibleReviews={false}
        isLoading={false}
        onRetry={onRetry}
        selectedRating={3}
      />,
    );
    expect(screen.getByText('No 3-star reviews yet')).toBeTruthy();

    rerender(
      <ReviewsFooter
        errorMessage={null}
        hasVisibleReviews={false}
        isLoading={false}
        onRetry={onRetry}
        selectedRating={null}
      />,
    );
    expect(screen.getByText('No reviews yet')).toBeTruthy();

    rerender(
      <ReviewsFooter
        errorMessage="Next page failed"
        hasVisibleReviews
        isLoading
        onRetry={onRetry}
        selectedRating={null}
      />,
    );
    expect(screen.UNSAFE_getByType(ActivityIndicator)).toBeTruthy();

    rerender(
      <ReviewsFooter
        errorMessage={null}
        hasVisibleReviews
        isLoading={false}
        onRetry={onRetry}
        selectedRating={null}
      />,
    );
    expect(screen.queryByTestId('parking-reviews-loading')).toBeNull();
    expect(screen.queryByTestId('parking-reviews-error')).toBeNull();
  });

  it('renders missing parking defaults and custom copy', () => {
    const onBack = jest.fn();
    const { rerender } = render(<MissingParkingState onBack={onBack} />);
    let goBackPressable = screen.getByText('Go back').parent;

    while (goBackPressable && typeof goBackPressable.props.pressableStyle !== 'function') {
      goBackPressable = goBackPressable.parent;
    }

    expect(goBackPressable?.props.pressableStyle({ pressed: true })).toEqual(
      expect.objectContaining({ opacity: 0.72 }),
    );
    fireEvent.press(screen.getByText('Go back'));
    expect(onBack).toHaveBeenCalledTimes(1);
    expect(screen.getByText('Parking ID is missing.')).toBeTruthy();

    rerender(
      <MissingParkingState
        message="This listing no longer exists."
        onBack={onBack}
        title="Missing listing"
      />,
    );

    expect(screen.getByText('Missing listing')).toBeTruthy();
    expect(screen.getByText('This listing no longer exists.')).toBeTruthy();
  });
});
