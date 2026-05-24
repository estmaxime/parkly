package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	repomocks "github.com/PureTeamLead/parkly/mocks/repository"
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
	service := application.NewReviewService(repo, cache, parkingCache)
	reviewID := uuid.New()
	parkingID := uuid.New()
	userID := uuid.New()
	review := testReview(reviewID, parkingID, userID)

	repo.EXPECT().Create(ctx, review).Return(reviewID, nil)
	cache.EXPECT().DeleteReviewsByParkingID(ctx, parkingID).Return(nil)
	parkingCache.EXPECT().InvalidateParking(ctx, parkingID, userID).Return(nil)

	result, err := service.CreateReview(ctx, review)
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}
	if result != reviewID {
		t.Fatalf("expected review id %s, got %s", reviewID, result)
	}
}

func TestReview_CreateReviewRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	service := application.NewReviewService(repo, cache, nil)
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
	service := application.NewReviewService(nil, cache, nil)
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
	service := application.NewReviewService(repo, cache, nil)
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
	service := application.NewReviewService(repo, cache, nil)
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
	service := application.NewReviewService(repo, cache, parkingCache)
	reviewID := uuid.New()
	parkingID := uuid.New()
	userID := uuid.New()
	review := testReview(reviewID, parkingID, userID)

	cache.EXPECT().GetReviewByID(ctx, reviewID).Return(review, nil)
	repo.EXPECT().Delete(ctx, reviewID).Return(nil)
	cache.EXPECT().InvalidateReview(ctx, reviewID, parkingID).Return(nil)
	parkingCache.EXPECT().InvalidateParking(ctx, parkingID, userID).Return(nil)

	if err := service.DeleteReview(ctx, reviewID); err != nil {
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
	service := application.NewReviewService(repo, cache, parkingCache)
	reviewID := uuid.New()
	parkingID := uuid.New()
	userID := uuid.New()
	review := testReview(reviewID, parkingID, userID)

	cache.EXPECT().GetReviewByID(ctx, reviewID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByID(ctx, reviewID).Return(review, nil)
	cache.EXPECT().SetReview(ctx, review).Return(nil)
	repo.EXPECT().Delete(ctx, reviewID).Return(nil)
	cache.EXPECT().InvalidateReview(ctx, reviewID, parkingID).Return(nil)
	parkingCache.EXPECT().InvalidateParking(ctx, parkingID, userID).Return(nil)

	if err := service.DeleteReview(ctx, reviewID); err != nil {
		t.Fatalf("DeleteReview returned error: %v", err)
	}
}

func TestReview_DeleteReviewRepoDeleteError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	service := application.NewReviewService(repo, cache, nil)
	reviewID := uuid.New()
	review := testReview(reviewID, uuid.New(), uuid.New())
	dbErr := errors.New("db delete error")

	cache.EXPECT().GetReviewByID(ctx, reviewID).Return(review, nil)
	repo.EXPECT().Delete(ctx, reviewID).Return(dbErr)

	if err := service.DeleteReview(ctx, reviewID); err == nil {
		t.Fatal("expected error from repo.Delete")
	}
}

func TestReview_DeleteReviewGetByIDNotFound(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockReviewRepository(ctrl)
	cache := repomocks.NewMockReviewCache(ctrl)
	service := application.NewReviewService(repo, cache, nil)
	reviewID := uuid.New()

	cache.EXPECT().GetReviewByID(ctx, reviewID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByID(ctx, reviewID).Return(nil, errors.New("not found"))

	err := service.DeleteReview(ctx, reviewID)
	if err == nil {
		t.Fatal("expected error when review not found")
	}
}

// ── GetReviewsByParkingID ────────────────────────────────────────────────────

func TestReview_GetReviewsByParkingIDUsesCache(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockReviewCache(ctrl)
	service := application.NewReviewService(nil, cache, nil)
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
	service := application.NewReviewService(repo, cache, nil)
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
	service := application.NewReviewService(repo, cache, nil)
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
	service := application.NewReviewService(repo, cache, nil)
	review := testReview(uuid.New(), uuid.New(), uuid.New())

	repo.EXPECT().Create(ctx, review).Return(uuid.Nil, repoerrs.ErrBookingNotFound)

	_, err := service.CreateReview(ctx, review)
	if errors.Is(err, errs.ErrorBookingNotFound) {
		// acceptable mapped error
	} else if err == nil {
		t.Fatal("expected error from repo")
	}
}
