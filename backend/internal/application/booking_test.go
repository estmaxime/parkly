package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/application/dto"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/application/mocks"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validBookingAggregate(t *testing.T) *aggregate.Booking {
	t.Helper()
	now := time.Now()
	booking, err := aggregate.NewBooking(
		entity.NewParkingID(),
		entity.NewUserID(),
		now.Add(time.Hour),
		now.Add(2*time.Hour),
		25.0,
	)
	require.NoError(t, err)
	return booking
}

func newBookingService(
	repo *mocks.FakeBookingRepo,
	cache *mocks.FakeBookingCache,
	invalidator *mocks.FakeParkingBookingInvalidator,
) *application.BookingService {
	return application.NewBookingService(repo, cache, invalidator)
}

func TestBookingService_CreateBooking(t *testing.T) {
	t.Parallel()

	t.Run("success creates booking and invalidates related caches", func(t *testing.T) {
		t.Parallel()

		parkingID := uuid.New()
		userID := uuid.New()
		startTime := time.Now().Add(time.Hour)
		endTime := startTime.Add(2 * time.Hour)
		bookingID := uuid.New()

		var created *aggregate.Booking
		setCalled := false
		deleteListCalled := false
		parkingInvalidated := false

		repo := &mocks.FakeBookingRepo{
			CreateFn: func(_ context.Context, booking *aggregate.Booking) (uuid.UUID, error) {
				created = booking
				assert.Equal(t, entity.ParkingID(parkingID), booking.ParkingID)
				assert.Equal(t, entity.UserID(userID), booking.UserID)
				assert.Equal(t, startTime, booking.StartTime)
				assert.Equal(t, endTime, booking.EndTime)
				assert.Equal(t, 25.0, booking.TotalPrice)
				assert.Equal(t, entity.BookingStatusPending, booking.Status)
				return bookingID, nil
			},
		}
		cache := &mocks.FakeBookingCache{
			SetBookingFn: func(_ context.Context, booking *aggregate.Booking) error {
				setCalled = true
				assert.Equal(t, bookingID, booking.ID.UUID())
				return nil
			},
			DeleteBookingsByUserIDFn: func(_ context.Context, id uuid.UUID) error {
				deleteListCalled = true
				assert.Equal(t, userID, id)
				return nil
			},
		}
		invalidator := &mocks.FakeParkingBookingInvalidator{
			InvalidateParkingFn: func(_ context.Context, id uuid.UUID, ownerID uuid.UUID) error {
				parkingInvalidated = true
				assert.Equal(t, parkingID, id)
				assert.Equal(t, userID, ownerID)
				return nil
			},
		}

		result, err := newBookingService(repo, cache, invalidator).
			CreateBooking(context.Background(), parkingID, userID, startTime, endTime, 25.0)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.NotNil(t, created)
		assert.Equal(t, bookingID, result.ID.UUID())
		assert.True(t, setCalled)
		assert.True(t, deleteListCalled)
		assert.True(t, parkingInvalidated)
	})

	t.Run("invalid payload returns validation error", func(t *testing.T) {
		t.Parallel()

		startTime := time.Now().Add(2 * time.Hour)
		endTime := time.Now().Add(time.Hour)

		_, err := newBookingService(&mocks.FakeBookingRepo{}, &mocks.FakeBookingCache{}, &mocks.FakeParkingBookingInvalidator{}).
			CreateBooking(context.Background(), uuid.New(), uuid.New(), startTime, endTime, 25.0)
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, "invalid booking payload", appErr.Message)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})

	t.Run("repo error is mapped", func(t *testing.T) {
		t.Parallel()

		repo := &mocks.FakeBookingRepo{
			CreateFn: func(_ context.Context, _ *aggregate.Booking) (uuid.UUID, error) {
				return uuid.Nil, errors.New("db down")
			},
		}

		_, err := newBookingService(repo, &mocks.FakeBookingCache{}, &mocks.FakeParkingBookingInvalidator{}).
			CreateBooking(context.Background(), uuid.New(), uuid.New(), time.Now().Add(time.Hour), time.Now().Add(2*time.Hour), 25.0)
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInternal)
	})
}

