import type { ParkingReview, ParkingSpotDetail } from '@/services/parking';
import {
  buildFallbackSummary,
  buildSummary,
  formatReviewCount,
  getAvatarColor,
  getInitials,
  getRatingDistribution,
  getSortedReviews,
} from '@/utils/parking-reviews';

const review = (overrides: Partial<ParkingReview> = {}): ParkingReview => ({
  author: {
    avatarUrl: null,
    id: 'user-1',
    name: 'Ada Lovelace',
  },
  comment: 'Great spot',
  createdAt: '2026-05-22T10:00:00.000Z',
  id: 'review-1',
  isVerified: true,
  parkingId: 'parking-1',
  rating: 5,
  relativeTimeLabel: 'Today',
  tags: [],
  ...overrides,
});

const detail = (overrides: Partial<ParkingSpotDetail> = {}): ParkingSpotDetail => ({
  addressFull: 'Main St 1',
  addressShort: 'Main St',
  availabilityLabel: 'Available Now',
  coverPhotoId: null,
  description: 'Secure spot',
  distanceMeters: 100,
  features: [],
  id: 'parking-1',
  latitude: 48.1486,
  longitude: 17.1077,
  owner: {
    avatarUrl: null,
    id: 'owner-1',
    isOnline: true,
    name: 'Host',
    photoId: null,
    statusLabel: 'Online now',
  },
  photoUrls: ['photo-url'],
  priceFrom: 4,
  pricingMode: 'per_hour',
  ratingAvg: 4.5,
  ratingCount: 2,
  title: 'Central Garage',
  ...overrides,
});

describe('parking review helpers', () => {
  it('builds fallback and detail-backed review summaries', () => {
    expect(buildFallbackSummary('parking-1', null)).toMatchObject({
      title: 'Parking spot',
    });
    expect(buildFallbackSummary('parking-1', 'Garage')).toMatchObject({
      title: 'Garage',
    });
    expect(buildSummary(null, buildFallbackSummary('parking-1', null))).toMatchObject({
      title: 'Parking spot',
    });
    expect(
      buildSummary(detail({ coverPhotoId: 'cover-1' }), buildFallbackSummary('x', null)),
    ).toEqual({
      addressShort: 'Main St',
      id: 'parking-1',
      photoUrl: 'cover-1',
      ratingAvg: 4.5,
      ratingCount: 2,
      title: 'Central Garage',
    });
    expect(
      buildSummary(detail({ coverPhotoId: null }), buildFallbackSummary('x', null)).photoUrl,
    ).toBe('photo-url');
    expect(
      buildSummary(detail({ coverPhotoId: null, photoUrls: [] }), buildFallbackSummary('x', null))
        .photoUrl,
    ).toBeNull();
  });

  it('formats review counts, reviewer initials, and avatar colors', () => {
    expect(formatReviewCount(1)).toBe('1 review');
    expect(formatReviewCount(2)).toBe('2 reviews');
    expect(getInitials('Ada Lovelace')).toBe('AL');
    expect(getInitials('   ')).toBe('P');
    expect(getAvatarColor('Ada')).toMatch(/^#/);
  });

  it('sorts reviews by rating, recency, and original order', () => {
    const reviews = [
      review({ createdAt: null, id: 'a', rating: 4 }),
      review({ createdAt: 'not a date', id: 'b', rating: 5 }),
      review({ createdAt: '2026-05-23T10:00:00.000Z', id: 'c', rating: 5 }),
      review({ createdAt: '2026-05-21T10:00:00.000Z', id: 'd', rating: 3 }),
    ];

    expect(getSortedReviews(reviews, 'recent', null).map((item) => item.id)).toEqual([
      'c',
      'd',
      'a',
      'b',
    ]);
    expect(getSortedReviews(reviews, 'rating', null).map((item) => item.id)).toEqual([
      'c',
      'b',
      'a',
      'd',
    ]);
    expect(getSortedReviews(reviews, 'rating', 5).map((item) => item.id)).toEqual(['c', 'b']);
  });

  it('builds a five-star rating distribution', () => {
    expect(
      getRatingDistribution([
        review({ id: 'a', rating: 5 }),
        review({ id: 'b', rating: 5 }),
        review({ id: 'c', rating: 3 }),
      ]),
    ).toEqual([
      { count: 2, stars: 5 },
      { count: 0, stars: 4 },
      { count: 1, stars: 3 },
      { count: 0, stars: 2 },
      { count: 0, stars: 1 },
    ]);
  });
});
