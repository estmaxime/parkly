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
	"go.uber.org/mock/gomock"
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

type bookingDeps struct {
	repo  *mocks.MockBookingRepository
	cache *mocks.MockBookingCache
	inv   *mocks.MockParkingBookingInvalidatorCache
	svc   *application.BookingService
}

func newBookingDeps(t *testing.T) *bookingDeps {
	t.Helper()
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockBookingRepository(ctrl)
	cache := mocks.NewMockBookingCache(ctrl)
	inv := mocks.NewMockParkingBookingInvalidatorCache(ctrl)
	return &bookingDeps{
		repo:  repo,
		cache: cache,
		inv:   inv,
		svc:   application.NewBookingService(repo, cache, inv),
	}
}

var errBookingCacheMiss = errors.New("cache miss")

func TestBookingService_CreateBooking(t *testing.T) {
	t.Parallel()

	t.Run("success creates booking and invalidates related caches", func(t *testing.T) {
		t.Parallel()

		d := newBookingDeps(t)
		parkingID := uuid.New()
		userID := uuid.New()
		startTime := time.Now().Add(time.Hour)
		endTime := startTime.Add(2 * time.Hour)
		bookingID := uuid.New()

		gomock.InOrder(
			d.repo.EXPECT().
				Create(gomock.Any(), gomock.Cond(func(b *aggregate.Booking) bool {
					return b.ParkingID == entity.ParkingID(parkingID) &&
						b.UserID == entity.UserID(userID) &&
						b.StartTime.Equal(startTime) &&
						b.EndTime.Equal(endTime) &&
						b.TotalPrice == 25.0 &&
						b.Status == entity.BookingStatusPending
				})).
				Return(bookingID, nil),
			d.cache.EXPECT().
				SetBooking(gomock.Any(), gomock.Cond(func(b *aggregate.Booking) bool {
					return b.ID.UUID() == bookingID
				})).
				Return(nil),
			d.cache.EXPECT().DeleteBookingsByUserID(gomock.Any(), userID).Return(nil),
			d.inv.EXPECT().InvalidateParking(gomock.Any(), parkingID, userID).Return(nil),
		)

		result, err := d.svc.CreateBooking(context.Background(), parkingID, userID, startTime, endTime, 25.0)
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, bookingID, result.ID.UUID())
	})

	t.Run("invalid payload (end before start) returns validation error and skips repo", func(t *testing.T) {
		t.Parallel()

		d := newBookingDeps(t)
		startTime := time.Now().Add(2 * time.Hour)
		endTime := time.Now().Add(time.Hour)

		_, err := d.svc.CreateBooking(context.Background(), uuid.New(), uuid.New(), startTime, endTime, 25.0)
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, "invalid booking payload", appErr.Message)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})

	t.Run("repo error is mapped and cache layer is not touched", func(t *testing.T) {
		t.Parallel()

		d := newBookingDeps(t)
		d.repo.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			Return(uuid.Nil, errors.New("db down"))

		_, err := d.svc.CreateBooking(
			context.Background(), uuid.New(), uuid.New(),
			time.Now().Add(time.Hour), time.Now().Add(2*time.Hour), 25.0,
		)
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

		d := newBookingDeps(t)
		expected := validBookingAggregate(t)
		id := expected.ID.UUID()

		d.cache.EXPECT().GetBookingByID(gomock.Any(), id).Return(expected, nil)

		result, err := d.svc.GetBookingByID(context.Background(), id)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("cache miss falls back to repo and caches result", func(t *testing.T) {
		t.Parallel()

		d := newBookingDeps(t)
		expected := validBookingAggregate(t)
		id := expected.ID.UUID()

		gomock.InOrder(
			d.cache.EXPECT().GetBookingByID(gomock.Any(), id).Return(nil, errBookingCacheMiss),
			d.repo.EXPECT().GetByID(gomock.Any(), entity.BookingID(id)).Return(expected, nil),
			d.cache.EXPECT().SetBooking(gomock.Any(), expected).Return(nil),
		)

		result, err := d.svc.GetBookingByID(context.Background(), id)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("repo not found returns mapped error", func(t *testing.T) {
		t.Parallel()

		d := newBookingDeps(t)
		id := uuid.New()

		d.cache.EXPECT().GetBookingByID(gomock.Any(), id).Return(nil, errBookingCacheMiss)
		d.repo.EXPECT().GetByID(gomock.Any(), entity.BookingID(id)).Return(nil, repoerrs.ErrBookingNotFound)

		_, err := d.svc.GetBookingByID(context.Background(), id)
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

		d := newBookingDeps(t)
		userID := uuid.New()
		expected := []*aggregate.Booking{validBookingAggregate(t)}

		d.cache.EXPECT().GetBookingsByUserID(gomock.Any(), userID).Return(expected, nil)

		result, err := d.svc.GetBookingsByUserID(context.Background(), userID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("offset zero cache miss queries repo and caches result", func(t *testing.T) {
		t.Parallel()

		d := newBookingDeps(t)
		userID := uuid.New()
		expected := []*aggregate.Booking{validBookingAggregate(t)}

		gomock.InOrder(
			d.cache.EXPECT().GetBookingsByUserID(gomock.Any(), userID).Return(nil, errBookingCacheMiss),
			d.repo.EXPECT().
				GetByUserID(gomock.Any(), entity.UserID(userID), uint64(10), uint64(0)).
				Return(expected, nil),
			d.cache.EXPECT().SetBookingsByUserID(gomock.Any(), userID, expected).Return(nil),
		)

		result, err := d.svc.GetBookingsByUserID(context.Background(), userID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("non-zero offset bypasses cache entirely", func(t *testing.T) {
		t.Parallel()

		d := newBookingDeps(t)
		userID := uuid.New()
		expected := []*aggregate.Booking{validBookingAggregate(t)}

		// no cache expectations -> any unexpected call would fail
		d.repo.EXPECT().
			GetByUserID(gomock.Any(), entity.UserID(userID), uint64(10), uint64(5)).
			Return(expected, nil)

		result, err := d.svc.GetBookingsByUserID(context.Background(), userID, 10, 5)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("repo error returns mapped AppError", func(t *testing.T) {
		t.Parallel()

		d := newBookingDeps(t)
		userID := uuid.New()
		d.repo.EXPECT().
			GetByUserID(gomock.Any(), entity.UserID(userID), uint64(10), uint64(5)).
			Return(nil, errors.New("db down"))

		_, err := d.svc.GetBookingsByUserID(context.Background(), userID, 10, 5)
		require.Error(t, err)
		var appErr *apperrs.AppError
		assert.ErrorAs(t, err, &appErr)
	})
}

func TestBookingService_GetBookingsByParkingID(t *testing.T) {
	t.Parallel()

	d := newBookingDeps(t)
	parkingID := uuid.New()
	expected := []*aggregate.Booking{validBookingAggregate(t)}

	d.repo.EXPECT().
		GetByParkingID(gomock.Any(), entity.ParkingID(parkingID), uint64(10), uint64(1)).
		Return(expected, nil)

	result, err := d.svc.GetBookingsByParkingID(context.Background(), parkingID, 10, 1)
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestBookingService_GetAllBookings(t *testing.T) {
	t.Parallel()

	d := newBookingDeps(t)
	filter := &dto.BookingFilter{}
	expected := []*aggregate.Booking{validBookingAggregate(t)}

	d.repo.EXPECT().GetAll(gomock.Any(), filter, uint64(20), uint64(5)).Return(expected, nil)

	result, err := d.svc.GetAllBookings(context.Background(), filter, 20, 5)
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestBookingService_DeleteBooking(t *testing.T) {
	t.Parallel()

	t.Run("success deletes booking and invalidates caches", func(t *testing.T) {
		t.Parallel()

		d := newBookingDeps(t)
		booking := validBookingAggregate(t)
		bookingID := booking.ID.UUID()
		userID := booking.UserID.UUID()
		parkingID := booking.ParkingID.UUID()

		gomock.InOrder(
			d.cache.EXPECT().GetBookingByID(gomock.Any(), bookingID).Return(booking, nil),
			d.repo.EXPECT().Delete(gomock.Any(), entity.BookingID(bookingID)).Return(nil),
			d.cache.EXPECT().InvalidateBooking(gomock.Any(), bookingID, userID).Return(nil),
			d.inv.EXPECT().InvalidateParking(gomock.Any(), parkingID, userID).Return(nil),
		)

		err := d.svc.DeleteBooking(context.Background(), bookingID)
		require.NoError(t, err)
	})

	t.Run("get booking failure is returned and delete is not called", func(t *testing.T) {
		t.Parallel()

		d := newBookingDeps(t)
		id := uuid.New()

		d.cache.EXPECT().GetBookingByID(gomock.Any(), id).Return(nil, errBookingCacheMiss)
		d.repo.EXPECT().GetByID(gomock.Any(), entity.BookingID(id)).Return(nil, repoerrs.ErrBookingNotFound)

		err := d.svc.DeleteBooking(context.Background(), id)
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorBookingNotFound)
	})

	t.Run("repo delete error is mapped", func(t *testing.T) {
		t.Parallel()

		d := newBookingDeps(t)
		booking := validBookingAggregate(t)
		bookingID := booking.ID.UUID()

		d.cache.EXPECT().GetBookingByID(gomock.Any(), bookingID).Return(booking, nil)
		d.repo.EXPECT().Delete(gomock.Any(), entity.BookingID(bookingID)).Return(errors.New("db down"))

		err := d.svc.DeleteBooking(context.Background(), bookingID)
		require.Error(t, err)
		var appErr *apperrs.AppError
		assert.ErrorAs(t, err, &appErr)
	})
}

func TestBookingService_ChangeBookingStatus(t *testing.T) {
	t.Parallel()

	t.Run("success updates status and invalidates user list cache", func(t *testing.T) {
		t.Parallel()

		d := newBookingDeps(t)
		booking := validBookingAggregate(t)
		bookingID := booking.ID.UUID()
		userID := booking.UserID.UUID()

		gomock.InOrder(
			d.cache.EXPECT().GetBookingByID(gomock.Any(), bookingID).Return(booking, nil),
			d.repo.EXPECT().
				ChangeStatus(gomock.Any(), entity.BookingID(bookingID), entity.BookingStatusActive).
				Return(nil),
			d.cache.EXPECT().
				SetBooking(gomock.Any(), gomock.Cond(func(b *aggregate.Booking) bool {
					return b.Status == entity.BookingStatusActive
				})).
				Return(nil),
			d.cache.EXPECT().DeleteBookingsByUserID(gomock.Any(), userID).Return(nil),
		)

		err := d.svc.ChangeBookingStatus(context.Background(), bookingID, string(entity.BookingStatusActive))
		require.NoError(t, err)
	})

	t.Run("invalid status returns validation error before any repo call", func(t *testing.T) {
		t.Parallel()

		d := newBookingDeps(t)
		err := d.svc.ChangeBookingStatus(context.Background(), uuid.New(), "archived")
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, "invalid booking status", appErr.Message)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})

	t.Run("invalid status transition returns validation error", func(t *testing.T) {
		t.Parallel()

		d := newBookingDeps(t)
		booking := validBookingAggregate(t)
		bookingID := booking.ID.UUID()

		d.cache.EXPECT().GetBookingByID(gomock.Any(), bookingID).Return(booking, nil)
		// repo.ChangeStatus must NOT be called

		err := d.svc.ChangeBookingStatus(context.Background(), bookingID, string(entity.BookingStatusCompleted))
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, "invalid booking status transition", appErr.Message)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})

	t.Run("repo change status error is mapped", func(t *testing.T) {
		t.Parallel()

		d := newBookingDeps(t)
		booking := validBookingAggregate(t)
		bookingID := booking.ID.UUID()

		d.cache.EXPECT().GetBookingByID(gomock.Any(), bookingID).Return(booking, nil)
		d.repo.EXPECT().
			ChangeStatus(gomock.Any(), entity.BookingID(bookingID), entity.BookingStatusActive).
			Return(errors.New("db down"))

		err := d.svc.ChangeBookingStatus(context.Background(), bookingID, string(entity.BookingStatusActive))
		require.Error(t, err)
		var appErr *apperrs.AppError
		assert.ErrorAs(t, err, &appErr)
	})
}