func TestBookingService_GetBookingByID(t *testing.T) {
	t.Parallel()

	t.Run("cache hit bypasses repo", func(t *testing.T) {
		t.Parallel()

		expected := validBookingAggregate(t)
		repoCalled := false

		cache := &mocks.FakeBookingCache{
			GetBookingByIDFn: func(_ context.Context, id uuid.UUID) (*aggregate.Booking, error) {
				assert.Equal(t, expected.ID.UUID(), id)
				return expected, nil
			},
		}
		repo := &mocks.FakeBookingRepo{
			GetByIDFn: func(_ context.Context, _ entity.BookingID) (*aggregate.Booking, error) {
				repoCalled = true
				return nil, nil
			},
		}

		result, err := newBookingService(repo, cache, &mocks.FakeParkingBookingInvalidator{}).
			GetBookingByID(context.Background(), expected.ID.UUID())
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.False(t, repoCalled)
	})

	t.Run("cache miss falls back to repo and caches result", func(t *testing.T) {
		t.Parallel()

		expected := validBookingAggregate(t)
		setCalled := false

		repo := &mocks.FakeBookingRepo{
			GetByIDFn: func(_ context.Context, id entity.BookingID) (*aggregate.Booking, error) {
				assert.Equal(t, expected.ID.UUID(), id.UUID())
				return expected, nil
			},
		}
		cache := &mocks.FakeBookingCache{
			SetBookingFn: func(_ context.Context, booking *aggregate.Booking) error {
				setCalled = true
				assert.Equal(t, expected, booking)
				return nil
			},
		}

		result, err := newBookingService(repo, cache, &mocks.FakeParkingBookingInvalidator{}).
			GetBookingByID(context.Background(), expected.ID.UUID())
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.True(t, setCalled)
	})

	t.Run("repo not found returns mapped error", func(t *testing.T) {
		t.Parallel()

		repo := &mocks.FakeBookingRepo{
			GetByIDFn: func(_ context.Context, _ entity.BookingID) (*aggregate.Booking, error) {
				return nil, repoerrs.ErrBookingNotFound
			},
		}

		_, err := newBookingService(repo, &mocks.FakeBookingCache{}, &mocks.FakeParkingBookingInvalidator{}).
			GetBookingByID(context.Background(), uuid.New())
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorBookingNotFound)
	})
}

