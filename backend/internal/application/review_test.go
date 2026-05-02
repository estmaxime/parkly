package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/PureTeamLead/parkly/internal/application"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/application/mocks"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func validReviewAggregate(t *testing.T, parkingID, userID uuid.UUID) *aggregate.Review {
	t.Helper()
	description := "great parking"
	review, err := aggregate.NewReview(
		entity.ParkingID(parkingID),
		entity.UserID(userID),
		&description,
		5,
		*entity.NewParkingPerks(true, true, true, false, true),
	)
	require.NoError(t, err)
	return review
}

type reviewDeps struct {
	repo  *mocks.MockReviewRepository
	cache *mocks.MockReviewCache
	inv   *mocks.MockParkingInvalidatorCache
	svc   *application.ReviewService
}

func newReviewDeps(t *testing.T) *reviewDeps {
	t.Helper()
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockReviewRepository(ctrl)
	cache := mocks.NewMockReviewCache(ctrl)
	inv := mocks.NewMockParkingInvalidatorCache(ctrl)
	return &reviewDeps{
		repo:  repo,
		cache: cache,
		inv:   inv,
		svc:   application.NewReviewService(repo, cache, inv),
	}
}

var errReviewCacheMiss = errors.New("cache miss")

func TestReviewService_CreateReview(t *testing.T) {
	t.Parallel()

	t.Run("success invalidates parking review list and parking cache", func(t *testing.T) {
		t.Parallel()
		d := newReviewDeps(t)
		parkingID := uuid.New()
		userID := uuid.New()
		review := validReviewAggregate(t, parkingID, userID)
		reviewID := uuid.New()

		gomock.InOrder(
			d.repo.EXPECT().Create(gomock.Any(), review).Return(reviewID, nil),
			d.cache.EXPECT().DeleteReviewsByParkingID(gomock.Any(), parkingID).Return(nil),
			d.inv.EXPECT().InvalidateParking(gomock.Any(), parkingID, userID).Return(nil),
		)

		id, err := d.svc.CreateReview(context.Background(), review)
		require.NoError(t, err)
		assert.Equal(t, reviewID, id)
	})

	t.Run("repo conflict is mapped to ReviewAlreadyExists", func(t *testing.T) {
		t.Parallel()
		d := newReviewDeps(t)

		d.repo.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			Return(uuid.Nil, repoerrs.ErrReviewAlreadyExists)

		_, err := d.svc.CreateReview(context.Background(), validReviewAggregate(t, uuid.New(), uuid.New()))
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorReviewAlreadyExists)
	})
}

func TestReviewService_GetReviewByID(t *testing.T) {
	t.Parallel()

	t.Run("cache hit bypasses repo", func(t *testing.T) {
		t.Parallel()
		d := newReviewDeps(t)
		expected := validReviewAggregate(t, uuid.New(), uuid.New())
		id := expected.ID.UUID()

		d.cache.EXPECT().GetReviewByID(gomock.Any(), id).Return(expected, nil)

		result, err := d.svc.GetReviewByID(context.Background(), id)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("cache miss falls back to repo and caches result", func(t *testing.T) {
		t.Parallel()
		d := newReviewDeps(t)
		expected := validReviewAggregate(t, uuid.New(), uuid.New())
		id := expected.ID.UUID()

		gomock.InOrder(
			d.cache.EXPECT().GetReviewByID(gomock.Any(), id).Return(nil, errReviewCacheMiss),
			d.repo.EXPECT().GetByID(gomock.Any(), id).Return(expected, nil),
			d.cache.EXPECT().SetReview(gomock.Any(), expected).Return(nil),
		)

		result, err := d.svc.GetReviewByID(context.Background(), id)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("repo not found is mapped", func(t *testing.T) {
		t.Parallel()
		d := newReviewDeps(t)
		id := uuid.New()

		d.cache.EXPECT().GetReviewByID(gomock.Any(), id).Return(nil, errReviewCacheMiss)
		d.repo.EXPECT().GetByID(gomock.Any(), id).Return(nil, repoerrs.ErrReviewNotFound)

		_, err := d.svc.GetReviewByID(context.Background(), id)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorReviewNotFound)
	})
}

func TestReviewService_GetReviewsByParkingID(t *testing.T) {
	t.Parallel()

	t.Run("cache hit bypasses repo", func(t *testing.T) {
		t.Parallel()
		d := newReviewDeps(t)
		parkingID := uuid.New()
		expected := []*aggregate.Review{validReviewAggregate(t, parkingID, uuid.New())}

		d.cache.EXPECT().GetReviewsByParkingID(gomock.Any(), parkingID).Return(expected, nil)

		result, err := d.svc.GetReviewsByParkingID(context.Background(), parkingID)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("cache miss falls back to repo and caches result", func(t *testing.T) {
		t.Parallel()
		d := newReviewDeps(t)
		parkingID := uuid.New()
		expected := []*aggregate.Review{validReviewAggregate(t, parkingID, uuid.New())}

		gomock.InOrder(
			d.cache.EXPECT().GetReviewsByParkingID(gomock.Any(), parkingID).Return(nil, errReviewCacheMiss),
			d.repo.EXPECT().GetByParkingID(gomock.Any(), parkingID).Return(expected, nil),
			d.cache.EXPECT().SetReviewsByParkingID(gomock.Any(), parkingID, expected).Return(nil),
		)

		result, err := d.svc.GetReviewsByParkingID(context.Background(), parkingID)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})
}

func TestReviewService_DeleteReview(t *testing.T) {
	t.Parallel()

	t.Run("deletes review and invalidates caches", func(t *testing.T) {
		t.Parallel()
		d := newReviewDeps(t)
		parkingID := uuid.New()
		userID := uuid.New()
		review := validReviewAggregate(t, parkingID, userID)
		reviewID := review.ID.UUID()

		gomock.InOrder(
			d.cache.EXPECT().GetReviewByID(gomock.Any(), reviewID).Return(review, nil),
			d.repo.EXPECT().Delete(gomock.Any(), reviewID).Return(nil),
			d.cache.EXPECT().InvalidateReview(gomock.Any(), reviewID, parkingID).Return(nil),
			d.inv.EXPECT().InvalidateParking(gomock.Any(), parkingID, userID).Return(nil),
		)

		err := d.svc.DeleteReview(context.Background(), reviewID)
		require.NoError(t, err)
	})

	t.Run("delete repo not found is mapped", func(t *testing.T) {
		t.Parallel()
		d := newReviewDeps(t)
		review := validReviewAggregate(t, uuid.New(), uuid.New())
		reviewID := review.ID.UUID()

		d.cache.EXPECT().GetReviewByID(gomock.Any(), reviewID).Return(review, nil)
		d.repo.EXPECT().Delete(gomock.Any(), reviewID).Return(repoerrs.ErrReviewNotFound)

		err := d.svc.DeleteReview(context.Background(), reviewID)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorReviewNotFound)
	})
}
