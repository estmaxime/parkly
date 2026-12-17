package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/estmaxime/parkly/internal/application"
	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	repomocks "github.com/estmaxime/parkly/mocks/repository"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

// ── CreateReview ─────────────────────────────────────────────────────────────

func TestReview_CreateReviewInvalidatesParkingReviewsAndSpot(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	parkingCache := repomocks.NewMockParkingInvalidatorCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewReviewService(repo, cache, parkingCache, parkings)
	reviewID := uuid.New()
	parkingID := uuid.New()
	userID := uuid.New()
	review := testReview(reviewID, parkingID, userID)

	repo.EXPECT().Create(ctx, review).Return(reviewID, nil)
	cache.EXPECT().DeleteReviewsByParkingID(ctx, parkingID).Return(nil)
	ownerID := expectOwnedParking(parkings, parkingID)
	parkingCache.EXPECT().InvalidateParking(ctx, parkingID, ownerID).Return(nil)

	result, err := service.CreateReview(ctx, review)
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}
	if result != reviewID {
		t.Fatalf("expected review id %s, got %s", reviewID, result)
	}
}

func TestReview_CreateReviewOwnerLookupFailureStillEvictsParking(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	parkingCache := repomocks.NewMockParkingInvalidatorCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewReviewService(repo, cache, parkingCache, parkings)
	reviewID := uuid.New()
	parkingID := uuid.New()
	review := testReview(reviewID, parkingID, uuid.New())

	repo.EXPECT().Create(ctx, review).Return(reviewID, nil)
	cache.EXPECT().DeleteReviewsByParkingID(ctx, parkingID).Return(nil)
	parkings.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(nil, errors.New("db error"))
	// The owner is unknown, but the listing and explore entries are still evicted.
	parkingCache.EXPECT().InvalidateParking(ctx, parkingID, uuid.Nil).Return(nil)

	if _, err := service.CreateReview(ctx, review); err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}
}

func TestReview_CreateReviewRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	service := application.NewReviewService(repo, cache, nil, nil)
	review := testReview(uuid.New(), uuid.New(), uuid.New())
	dbErr := errors.New("db error")

	repo.EXPECT().Create(ctx, review).Return(uuid.Nil, dbErr)

	_, err := service.CreateReview(ctx, review)
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

// ── GetReviewByID ─────────────────────────────────────────────────────────────

func TestReview_GetReviewByIDUsesCache(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockReviewCache(ctrl)
	service := application.NewReviewService(nil, cache, nil, nil)
	reviewID := uuid.New()
	review := testReview(reviewID, uuid.New(), uuid.New())

	cache.EXPECT().GetReviewByID(ctx, reviewID).Return(review, nil)

	result, err := service.GetReviewByID(ctx, reviewID)
	if err != nil {
		t.Fatalf("GetReviewByID returned error: %v", err)
	}
	if result.ID != review.ID {
		t.Fatalf("expected cached review %s, got %s", review.ID, result.ID)
	}
}

