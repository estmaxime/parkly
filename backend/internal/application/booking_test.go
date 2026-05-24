package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repomocks "github.com/PureTeamLead/parkly/mocks/repository"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

// ── CreateBooking ─────────────────────────────────────────────────────────────

func TestBooking_CreateBookingPersistsAndEnriches(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	cache := repomocks.NewMockBookingCache(ctrl)
	parkingInvalidator := repomocks.NewMockParkingBookingInvalidatorCache(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(repo, cache, parkingInvalidator, parkingReader, userReader, nil)
	bookingID := uuid.New()
	parkingID := uuid.New()
	userID := uuid.New()
	start := time.Now().Add(3 * time.Hour)
	end := start.Add(2 * time.Hour)

	repo.EXPECT().
		Create(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, booking *aggregate.Booking) (uuid.UUID, error) {
			if booking.ParkingID.UUID() != parkingID || booking.UserID.UUID() != userID {
				t.Fatalf("unexpected booking ownership: %+v", booking)
			}
			if booking.Status != entity.BookingStatusPending {
				t.Fatalf("expected pending booking, got %s", booking.Status)
			}
			return bookingID, nil
		})
	cache.EXPECT().SetBooking(ctx, gomock.Any()).Return(nil)
	cache.EXPECT().DeleteBookingsByUserID(ctx, userID).Return(nil)
	parkingInvalidator.EXPECT().InvalidateParking(ctx, parkingID, userID).Return(nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)

	result, err := service.CreateBooking(ctx, parkingID, userID, start, end, 24)
	if err != nil {
		t.Fatalf("CreateBooking returned error: %v", err)
	}
	if result.Booking.ID.UUID() != bookingID {
		t.Fatalf("expected booking id %s, got %s", bookingID, result.Booking.ID.UUID())
	}
}

func TestBooking_CreateBookingAggregateValidationError(t *testing.T) {
	t.Parallel()
	service := application.NewBookingService(nil, nil, nil, nil, nil, nil)
	// totalPrice=0 triggers NewBooking validation failure
	_, err := service.CreateBooking(context.Background(), uuid.New(), uuid.New(), time.Now(), time.Now().Add(time.Hour), 0)
	if !errors.Is(err, errs.ErrorValidationFailed) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestBooking_CreateBookingRepoCreateError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	service := application.NewBookingService(repo, nil, nil, nil, nil, nil)
	start := time.Now().Add(time.Hour)
	end := start.Add(time.Hour)

	repo.EXPECT().Create(ctx, gomock.Any()).Return(uuid.Nil, errors.New("db error"))

	_, err := service.CreateBooking(ctx, uuid.New(), uuid.New(), start, end, 10)
	if err == nil {
		t.Fatal("expected error from repo.Create")
	}
}

// ── GetBookingByID ────────────────────────────────────────────────────────────

func TestBooking_GetBookingByIDUsesCache(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockBookingCache(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(nil, cache, nil, parkingReader, userReader, nil)
	bookingID := uuid.New()
	userID := uuid.New()
	parkingID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusPending)

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(booking, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)

	result, err := service.GetBookingByID(ctx, bookingID)
	if err != nil {
		t.Fatalf("GetBookingByID returned error: %v", err)
	}
	if result.Booking.ID.UUID() != bookingID {
		t.Fatalf("expected cached booking, got %+v", result.Booking)
	}
}

func TestBooking_GetBookingByIDCacheMissRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	cache := repomocks.NewMockBookingCache(ctrl)
	service := application.NewBookingService(repo, cache, nil, nil, nil, nil)
	bookingID := uuid.New()

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByID(ctx, entity.BookingID(bookingID)).Return(nil, errors.New("not found"))

	_, err := service.GetBookingByID(ctx, bookingID)
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

// ── GetBookingsByUserID ───────────────────────────────────────────────────────

