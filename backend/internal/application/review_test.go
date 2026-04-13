package application_test

import (
	"context"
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

func newReviewService(
	repo *mocks.FakeReviewRepo,
	cache *mocks.FakeReviewCache,
	invalidator *mocks.FakeReviewParkingInvalidator,
) *application.ReviewService {
	return application.NewReviewService(repo, cache, invalidator)
}

func TestReviewService_CreateReview(t *testing.T) {
	t.Parallel()

	t.Run("success invalidates parking review list and parking cache", func(t *testing.T) {
		t.Parallel()

		parkingID := uuid.New()
		userID := uuid.New()
		review := validReviewAggregate(t, parkingID, userID)
		reviewID := uuid.New()

		deleteListCalled := false
		parkingInvalidated := false

		repo := &mocks.FakeReviewRepo{
			CreateFn: func(_ context.Context, gotReview *aggregate.Review) (uuid.UUID, error) {
				assert.Equal(t, review, gotReview)
				return reviewID, nil
			},
		}
		cache := &mocks.FakeReviewCache{
			DeleteReviewsByParkingIDFn: func(_ context.Context, id uuid.UUID) error {
				deleteListCalled = true
				assert.Equal(t, parkingID, id)
				return nil
			},
		}
		invalidator := &mocks.FakeReviewParkingInvalidator{
			InvalidateParkingFn: func(_ context.Context, id uuid.UUID, ownerID uuid.UUID) error {
				parkingInvalidated = true
				assert.Equal(t, parkingID, id)
				assert.Equal(t, userID, ownerID)
				return nil
			},
		}

		id, err := newReviewService(repo, cache, invalidator).CreateReview(context.Background(), review)
		require.NoError(t, err)
		assert.Equal(t, reviewID, id)
		assert.True(t, deleteListCalled)
		assert.True(t, parkingInvalidated)
	})

	t.Run("repo conflict is mapped", func(t *testing.T) {
		t.Parallel()

		repo := &mocks.FakeReviewRepo{
			CreateFn: func(_ context.Context, _ *aggregate.Review) (uuid.UUID, error) {
				return uuid.Nil, repoerrs.ErrReviewAlreadyExists
			},
		}

		_, err := newReviewService(repo, &mocks.FakeReviewCache{}, &mocks.FakeReviewParkingInvalidator{}).
			CreateReview(context.Background(), validReviewAggregate(t, uuid.New(), uuid.New()))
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

		expected := validReviewAggregate(t, uuid.New(), uuid.New())
		repoCalled := false

		cache := &mocks.FakeReviewCache{
			GetReviewByIDFn: func(_ context.Context, id uuid.UUID) (*aggregate.Review, error) {
				assert.Equal(t, expected.ID.UUID(), id)
				return expected, nil
			},
		}
		repo := &mocks.FakeReviewRepo{
			GetByIDFn: func(_ context.Context, _ uuid.UUID) (*aggregate.Review, error) {
				repoCalled = true
				return nil, nil
			},
		}

		result, err := newReviewService(repo, cache, &mocks.FakeReviewParkingInvalidator{}).
			GetReviewByID(context.Background(), expected.ID.UUID())
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.False(t, repoCalled)
	})

	t.Run("cache miss falls back to repo and caches result", func(t *testing.T) {
		t.Parallel()

		expected := validReviewAggregate(t, uuid.New(), uuid.New())
		setCalled := false

		repo := &mocks.FakeReviewRepo{
			GetByIDFn: func(_ context.Context, id uuid.UUID) (*aggregate.Review, error) {
				assert.Equal(t, expected.ID.UUID(), id)
				return expected, nil
			},
		}
		cache := &mocks.FakeReviewCache{
			SetReviewFn: func(_ context.Context, review *aggregate.Review) error {
				setCalled = true
				assert.Equal(t, expected, review)
				return nil
			},
		}

		result, err := newReviewService(repo, cache, &mocks.FakeReviewParkingInvalidator{}).
			GetReviewByID(context.Background(), expected.ID.UUID())
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.True(t, setCalled)
	})

	t.Run("repo not found is mapped", func(t *testing.T) {
		t.Parallel()

		repo := &mocks.FakeReviewRepo{
			GetByIDFn: func(_ context.Context, _ uuid.UUID) (*aggregate.Review, error) {
				return nil, repoerrs.ErrReviewNotFound
			},
		}

		_, err := newReviewService(repo, &mocks.FakeReviewCache{}, &mocks.FakeReviewParkingInvalidator{}).
			GetReviewByID(context.Background(), uuid.New())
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

		parkingID := uuid.New()
		expected := []*aggregate.Review{validReviewAggregate(t, parkingID, uuid.New())}
		repoCalled := false

		cache := &mocks.FakeReviewCache{
			GetReviewsByParkingIDFn: func(_ context.Context, id uuid.UUID) ([]*aggregate.Review, error) {
				assert.Equal(t, parkingID, id)
				return expected, nil
			},
		}
		repo := &mocks.FakeReviewRepo{
			GetByParkingIDFn: func(_ context.Context, _ uuid.UUID) ([]*aggregate.Review, error) {
				repoCalled = true
				return nil, nil
			},
		}

		result, err := newReviewService(repo, cache, &mocks.FakeReviewParkingInvalidator{}).
			GetReviewsByParkingID(context.Background(), parkingID)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.False(t, repoCalled)
	})

	t.Run("cache miss falls back to repo and caches result", func(t *testing.T) {
		t.Parallel()

		parkingID := uuid.New()
		expected := []*aggregate.Review{validReviewAggregate(t, parkingID, uuid.New())}
		setCalled := false

		repo := &mocks.FakeReviewRepo{
			GetByParkingIDFn: func(_ context.Context, id uuid.UUID) ([]*aggregate.Review, error) {
				assert.Equal(t, parkingID, id)
				return expected, nil
			},
		}
		cache := &mocks.FakeReviewCache{
			SetReviewsByParkingIDFn: func(_ context.Context, id uuid.UUID, reviews []*aggregate.Review) error {
				setCalled = true
				assert.Equal(t, parkingID, id)
				assert.Equal(t, expected, reviews)
				return nil
			},
		}

		result, err := newReviewService(repo, cache, &mocks.FakeReviewParkingInvalidator{}).
			GetReviewsByParkingID(context.Background(), parkingID)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.True(t, setCalled)
	})
}

func TestReviewService_DeleteReview(t *testing.T) {
	t.Parallel()

	t.Run("deletes review and invalidates caches", func(t *testing.T) {
		t.Parallel()

		parkingID := uuid.New()
		userID := uuid.New()
		review := validReviewAggregate(t, parkingID, userID)

		deleteCalled := false
		invalidateCalled := false
		parkingInvalidated := false

		cache := &mocks.FakeReviewCache{
			GetReviewByIDFn: func(_ context.Context, id uuid.UUID) (*aggregate.Review, error) {
				assert.Equal(t, review.ID.UUID(), id)
				return review, nil
			},
			InvalidateReviewFn: func(_ context.Context, reviewID, gotParkingID uuid.UUID) error {
				invalidateCalled = true
				assert.Equal(t, review.ID.UUID(), reviewID)
				assert.Equal(t, parkingID, gotParkingID)
				return nil
			},
		}
		repo := &mocks.FakeReviewRepo{
			DeleteFn: func(_ context.Context, id uuid.UUID) error {
				deleteCalled = true
				assert.Equal(t, review.ID.UUID(), id)
				return nil
			},
		}
		invalidator := &mocks.FakeReviewParkingInvalidator{
			InvalidateParkingFn: func(_ context.Context, id uuid.UUID, ownerID uuid.UUID) error {
				parkingInvalidated = true
				assert.Equal(t, parkingID, id)
				assert.Equal(t, userID, ownerID)
				return nil
			},
		}

		err := newReviewService(repo, cache, invalidator).
			DeleteReview(context.Background(), review.ID.UUID())
		require.NoError(t, err)
		assert.True(t, deleteCalled)
		assert.True(t, invalidateCalled)
		assert.True(t, parkingInvalidated)
	})

	t.Run("delete repo not found is mapped", func(t *testing.T) {
		t.Parallel()

		review := validReviewAggregate(t, uuid.New(), uuid.New())
		cache := &mocks.FakeReviewCache{
			GetReviewByIDFn: func(_ context.Context, _ uuid.UUID) (*aggregate.Review, error) {
				return review, nil
			},
		}
		repo := &mocks.FakeReviewRepo{
			DeleteFn: func(_ context.Context, _ uuid.UUID) error {
				return repoerrs.ErrReviewNotFound
			},
		}

		err := newReviewService(repo, cache, &mocks.FakeReviewParkingInvalidator{}).
			DeleteReview(context.Background(), review.ID.UUID())
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorReviewNotFound)
	})
}