func TestBookingService_GetBookingsByUserID(t *testing.T) {
	t.Parallel()

	t.Run("offset zero cache hit returns cached list", func(t *testing.T) {
		t.Parallel()

		userID := uuid.New()
		expected := []*aggregate.Booking{validBookingAggregate(t)}
		repoCalled := false

		cache := &mocks.FakeBookingCache{
			GetBookingsByUserIDFn: func(_ context.Context, id uuid.UUID) ([]*aggregate.Booking, error) {
				assert.Equal(t, userID, id)
				return expected, nil
			},
		}
		repo := &mocks.FakeBookingRepo{
			GetByUserIDFn: func(_ context.Context, _ entity.UserID, _, _ uint64) ([]*aggregate.Booking, error) {
				repoCalled = true
				return nil, nil
			},
		}

		result, err := newBookingService(repo, cache, &mocks.FakeParkingBookingInvalidator{}).
			GetBookingsByUserID(context.Background(), userID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.False(t, repoCalled)
	})

	t.Run("offset zero cache miss queries repo and caches result", func(t *testing.T) {
		t.Parallel()

		userID := uuid.New()
		expected := []*aggregate.Booking{validBookingAggregate(t)}
		setCalled := false

		repo := &mocks.FakeBookingRepo{
			GetByUserIDFn: func(_ context.Context, id entity.UserID, limit, offset uint64) ([]*aggregate.Booking, error) {
				assert.Equal(t, userID, id.UUID())
				assert.Equal(t, uint64(10), limit)
				assert.Equal(t, uint64(0), offset)
				return expected, nil
			},
		}
		cache := &mocks.FakeBookingCache{
			SetBookingsByUserIDFn: func(_ context.Context, id uuid.UUID, bookings []*aggregate.Booking) error {
				setCalled = true
				assert.Equal(t, userID, id)
				assert.Equal(t, expected, bookings)
				return nil
			},
		}

		result, err := newBookingService(repo, cache, &mocks.FakeParkingBookingInvalidator{}).
			GetBookingsByUserID(context.Background(), userID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.True(t, setCalled)
	})

	t.Run("non-zero offset bypasses cache", func(t *testing.T) {
		t.Parallel()

		userID := uuid.New()
		expected := []*aggregate.Booking{validBookingAggregate(t)}
		cacheChecked := false

		cache := &mocks.FakeBookingCache{
			GetBookingsByUserIDFn: func(_ context.Context, _ uuid.UUID) ([]*aggregate.Booking, error) {
				cacheChecked = true
				return nil, errors.New("should not be called")
			},
		}
		repo := &mocks.FakeBookingRepo{
			GetByUserIDFn: func(_ context.Context, _ entity.UserID, _, _ uint64) ([]*aggregate.Booking, error) {
				return expected, nil
			},
		}

		result, err := newBookingService(repo, cache, &mocks.FakeParkingBookingInvalidator{}).
			GetBookingsByUserID(context.Background(), userID, 10, 5)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.False(t, cacheChecked)
	})
}

func TestBookingService_GetBookingsByParkingID(t *testing.T) {
	t.Parallel()

	parkingID := uuid.New()
	expected := []*aggregate.Booking{validBookingAggregate(t)}
	repo := &mocks.FakeBookingRepo{
		GetByParkingIDFn: func(_ context.Context, id entity.ParkingID, limit, offset uint64) ([]*aggregate.Booking, error) {
			assert.Equal(t, parkingID, id.UUID())
			assert.Equal(t, uint64(10), limit)
			assert.Equal(t, uint64(1), offset)
			return expected, nil
		},
	}

	result, err := newBookingService(repo, &mocks.FakeBookingCache{}, &mocks.FakeParkingBookingInvalidator{}).
		GetBookingsByParkingID(context.Background(), parkingID, 10, 1)
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestBookingService_GetAllBookings(t *testing.T) {
	t.Parallel()

	filter := &dto.BookingFilter{}
	expected := []*aggregate.Booking{validBookingAggregate(t)}
	repo := &mocks.FakeBookingRepo{
		GetAllFn: func(_ context.Context, got *dto.BookingFilter, limit, offset uint64) ([]*aggregate.Booking, error) {
			assert.Equal(t, filter, got)
			assert.Equal(t, uint64(20), limit)
			assert.Equal(t, uint64(5), offset)
			return expected, nil
		},
	}

	result, err := newBookingService(repo, &mocks.FakeBookingCache{}, &mocks.FakeParkingBookingInvalidator{}).
		GetAllBookings(context.Background(), filter, 20, 5)
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestBookingService_DeleteBooking(t *testing.T) {
	t.Parallel()

	t.Run("success deletes booking and invalidates caches", func(t *testing.T) {
		t.Parallel()

		booking := validBookingAggregate(t)
		deleteCalled := false
		invalidateCalled := false
		parkingInvalidated := false

		cache := &mocks.FakeBookingCache{
			GetBookingByIDFn: func(_ context.Context, id uuid.UUID) (*aggregate.Booking, error) {
				assert.Equal(t, booking.ID.UUID(), id)
				return booking, nil
			},
			InvalidateBookingFn: func(_ context.Context, bookingID, userID uuid.UUID) error {
				invalidateCalled = true
				assert.Equal(t, booking.ID.UUID(), bookingID)
				assert.Equal(t, booking.UserID.UUID(), userID)
				return nil
			},
		}
		repo := &mocks.FakeBookingRepo{
			DeleteFn: func(_ context.Context, id entity.BookingID) error {
				deleteCalled = true
				assert.Equal(t, booking.ID.UUID(), id.UUID())
				return nil
			},
		}
		invalidator := &mocks.FakeParkingBookingInvalidator{
			InvalidateParkingFn: func(_ context.Context, id uuid.UUID, ownerID uuid.UUID) error {
				parkingInvalidated = true
				assert.Equal(t, booking.ParkingID.UUID(), id)
				assert.Equal(t, booking.UserID.UUID(), ownerID)
				return nil
			},
		}

		err := newBookingService(repo, cache, invalidator).DeleteBooking(context.Background(), booking.ID.UUID())
		require.NoError(t, err)
		assert.True(t, deleteCalled)
		assert.True(t, invalidateCalled)
		assert.True(t, parkingInvalidated)
	})

	t.Run("get booking failure is returned", func(t *testing.T) {
		t.Parallel()

		repo := &mocks.FakeBookingRepo{
			GetByIDFn: func(_ context.Context, _ entity.BookingID) (*aggregate.Booking, error) {
				return nil, repoerrs.ErrBookingNotFound
			},
		}

		err := newBookingService(repo, &mocks.FakeBookingCache{}, &mocks.FakeParkingBookingInvalidator{}).
			DeleteBooking(context.Background(), uuid.New())
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorBookingNotFound)
	})
}

func TestBookingService_ChangeBookingStatus(t *testing.T) {
	t.Parallel()

	t.Run("success updates status and invalidates user list cache", func(t *testing.T) {
		t.Parallel()

		booking := validBookingAggregate(t)
		changeCalled := false
		setCalled := false
		deleteListCalled := false

		cache := &mocks.FakeBookingCache{
			GetBookingByIDFn: func(_ context.Context, id uuid.UUID) (*aggregate.Booking, error) {
				assert.Equal(t, booking.ID.UUID(), id)
				return booking, nil
			},
			SetBookingFn: func(_ context.Context, updated *aggregate.Booking) error {
				setCalled = true
				assert.Equal(t, entity.BookingStatusActive, updated.Status)
				return nil
			},
			DeleteBookingsByUserIDFn: func(_ context.Context, userID uuid.UUID) error {
				deleteListCalled = true
				assert.Equal(t, booking.UserID.UUID(), userID)
				return nil
			},
		}
		repo := &mocks.FakeBookingRepo{
			ChangeStatusFn: func(_ context.Context, id entity.BookingID, status entity.BookingStatus) error {
				changeCalled = true
				assert.Equal(t, booking.ID.UUID(), id.UUID())
				assert.Equal(t, entity.BookingStatusActive, status)
				return nil
			},
		}

		err := newBookingService(repo, cache, &mocks.FakeParkingBookingInvalidator{}).
			ChangeBookingStatus(context.Background(), booking.ID.UUID(), string(entity.BookingStatusActive))
		require.NoError(t, err)
		assert.True(t, changeCalled)
		assert.True(t, setCalled)
		assert.True(t, deleteListCalled)
	})

	t.Run("invalid status returns validation error", func(t *testing.T) {
		t.Parallel()

		err := newBookingService(&mocks.FakeBookingRepo{}, &mocks.FakeBookingCache{}, &mocks.FakeParkingBookingInvalidator{}).
			ChangeBookingStatus(context.Background(), uuid.New(), "archived")
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, "invalid booking status", appErr.Message)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})

	t.Run("invalid status transition returns validation error", func(t *testing.T) {
		t.Parallel()

		booking := validBookingAggregate(t)
		cache := &mocks.FakeBookingCache{
			GetBookingByIDFn: func(_ context.Context, _ uuid.UUID) (*aggregate.Booking, error) {
				return booking, nil
			},
		}

		err := newBookingService(&mocks.FakeBookingRepo{}, cache, &mocks.FakeParkingBookingInvalidator{}).
			ChangeBookingStatus(context.Background(), booking.ID.UUID(), string(entity.BookingStatusCompleted))
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, "invalid booking status transition", appErr.Message)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})
}