func TestBooking_GetBookingsByUserIDUsesFirstPageCache(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockBookingCache(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(nil, cache, nil, parkingReader, userReader, nil)
	userID := uuid.New()
	parkingID := uuid.New()
	bookings := []*aggregate.Booking{testBooking(uuid.New(), userID, parkingID, entity.BookingStatusPending)}

	cache.EXPECT().GetBookingsByUserID(ctx, userID).Return(bookings, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)

	result, err := service.GetBookingsByUserID(ctx, userID, 20, 0)
	if err != nil {
		t.Fatalf("GetBookingsByUserID returned error: %v", err)
	}
	if len(result) != 1 || result[0].Booking.UserID.UUID() != userID {
		t.Fatalf("unexpected user bookings: %+v", result)
	}
}

func TestBooking_GetBookingsByUserIDLoadsRepositoryForLaterPages(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(repo, nil, nil, parkingReader, userReader, nil)
	userID := uuid.New()
	parkingID := uuid.New()
	bookings := []*aggregate.Booking{testBooking(uuid.New(), userID, parkingID, entity.BookingStatusPending)}

	repo.EXPECT().GetByUserID(ctx, entity.UserID(userID), uint64(10), uint64(10)).Return(bookings, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)

	result, err := service.GetBookingsByUserID(ctx, userID, 10, 10)
	if err != nil {
		t.Fatalf("GetBookingsByUserID returned error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("unexpected user bookings: %+v", result)
	}
}

func TestBooking_GetBookingsByUserIDCacheMissRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	cache := repomocks.NewMockBookingCache(ctrl)
	service := application.NewBookingService(repo, cache, nil, nil, nil, nil)
	userID := uuid.New()

	cache.EXPECT().GetBookingsByUserID(ctx, userID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByUserID(ctx, entity.UserID(userID), uint64(20), uint64(0)).Return(nil, errors.New("db error"))

	_, err := service.GetBookingsByUserID(ctx, userID, 20, 0)
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

func TestBooking_GetBookingsByUserIDLaterPageRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	service := application.NewBookingService(repo, nil, nil, nil, nil, nil)
	userID := uuid.New()

	repo.EXPECT().GetByUserID(ctx, entity.UserID(userID), uint64(20), uint64(20)).Return(nil, errors.New("db error"))

	_, err := service.GetBookingsByUserID(ctx, userID, 20, 20)
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

// ── GetBookingsByParkingID ────────────────────────────────────────────────────

func TestBooking_GetBookingsByParkingIDRequiresOwner(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(repo, nil, nil, parkingReader, userReader, nil)
	ownerID := uuid.New()
	userID := uuid.New()
	parkingID := uuid.New()
	bookings := []*aggregate.Booking{testBooking(uuid.New(), userID, parkingID, entity.BookingStatusPending)}

	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil).Times(2)
	repo.EXPECT().GetByParkingID(ctx, entity.ParkingID(parkingID), uint64(20), uint64(0)).Return(bookings, nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)

	result, err := service.GetBookingsByParkingID(ctx, parkingID, ownerID, string(entity.OwnerRole), 20, 0)
	if err != nil {
		t.Fatalf("GetBookingsByParkingID returned error: %v", err)
	}
	if len(result) != 1 || result[0].Booking.ParkingID.UUID() != parkingID {
		t.Fatalf("unexpected parking bookings: %+v", result)
	}
}

func TestBooking_GetBookingsByParkingIDRejectsNonOwner(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	service := application.NewBookingService(nil, nil, nil, parkingReader, nil, nil)
	ownerID := uuid.New()
	callerID := uuid.New()
	parkingID := uuid.New()

	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil)

	_, err := service.GetBookingsByParkingID(ctx, parkingID, callerID, string(entity.OwnerRole), 20, 0)
	if !errors.Is(err, errs.ErrorNotOwner) {
		t.Fatalf("expected not-owner error, got %v", err)
	}
}

func TestBooking_GetBookingsByParkingIDParkingRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	service := application.NewBookingService(nil, nil, nil, parkingReader, nil, nil)
	parkingID := uuid.New()

	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(nil, errors.New("db error"))

	_, err := service.GetBookingsByParkingID(ctx, parkingID, uuid.New(), string(entity.OwnerRole), 20, 0)
	if err == nil {
		t.Fatal("expected error from parkingReader")
	}
}

func TestBooking_GetBookingsByParkingIDAdminBypasses(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(repo, nil, nil, parkingReader, userReader, nil)
	userID := uuid.New()
	parkingID := uuid.New()
	bookings := []*aggregate.Booking{testBooking(uuid.New(), userID, parkingID, entity.BookingStatusActive)}

	// admin: no ownership check → parkingReader only called in enrichBooking
	repo.EXPECT().GetByParkingID(ctx, entity.ParkingID(parkingID), uint64(20), uint64(0)).Return(bookings, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)

	result, err := service.GetBookingsByParkingID(ctx, parkingID, uuid.New(), string(entity.AdminRole), 20, 0)
	if err != nil {
		t.Fatalf("GetBookingsByParkingID admin returned error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected one booking, got %+v", result)
	}
}

