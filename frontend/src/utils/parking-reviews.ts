import type {
  ParkingReviewSummary,
  RatingDistributionItem,
  SortMode,
} from '@/components/parking-reviews/types';
import { AVATAR_COLORS, DISTRIBUTION_STARS } from '@/constants/parking-reviews';
import type { ParkingReview, ParkingSpotDetail } from '@/services/parking';

export function buildFallbackSummary(
  parkingId: string,
  title: string | null,
): ParkingReviewSummary {
  return {
    id: parkingId,
    title: title ?? 'Parking spot',
    addressShort: 'Address unavailable',
    photoUrl: null,
    ratingAvg: 0,
    ratingCount: 0,
  };
}

export function buildSummary(
  detail: ParkingSpotDetail | null,
  fallback: ParkingReviewSummary,
): ParkingReviewSummary {
  if (!detail) {
    return fallback;
  }

  return {
    id: detail.id,
    title: detail.title,
    addressShort: detail.addressShort,
    photoUrl: detail.coverPhotoId ?? detail.photoUrls[0] ?? null,
    ratingAvg: detail.ratingAvg,
    ratingCount: detail.ratingCount,
  };
}

export function formatReviewCount(count: number): string {
  return `${count} ${count === 1 ? 'review' : 'reviews'}`;
}

function getReviewTimestamp(review: ParkingReview): number {
  if (!review.createdAt) {
    return 0;
  }

  const timestamp = Date.parse(review.createdAt);
  return Number.isFinite(timestamp) ? timestamp : 0;
}

export function getInitials(name: string): string {
  const initials = name
    .split(' ')
    .map((part) => part.trim())
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]!.toUpperCase())
    .join('');

  return initials || 'P';
}

export function getAvatarColor(name: string): string {
  const seed = name.split('').reduce((total, character) => total + character.charCodeAt(0), 0);

  return AVATAR_COLORS[seed % AVATAR_COLORS.length]!;
}

export function getSortedReviews(
  reviews: ParkingReview[],
  sortMode: SortMode,
  selectedRating: number | null,
): ParkingReview[] {
  return reviews
    .map((review, index) => ({ index, review }))
    .filter(({ review }) => selectedRating == null || review.rating === selectedRating)
    .sort((left, right) => {
      if (sortMode === 'rating' && left.review.rating !== right.review.rating) {
        return right.review.rating - left.review.rating;
      }

      const timestampDelta = getReviewTimestamp(right.review) - getReviewTimestamp(left.review);
      return timestampDelta !== 0 ? timestampDelta : left.index - right.index;
    })
    .map(({ review }) => review);
}

export function getRatingDistribution(reviews: ParkingReview[]): RatingDistributionItem[] {
  const counts = new Map<number, number>();

  for (const review of reviews) {
    counts.set(review.rating, (counts.get(review.rating) ?? 0) + 1);
  }

  return DISTRIBUTION_STARS.map((stars) => ({
    stars,
    count: counts.get(stars) ?? 0,
  }));
}
