import type { ParkingReview } from '@/services/parking';

export type ReviewRouteParams = {
  id?: string | string[];
  title?: string | string[];
};

export type ParkingReviewSummary = {
  id: string;
  title: string;
  addressShort: string;
  photoUrl: string | null;
  ratingAvg: number;
  ratingCount: number;
};

export type RatingDistributionItem = {
  stars: 1 | 2 | 3 | 4 | 5;
  count: number;
};

export type SortMode = 'recent' | 'rating';

export type ReviewsListItem =
  | {
      kind: 'filters';
    }
  | {
      kind: 'review';
      review: ParkingReview;
    };