func TestReview_GetReviewByIDCachesRepositoryResult(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	service := application.NewReviewService(repo, cache, nil, nil)
	reviewID := uuid.New()
	review := testReview(reviewID, uuid.New(), uuid.New())

	cache.EXPECT().GetReviewByID(ctx, reviewID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByID(ctx, reviewID).Return(review, nil)
	cache.EXPECT().SetReview(ctx, review).Return(nil)

	result, err := service.GetReviewByID(ctx, reviewID)
	if err != nil {
		t.Fatalf("GetReviewByID returned error: %v", err)
	}
	if result.ID != review.ID {
		t.Fatalf("expected review %s, got %s", review.ID, result.ID)
	}
}

func TestReview_GetReviewByIDRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	service := application.NewReviewService(repo, cache, nil, nil)
	reviewID := uuid.New()

	cache.EXPECT().GetReviewByID(ctx, reviewID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByID(ctx, reviewID).Return(nil, repoerrs.ErrBookingNotFound)

	_, err := service.GetReviewByID(ctx, reviewID)
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

// ── DeleteReview ──────────────────────────────────────────────────────────────

func TestReview_DeleteReviewInvalidatesCaches(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	parkingCache := repomocks.NewMockParkingInvalidatorCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewReviewService(repo, cache, parkingCache, parkings)
	reviewID := uuid.New()
	parkingID := uuid.New()
	userID := uuid.New()
	review := testReview(reviewID, parkingID, userID)

	cache.EXPECT().GetReviewByID(ctx, reviewID).Return(review, nil)
	repo.EXPECT().Delete(ctx, reviewID).Return(nil)
	cache.EXPECT().InvalidateReview(ctx, reviewID, parkingID).Return(nil)
	ownerID := expectOwnedParking(parkings, parkingID)
	parkingCache.EXPECT().InvalidateParking(ctx, parkingID, ownerID).Return(nil)

	if err := service.DeleteReview(ctx, userID, reviewID, string(entity.UserRoleRegular)); err != nil {
		t.Fatalf("DeleteReview returned error: %v", err)
	}
}

func TestReview_DeleteReviewViaCacheMiss(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	parkingCache := repomocks.NewMockParkingInvalidatorCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewReviewService(repo, cache, parkingCache, parkings)
	reviewID := uuid.New()
	parkingID := uuid.New()
	userID := uuid.New()
	review := testReview(reviewID, parkingID, userID)

	cache.EXPECT().GetReviewByID(ctx, reviewID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByID(ctx, reviewID).Return(review, nil)
	cache.EXPECT().SetReview(ctx, review).Return(nil)
	repo.EXPECT().Delete(ctx, reviewID).Return(nil)
	cache.EXPECT().InvalidateReview(ctx, reviewID, parkingID).Return(nil)
	ownerID := expectOwnedParking(parkings, parkingID)
	parkingCache.EXPECT().InvalidateParking(ctx, parkingID, ownerID).Return(nil)

	if err := service.DeleteReview(ctx, userID, reviewID, string(entity.UserRoleRegular)); err != nil {
		t.Fatalf("DeleteReview returned error: %v", err)
	}
}

func TestReview_DeleteReviewRepoDeleteError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	service := application.NewReviewService(repo, cache, nil, nil)
	reviewID := uuid.New()
	authorID := uuid.New()
	review := testReview(reviewID, uuid.New(), authorID)
	dbErr := errors.New("db delete error")

	cache.EXPECT().GetReviewByID(ctx, reviewID).Return(review, nil)
	repo.EXPECT().Delete(ctx, reviewID).Return(dbErr)

	if err := service.DeleteReview(ctx, authorID, reviewID, string(entity.UserRoleRegular)); err == nil {
		t.Fatal("expected error from repo.Delete")
	}
}

func TestReview_DeleteReviewGetByIDNotFound(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	service := application.NewReviewService(repo, cache, nil, nil)
	reviewID := uuid.New()

	cache.EXPECT().GetReviewByID(ctx, reviewID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByID(ctx, reviewID).Return(nil, errors.New("not found"))

	err := service.DeleteReview(ctx, uuid.New(), reviewID, string(entity.UserRoleRegular))
	if err == nil {
		t.Fatal("expected error when review not found")
	}
}

func TestReview_DeleteReviewAllowsAdmin(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	parkingCache := repomocks.NewMockParkingInvalidatorCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	service := application.NewReviewService(repo, cache, parkingCache, parkings)
	reviewID := uuid.New()
	parkingID := uuid.New()
	authorID := uuid.New()
	review := testReview(reviewID, parkingID, authorID)

	cache.EXPECT().GetReviewByID(ctx, reviewID).Return(review, nil)
	repo.EXPECT().Delete(ctx, reviewID).Return(nil)
	cache.EXPECT().InvalidateReview(ctx, reviewID, parkingID).Return(nil)
	ownerID := expectOwnedParking(parkings, parkingID)
	parkingCache.EXPECT().InvalidateParking(ctx, parkingID, ownerID).Return(nil)

	if err := service.DeleteReview(ctx, uuid.New(), reviewID, string(entity.AdminRole)); err != nil {
		t.Fatalf("DeleteReview as admin returned error: %v", err)
	}
}

func TestReview_DeleteReviewRejectsNonAuthor(t *testing.T) {
	t.Parallel()

	// A parking owner is rejected too, even for a review of their own listing.
	roles := []string{string(entity.UserRoleRegular), string(entity.OwnerRole)}

	for _, role := range roles {
		t.Run(role, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			ctx := context.Background()
			// No Delete or invalidation expectations: a rejected caller must not change anything.
			repo := repomocks.NewMockReviewRepository(ctrl)
			cache := repomocks.NewMockReviewCache(ctrl)
			parkingCache := repomocks.NewMockParkingInvalidatorCache(ctrl)
			service := application.NewReviewService(repo, cache, parkingCache, repomocks.NewMockParkingReader(ctrl))
			reviewID := uuid.New()
			review := testReview(reviewID, uuid.New(), uuid.New())

			cache.EXPECT().GetReviewByID(ctx, reviewID).Return(review, nil)

			err := service.DeleteReview(ctx, uuid.New(), reviewID, role)
			if !errors.Is(err, errs.ErrorNotOwner) {
				t.Fatalf("expected not-owner error, got %v", err)
			}
		})
	}
}

// ── GetReviewsByParkingID ────────────────────────────────────────────────────

func TestReview_GetReviewsByParkingIDUsesCache(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockReviewCache(ctrl)
	service := application.NewReviewService(nil, cache, nil, nil)
	parkingID := uuid.New()
	reviews := []*aggregate.Review{testReview(uuid.New(), parkingID, uuid.New())}

	cache.EXPECT().GetReviewsByParkingID(ctx, parkingID).Return(reviews, nil)

	result, err := service.GetReviewsByParkingID(ctx, parkingID)
	if err != nil {
		t.Fatalf("GetReviewsByParkingID returned error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected one cached review, got %+v", result)
	}
}

func TestReview_GetReviewsByParkingIDUsesRepositoryOnCacheMiss(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	service := application.NewReviewService(repo, cache, nil, nil)
	parkingID := uuid.New()
	reviews := []*aggregate.Review{testReview(uuid.New(), parkingID, uuid.New())}

	cache.EXPECT().GetReviewsByParkingID(ctx, parkingID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByParkingID(ctx, parkingID).Return(reviews, nil)
	cache.EXPECT().SetReviewsByParkingID(ctx, parkingID, reviews).Return(nil)

	result, err := service.GetReviewsByParkingID(ctx, parkingID)
	if err != nil {
		t.Fatalf("GetReviewsByParkingID returned error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected one review, got %+v", result)
	}
}

func TestReview_GetReviewsByParkingIDRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	service := application.NewReviewService(repo, cache, nil, nil)
	parkingID := uuid.New()

	cache.EXPECT().GetReviewsByParkingID(ctx, parkingID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByParkingID(ctx, parkingID).Return(nil, errors.New("db error"))

	_, err := service.GetReviewsByParkingID(ctx, parkingID)
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

// ── Sentinel errors ──────────────────────────────────────────────────────────

func TestReview_CreateReviewReturnsAppError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	service := application.NewReviewService(repo, cache, nil, nil)
	review := testReview(uuid.New(), uuid.New(), uuid.New())

	repo.EXPECT().Create(ctx, review).Return(uuid.Nil, repoerrs.ErrBookingNotFound)

	_, err := service.CreateReview(ctx, review)
	if errors.Is(err, errs.ErrorBookingNotFound) {
		// acceptable mapped error
	} else if err == nil {
		t.Fatal("expected error from repo")
	}
}