// ── GetAllBookings ────────────────────────────────────────────────────────────

func TestBooking_GetAllBookings(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(repo, nil, nil, parkingReader, userReader, nil)
	userID := uuid.New()
	parkingID := uuid.New()
	filterUserID := entity.UserID(userID)
	filter := &dto.BookingFilter{UserID: &filterUserID}
	bookings := []*aggregate.Booking{testBooking(uuid.New(), userID, parkingID, entity.BookingStatusPending)}

	repo.EXPECT().GetAll(ctx, filter, uint64(10), uint64(5)).Return(bookings, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)

	result, err := service.GetAllBookings(ctx, filter, 10, 5)
	if err != nil {
		t.Fatalf("GetAllBookings returned error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected one booking, got %+v", result)
	}
}

func TestBooking_GetAllBookingsRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	service := application.NewBookingService(repo, nil, nil, nil, nil, nil)

	repo.EXPECT().GetAll(ctx, nil, uint64(20), uint64(0)).Return(nil, errors.New("db error"))

	_, err := service.GetAllBookings(ctx, nil, 20, 0)
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

// ── DeleteBooking ─────────────────────────────────────────────────────────────

func TestBooking_DeleteBooking(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	cache := repomocks.NewMockBookingCache(ctrl)
	parkingInvalidator := repomocks.NewMockParkingBookingInvalidatorCache(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(repo, cache, parkingInvalidator, parkingReader, userReader, nil)
	bookingID := uuid.New()
	userID := uuid.New()
	parkingID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusPending)

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(nil, errors.New("miss"))
	repo.EXPECT().GetByID(ctx, entity.BookingID(bookingID)).Return(booking, nil)
	cache.EXPECT().SetBooking(ctx, booking).Return(nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)
	repo.EXPECT().Delete(ctx, entity.BookingID(bookingID)).Return(nil)
	cache.EXPECT().InvalidateBooking(ctx, bookingID, userID).Return(nil)
	parkingInvalidator.EXPECT().InvalidateParking(ctx, parkingID, userID).Return(nil)

	if err := service.DeleteBooking(ctx, bookingID, userID, string(entity.UserRoleRegular)); err != nil {
		t.Fatalf("DeleteBooking returned error: %v", err)
	}
}

func TestBooking_DeleteBookingRejectsNonOwner(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockBookingCache(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(nil, cache, nil, parkingReader, userReader, nil)
	bookingID := uuid.New()
	ownerID := uuid.New()
	callerID := uuid.New()
	parkingID := uuid.New()
	booking := testBooking(bookingID, ownerID, parkingID, entity.BookingStatusPending)

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(booking, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(ownerID)).Return(testUser(ownerID, entity.UserRoleRegular), nil)

	err := service.DeleteBooking(ctx, bookingID, callerID, string(entity.UserRoleRegular))
	if !errors.Is(err, errs.ErrorNotOwner) {
		t.Fatalf("expected not-owner error, got %v", err)
	}
}

func TestBooking_DeleteBookingRepoDeleteError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	cache := repomocks.NewMockBookingCache(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(repo, cache, nil, parkingReader, userReader, nil)
	bookingID := uuid.New()
	userID := uuid.New()
	parkingID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusPending)

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(booking, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)
	repo.EXPECT().Delete(ctx, entity.BookingID(bookingID)).Return(errors.New("db error"))

	err := service.DeleteBooking(ctx, bookingID, userID, string(entity.UserRoleRegular))
	if err == nil {
		t.Fatal("expected error from repo.Delete")
	}
}

// ── ChangeBookingStatus ───────────────────────────────────────────────────────

