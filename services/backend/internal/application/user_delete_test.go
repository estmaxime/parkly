package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/internal/application"
	"github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	repomocks "github.com/estmaxime/parkly/mocks/repository"
)

type deleteUserFixture struct {
	repo          *repomocks.MockUserRepository
	refreshTokens *repomocks.MockRefreshTokenRepository
	cache         *repomocks.MockUserCache
	parkingCache  *repomocks.MockUserParkingCache
	bookingCache  *repomocks.MockUserBookingCache
	canceller     *repomocks.MockAccountBookingCanceller
	service       *application.UserService
}

func newDeleteUserFixture(t *testing.T) *deleteUserFixture {
	t.Helper()

	ctrl := gomock.NewController(t)
	f := &deleteUserFixture{
		repo:          repomocks.NewMockUserRepository(ctrl),
		refreshTokens: repomocks.NewMockRefreshTokenRepository(ctrl),
		cache:         repomocks.NewMockUserCache(ctrl),
		parkingCache:  repomocks.NewMockUserParkingCache(ctrl),
		bookingCache:  repomocks.NewMockUserBookingCache(ctrl),
		canceller:     repomocks.NewMockAccountBookingCanceller(ctrl),
		service:       nil,
	}
	f.service = application.NewUserService(f.repo, f.refreshTokens, nil, f.cache, f.parkingCache, f.bookingCache,
		f.canceller, nil, "unit-test-signing-key", time.Hour, 24*time.Hour)

	return f
}

// The user deleting their own account and an admin deleting it do the same thing, in the same order:
// the bookings are cancelled and refunded before anything is deleted.
func TestDeleteUser_RefundsBookingsThenDeletesEverything(t *testing.T) {
	t.Parallel()

	for name, del := range map[string]func(*application.UserService, context.Context, uuid.UUID) error{
		"by the user": (*application.UserService).DeleteUser,
		"by an admin": (*application.UserService).AdminDeleteUser,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := newDeleteUserFixture(t)
			userID, driverID, parkingID, bookingID := uuid.New(), uuid.New(), uuid.New(), uuid.New()

			gomock.InOrder(
				f.canceller.EXPECT().CancelAccountBookings(gomock.Any(), userID).Return(nil),
				f.repo.EXPECT().DeleteCascade(gomock.Any(), entity.UserID(userID)).Return(&dto.DeleteUserResult{
					ParkingIDs:      []uuid.UUID{parkingID},
					DeletedBookings: []dto.DeletedBookingRef{{BookingID: bookingID, UserID: driverID}},
				}, nil),
			)
			f.refreshTokens.EXPECT().RevokeAllForUser(gomock.Any(), userID).Return(nil)
			f.cache.EXPECT().DeleteUser(gomock.Any(), userID).Return(nil)
			f.parkingCache.EXPECT().InvalidateParking(gomock.Any(), parkingID, userID).Return(nil)
			f.bookingCache.EXPECT().InvalidateBooking(gomock.Any(), bookingID, driverID).Return(nil)

			if err := del(f.service, t.Context(), userID); err != nil {
				t.Fatalf("delete returned error: %v", err)
			}
		})
	}
}

// The mocks fail the test if anything is deleted or signed out after the failed refund.
func TestDeleteUser_KeepsTheAccountWhenARefundFails(t *testing.T) {
	t.Parallel()

	f := newDeleteUserFixture(t)
	userID := uuid.New()
	refundErr := errs.ErrInternal("failed to refund payment", errors.New("stripe is down"))

	f.canceller.EXPECT().CancelAccountBookings(gomock.Any(), userID).Return(refundErr)

	if err := f.service.DeleteUser(t.Context(), userID); !errors.Is(err, refundErr) {
		t.Fatalf("expected the refund error, got %v", err)
	}
}

func TestDeleteUser_StartsOverWhenABookingIsStillOpen(t *testing.T) {
	t.Parallel()

	f := newDeleteUserFixture(t)
	userID := uuid.New()

	f.canceller.EXPECT().CancelAccountBookings(gomock.Any(), userID).Return(nil).Times(2)
	gomock.InOrder(
		f.repo.EXPECT().DeleteCascade(gomock.Any(), entity.UserID(userID)).Return(nil, repoerrs.ErrOpenBookingsLeft),
		f.repo.EXPECT().DeleteCascade(gomock.Any(), entity.UserID(userID)).Return(&dto.DeleteUserResult{}, nil),
	)
	f.refreshTokens.EXPECT().RevokeAllForUser(gomock.Any(), userID).Return(nil)
	f.cache.EXPECT().DeleteUser(gomock.Any(), userID).Return(nil)

	if err := f.service.DeleteUser(t.Context(), userID); err != nil {
		t.Fatalf("DeleteUser returned error: %v", err)
	}
}

func TestDeleteUser_GivesUpWhenBookingsKeepComing(t *testing.T) {
	t.Parallel()

	f := newDeleteUserFixture(t)
	userID := uuid.New()

	f.canceller.EXPECT().CancelAccountBookings(gomock.Any(), userID).Return(nil).Times(3)
	f.repo.EXPECT().DeleteCascade(gomock.Any(), entity.UserID(userID)).Return(nil, repoerrs.ErrOpenBookingsLeft).Times(3)

	if err := f.service.DeleteUser(t.Context(), userID); !errors.Is(err, errs.ErrorConcurrentUpdate) {
		t.Fatalf("expected a concurrent update error, got %v", err)
	}
}

func TestDeleteUser_UnknownUser(t *testing.T) {
	t.Parallel()

	f := newDeleteUserFixture(t)
	userID := uuid.New()

	f.canceller.EXPECT().CancelAccountBookings(gomock.Any(), userID).Return(nil)
	f.repo.EXPECT().DeleteCascade(gomock.Any(), entity.UserID(userID)).Return(nil, repoerrs.ErrUserNotFound)

	if err := f.service.DeleteUser(t.Context(), userID); !errors.Is(err, errs.ErrorUserNotFound) {
		t.Fatalf("expected user not found, got %v", err)
	}
}

// A client that hangs up must not stop the refunds halfway.
func TestDeleteUser_OutlivesTheRequest(t *testing.T) {
	t.Parallel()

	f := newDeleteUserFixture(t)
	userID := uuid.New()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	f.canceller.EXPECT().CancelAccountBookings(gomock.Any(), userID).
		DoAndReturn(func(ctx context.Context, _ uuid.UUID) error { return ctx.Err() })
	f.repo.EXPECT().DeleteCascade(gomock.Any(), entity.UserID(userID)).Return(&dto.DeleteUserResult{}, nil)
	f.refreshTokens.EXPECT().RevokeAllForUser(gomock.Any(), userID).Return(nil)
	f.cache.EXPECT().DeleteUser(gomock.Any(), userID).Return(nil)

	if err := f.service.DeleteUser(ctx, userID); err != nil {
		t.Fatalf("DeleteUser returned error: %v", err)
	}
}