func TestBooking_ChangeBookingStatusInvalidStatusString(t *testing.T) {
	t.Parallel()
	service := application.NewBookingService(nil, nil, nil, nil, nil, nil)

	err := service.ChangeBookingStatus(context.Background(), uuid.New(), "bad_status", uuid.New(), string(entity.AdminRole))
	if !errors.Is(err, errs.ErrorValidationFailed) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestBooking_ChangeBookingStatusRejectsWithRefundBeforeStatusChange(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	cache := repomocks.NewMockBookingCache(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	refunder := repomocks.NewMockBookingPaymentRefunder(ctrl)
	service := application.NewBookingService(repo, cache, nil, parkingReader, userReader, refunder)
	bookingID := uuid.New()
	userID := uuid.New()
	ownerID := uuid.New()
	parkingID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusPending)
	parking := testParkingDTO(parkingID, ownerID)

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(nil, errors.New("miss"))
	repo.EXPECT().GetByID(ctx, entity.BookingID(bookingID)).Return(booking, nil)
	cache.EXPECT().SetBooking(ctx, booking).Return(nil).AnyTimes()
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(parking, nil).AnyTimes()
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil).AnyTimes()
	gomock.InOrder(
		refunder.EXPECT().RefundBookingPayment(ctx, booking).Return(nil),
		repo.EXPECT().ChangeStatus(ctx, entity.BookingID(bookingID), entity.BookingStatusRejected).Return(nil),
	)
	cache.EXPECT().DeleteBookingsByUserID(ctx, userID).Return(nil)

	if err := service.ChangeBookingStatus(ctx, bookingID, string(entity.BookingStatusRejected), ownerID, string(entity.OwnerRole)); err != nil {
		t.Fatalf("ChangeBookingStatus returned error: %v", err)
	}
}

func TestBooking_ChangeBookingStatusStopsWhenRefundFails(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	cache := repomocks.NewMockBookingCache(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	refunder := repomocks.NewMockBookingPaymentRefunder(ctrl)
	service := application.NewBookingService(repo, cache, nil, parkingReader, userReader, refunder)
	bookingID := uuid.New()
	userID := uuid.New()
	ownerID := uuid.New()
	parkingID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusPending)
	refundErr := errors.New("refund failed")

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(nil, errors.New("miss"))
	repo.EXPECT().GetByID(ctx, entity.BookingID(bookingID)).Return(booking, nil)
	cache.EXPECT().SetBooking(ctx, booking).Return(nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil).AnyTimes()
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)
	refunder.EXPECT().RefundBookingPayment(ctx, booking).Return(refundErr)

	err := service.ChangeBookingStatus(ctx, bookingID, string(entity.BookingStatusRejected), ownerID, string(entity.OwnerRole))
	if !errors.Is(err, refundErr) {
		t.Fatalf("expected refund error, got %v", err)
	}
}

func TestBooking_ChangeBookingStatusCancellingWithinTwoHoursIsRejected(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	cache := repomocks.NewMockBookingCache(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(repo, cache, nil, parkingReader, userReader, nil)
	bookingID := uuid.New()
	userID := uuid.New()
	parkingID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusPending)
	booking.StartTime = time.Now().Add(90 * time.Minute)

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(nil, errors.New("miss"))
	repo.EXPECT().GetByID(ctx, entity.BookingID(bookingID)).Return(booking, nil)
	cache.EXPECT().SetBooking(ctx, booking).Return(nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)

	err := service.ChangeBookingStatus(ctx, bookingID, string(entity.BookingStatusCancelled), userID, string(entity.UserRoleRegular))
	if !errors.Is(err, errs.ErrorValidationFailed) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestBooking_ChangeBookingStatusAdminCancelsWithinTwoHours(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	cache := repomocks.NewMockBookingCache(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(repo, cache, nil, parkingReader, userReader, nil)
	bookingID := uuid.New()
	userID := uuid.New()
	parkingID := uuid.New()
	adminID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusPending)
	booking.StartTime = time.Now().Add(30 * time.Minute)

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(booking, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)
	repo.EXPECT().ChangeStatus(ctx, entity.BookingID(bookingID), entity.BookingStatusCancelled).Return(nil)
	cache.EXPECT().SetBooking(ctx, booking).Return(nil)
	cache.EXPECT().DeleteBookingsByUserID(ctx, userID).Return(nil)

	if err := service.ChangeBookingStatus(ctx, bookingID, string(entity.BookingStatusCancelled), adminID, string(entity.AdminRole)); err != nil {
		t.Fatalf("expected admin to cancel within 2h, got %v", err)
	}
}

func TestBooking_ChangeBookingStatusCompletedRequiresAdmin(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockBookingCache(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(nil, cache, nil, parkingReader, userReader, nil)
	bookingID := uuid.New()
	userID := uuid.New()
	parkingID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusActive)

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(booking, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)

	err := service.ChangeBookingStatus(ctx, bookingID, string(entity.BookingStatusCompleted), userID, string(entity.UserRoleRegular))
	if !errors.Is(err, errs.ErrorNotOwner) {
		t.Fatalf("expected not-owner error, got %v", err)
	}
}

func TestBooking_ChangeBookingStatusNonOwnerRejectsActive(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockBookingCache(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(nil, cache, nil, parkingReader, userReader, nil)
	bookingID := uuid.New()
	userID := uuid.New()
	parkingID := uuid.New()
	ownerID := uuid.New()
	callerID := uuid.New() // not the parking owner
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusPending)

	// Called in enrichBooking AND in the active/rejected ownership check → AnyTimes
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil).AnyTimes()
	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(booking, nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)

	err := service.ChangeBookingStatus(ctx, bookingID, string(entity.BookingStatusActive), callerID, string(entity.OwnerRole))
	if !errors.Is(err, errs.ErrorNotOwner) {
		t.Fatalf("expected not-owner error, got %v", err)
	}
}

func TestBooking_ChangeBookingStatusInvalidTransition(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockBookingCache(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(nil, cache, nil, parkingReader, userReader, nil)
	bookingID := uuid.New()
	userID := uuid.New()
	parkingID := uuid.New()
	adminID := uuid.New()
	// completed → active is not a valid transition
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusCompleted)

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(booking, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil).AnyTimes()
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)

	err := service.ChangeBookingStatus(ctx, bookingID, string(entity.BookingStatusActive), adminID, string(entity.AdminRole))
	if !errors.Is(err, errs.ErrorValidationFailed) {
		t.Fatalf("expected validation error for invalid transition, got %v", err)
	}
}

func TestBooking_ChangeBookingStatusRepoChangeStatusError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	cache := repomocks.NewMockBookingCache(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(repo, cache, nil, parkingReader, userReader, nil)
	bookingID := uuid.New()
	userID := uuid.New()
	parkingID := uuid.New()
	adminID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusActive)

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(booking, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)
	repo.EXPECT().ChangeStatus(ctx, entity.BookingID(bookingID), entity.BookingStatusCompleted).Return(errors.New("db error"))

	err := service.ChangeBookingStatus(ctx, bookingID, string(entity.BookingStatusCompleted), adminID, string(entity.AdminRole))
	if err == nil {
		t.Fatal("expected error from repo.ChangeStatus")
	}
}

func TestBooking_ChangeBookingStatusActiveInvalidatesOverlappingPendingBookings(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	cache := repomocks.NewMockBookingCache(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	userReader := repomocks.NewMockBookingUserReader(ctrl)
	service := application.NewBookingService(repo, cache, nil, parkingReader, userReader, nil)
	bookingID := uuid.New()
	userID := uuid.New()
	ownerID := uuid.New()
	parkingID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusPending)
	overlap := testBooking(uuid.New(), uuid.New(), parkingID, entity.BookingStatusPending)

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(nil, errors.New("miss"))
	repo.EXPECT().GetByID(ctx, entity.BookingID(bookingID)).Return(booking, nil)
	cache.EXPECT().SetBooking(ctx, booking).Return(nil).AnyTimes()
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil).AnyTimes()
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)
	repo.EXPECT().
		GetPendingOverlappingBookings(ctx, booking.ParkingID, booking.StartTime, booking.EndTime, entity.BookingID(bookingID)).
		Return([]*aggregate.Booking{overlap}, nil)
	repo.EXPECT().ChangeStatus(ctx, entity.BookingID(bookingID), entity.BookingStatusActive).Return(nil)
	cache.EXPECT().DeleteBookingsByUserID(ctx, userID).Return(nil)
	cache.EXPECT().InvalidateBooking(ctx, overlap.ID.UUID(), overlap.UserID.UUID()).Return(nil)

	if err := service.ChangeBookingStatus(ctx, bookingID, string(entity.BookingStatusActive), ownerID, string(entity.OwnerRole)); err != nil {
		t.Fatalf("ChangeBookingStatus returned error: %v", err)
	}
}
