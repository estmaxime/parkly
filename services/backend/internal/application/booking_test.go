package application_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/estmaxime/parkly/internal/application"
	"github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	repomocks "github.com/estmaxime/parkly/mocks/repository"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

// ── CreateBooking ─────────────────────────────────────────────────────────────

// testRatedParkingDTO is testParkingDTO with the given rates.
func testRatedParkingDTO(parkingID, ownerID uuid.UUID, rate entity.ParkingRate) *dto.Parking {
	parking := testParkingDTO(parkingID, ownerID)
	parking.Parking.Rate = rate

	return parking
}

const testEntryCode = "4821"

// testParkingWithEntryCode is testParkingDTO with testEntryCode set.
func testParkingWithEntryCode(parkingID, ownerID uuid.UUID) *dto.Parking {
	parking := testParkingDTO(parkingID, ownerID)
	parking.Parking.Rules = &entity.AccessRules{RequiresEntryCode: true, EntryCode: stringPtr(testEntryCode)}

	return parking
}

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
	ownerID := uuid.New()
	userID := uuid.New()
	start := time.Now().Add(3 * time.Hour)
	end := start.Add(2 * time.Hour)

	// The parking is read once: for the price, the owner and the response.
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingWithEntryCode(parkingID, ownerID), nil)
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
	// The listing owner's cached listings are cleared, not the driver's.
	parkingInvalidator.EXPECT().InvalidateParking(ctx, parkingID, ownerID).Return(nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)

	result, err := service.CreateBooking(ctx, parkingID, userID, start, end)
	if err != nil {
		t.Fatalf("CreateBooking returned error: %v", err)
	}
	if result.Booking.ID.UUID() != bookingID {
		t.Fatalf("expected booking id %s, got %s", bookingID, result.Booking.ID.UUID())
	}

	if result.Booking.TotalPrice != 16 {
		t.Fatalf("expected 2h at 8/h = 16, got %v", result.Booking.TotalPrice)
	}

	if result.EntryCode != nil {
		t.Fatalf("a new pending booking must not carry the entry code, got %q", *result.EntryCode)
	}
}

func TestBooking_CreateBookingPricesFromRates(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		rate      entity.ParkingRate
		duration  time.Duration
		wantPrice float64
	}{
		{
			name:      "hourly rate",
			rate:      entity.ParkingRate{HourlyRate: float64Ptr(8), MinimumBookingDurationHours: 1},
			duration:  2 * time.Hour,
			wantPrice: 16,
		},
		{
			name:      "hourly rate for half hours",
			rate:      entity.ParkingRate{HourlyRate: float64Ptr(7.5), MinimumBookingDurationHours: 1},
			duration:  150 * time.Minute,
			wantPrice: 18.75,
		},
		{
			name:      "hourly rate wins over daily rate",
			rate:      entity.ParkingRate{HourlyRate: float64Ptr(5), DailyRate: float64Ptr(30), MinimumBookingDurationHours: 1},
			duration:  4 * time.Hour,
			wantPrice: 20,
		},
		{
			// 50 / 24 = 2.0833… is rounded to 2.08 per hour first, as the app does.
			name:      "daily rate only",
			rate:      entity.ParkingRate{DailyRate: float64Ptr(50), MinimumBookingDurationHours: 1},
			duration:  3 * time.Hour,
			wantPrice: 6.24,
		},
		{
			name:      "exactly the minimum duration",
			rate:      entity.ParkingRate{HourlyRate: float64Ptr(4), MinimumBookingDurationHours: 3},
			duration:  3 * time.Hour,
			wantPrice: 12,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			ctx := context.Background()
			repo := repomocks.NewMockBookingRepository(ctrl)
			cache := repomocks.NewMockBookingCache(ctrl)
			parkingInvalidator := repomocks.NewMockParkingBookingInvalidatorCache(ctrl)
			parkingReader := repomocks.NewMockParkingReader(ctrl)
			userReader := repomocks.NewMockBookingUserReader(ctrl)
			service := application.NewBookingService(repo, cache, parkingInvalidator, parkingReader, userReader, nil)
			parkingID := uuid.New()
			ownerID := uuid.New()
			userID := uuid.New()
			start := time.Now().Add(24 * time.Hour)

			parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testRatedParkingDTO(parkingID, ownerID, testCase.rate), nil)
			repo.EXPECT().
				Create(ctx, gomock.Any()).
				DoAndReturn(func(_ context.Context, booking *aggregate.Booking) (uuid.UUID, error) {
					if booking.TotalPrice != testCase.wantPrice {
						t.Fatalf("expected stored price %v, got %v", testCase.wantPrice, booking.TotalPrice)
					}

					return uuid.New(), nil
				})
			cache.EXPECT().SetBooking(ctx, gomock.Any()).Return(nil)
			cache.EXPECT().DeleteBookingsByUserID(ctx, userID).Return(nil)
			parkingInvalidator.EXPECT().InvalidateParking(ctx, parkingID, ownerID).Return(nil)
			userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)

			result, err := service.CreateBooking(ctx, parkingID, userID, start, start.Add(testCase.duration))
			if err != nil {
				t.Fatalf("CreateBooking returned error: %v", err)
			}

			if result.Booking.TotalPrice != testCase.wantPrice {
				t.Fatalf("expected price %v, got %v", testCase.wantPrice, result.Booking.TotalPrice)
			}
		})
	}
}

func TestBooking_CreateBookingRejectsBelowMinimumDuration(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	// No expectations on repo: the booking must not be stored.
	repo := repomocks.NewMockBookingRepository(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	service := application.NewBookingService(repo, nil, nil, parkingReader, nil, nil)
	parkingID := uuid.New()
	start := time.Now().Add(24 * time.Hour)
	rate := entity.ParkingRate{HourlyRate: float64Ptr(8), MinimumBookingDurationHours: 3}

	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testRatedParkingDTO(parkingID, uuid.New(), rate), nil)

	_, err := service.CreateBooking(ctx, parkingID, uuid.New(), start, start.Add(150*time.Minute))
	if !errors.Is(err, errs.ErrorValidationFailed) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestBooking_CreateBookingRejectsEndNotAfterStart(t *testing.T) {
	t.Parallel()

	service := application.NewBookingService(nil, nil, nil, nil, nil, nil)
	start := time.Now().Add(time.Hour)

	testCases := map[string]time.Time{
		"end before start": start.Add(-time.Hour),
		"end equals start": start,
	}
	for name, end := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := service.CreateBooking(context.Background(), uuid.New(), uuid.New(), start, end)
			if !errors.Is(err, errs.ErrorValidationFailed) {
				t.Fatalf("expected validation error, got %v", err)
			}
		})
	}
}

func TestBooking_CreateBookingParkingNotFound(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	service := application.NewBookingService(nil, nil, nil, parkingReader, nil, nil)
	parkingID := uuid.New()
	start := time.Now().Add(time.Hour)

	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(nil, repoerrs.ErrParkingNotFound)

	_, err := service.CreateBooking(ctx, parkingID, uuid.New(), start, start.Add(time.Hour))
	if !errors.Is(err, errs.ErrorParkingNotFound) {
		t.Fatalf("expected parking not found, got %v", err)
	}
}

func TestBooking_CreateBookingRepoCreateError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockBookingRepository(ctrl)
	parkingReader := repomocks.NewMockParkingReader(ctrl)
	service := application.NewBookingService(repo, nil, nil, parkingReader, nil, nil)
	parkingID := uuid.New()
	start := time.Now().Add(time.Hour)
	end := start.Add(time.Hour)

	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	repo.EXPECT().Create(ctx, gomock.Any()).Return(uuid.Nil, errors.New("db error"))

	_, err := service.CreateBooking(ctx, parkingID, uuid.New(), start, end)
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

	result, err := service.GetBookingByID(ctx, bookingID, userID)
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

	_, err := service.GetBookingByID(ctx, bookingID, uuid.New())
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

func TestBooking_EntryCodeOnlyForDriverOfActiveBooking(t *testing.T) {
	t.Parallel()

	driverID := uuid.New()
	ownerID := uuid.New()
	testCases := []struct {
		name     string
		status   entity.BookingStatus
		callerID uuid.UUID
		wantCode bool
	}{
		{name: "pending booking, driver", status: entity.BookingStatusPending, callerID: driverID},
		{name: "active booking, driver", status: entity.BookingStatusActive, callerID: driverID, wantCode: true},
		{name: "active booking, parking owner", status: entity.BookingStatusActive, callerID: ownerID},
		{name: "active booking, admin", status: entity.BookingStatusActive, callerID: uuid.New()},
		{name: "completed booking, driver", status: entity.BookingStatusCompleted, callerID: driverID},
		{name: "cancelled booking, driver", status: entity.BookingStatusCancelled, callerID: driverID},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			ctx := context.Background()
			cache := repomocks.NewMockBookingCache(ctrl)
			parkingReader := repomocks.NewMockParkingReader(ctrl)
			userReader := repomocks.NewMockBookingUserReader(ctrl)
			service := application.NewBookingService(nil, cache, nil, parkingReader, userReader, nil)
			bookingID := uuid.New()
			parkingID := uuid.New()
			booking := testBooking(bookingID, driverID, parkingID, testCase.status)

			cache.EXPECT().GetBookingByID(ctx, bookingID).Return(booking, nil)
			parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingWithEntryCode(parkingID, ownerID), nil)
			userReader.EXPECT().GetByID(ctx, entity.UserID(driverID)).Return(testUser(driverID, entity.UserRoleRegular), nil)

			result, err := service.GetBookingByID(ctx, bookingID, testCase.callerID)
			if err != nil {
				t.Fatalf("GetBookingByID returned error: %v", err)
			}

			if testCase.wantCode && (result.EntryCode == nil || *result.EntryCode != testEntryCode) {
				t.Fatalf("expected entry code %s, got %v", testEntryCode, result.EntryCode)
			}

			if !testCase.wantCode && result.EntryCode != nil {
				t.Fatalf("expected no entry code, got %q", *result.EntryCode)
			}
		})
	}
}

func TestBooking_GetBookingsByUserIDEntryCodeOnlyForDriver(t *testing.T) {
	t.Parallel()

	driverID := uuid.New()
	testCases := []struct {
		name     string
		callerID uuid.UUID
		wantCode bool
	}{
		{name: "driver", callerID: driverID, wantCode: true},
		{name: "admin listing the driver's bookings", callerID: uuid.New()},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			ctx := context.Background()
			cache := repomocks.NewMockBookingCache(ctrl)
			parkingReader := repomocks.NewMockParkingReader(ctrl)
			userReader := repomocks.NewMockBookingUserReader(ctrl)
			service := application.NewBookingService(nil, cache, nil, parkingReader, userReader, nil)
			parkingID := uuid.New()
			bookings := []*aggregate.Booking{testBooking(uuid.New(), driverID, parkingID, entity.BookingStatusActive)}

			cache.EXPECT().GetBookingsByUserID(ctx, driverID).Return(bookings, nil)
			parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingWithEntryCode(parkingID, uuid.New()), nil)
			userReader.EXPECT().GetByID(ctx, entity.UserID(driverID)).Return(testUser(driverID, entity.UserRoleRegular), nil)

			result, err := service.GetBookingsByUserID(ctx, driverID, testCase.callerID, 20, 0)
			if err != nil {
				t.Fatalf("GetBookingsByUserID returned error: %v", err)
			}

			if len(result) != 1 {
				t.Fatalf("expected one booking, got %+v", result)
			}

			if gotCode := result[0].EntryCode != nil; gotCode != testCase.wantCode {
				t.Fatalf("expected entry code present=%v, got %v", testCase.wantCode, result[0].EntryCode)
			}
		})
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

	result, err := service.GetBookingsByUserID(ctx, userID, userID, 20, 0)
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

	result, err := service.GetBookingsByUserID(ctx, userID, userID, 10, 10)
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

	_, err := service.GetBookingsByUserID(ctx, userID, userID, 20, 0)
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

	_, err := service.GetBookingsByUserID(ctx, userID, userID, 20, 20)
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
	bookings := []*aggregate.Booking{testBooking(uuid.New(), userID, parkingID, entity.BookingStatusActive)}

	repo.EXPECT().GetAll(ctx, filter, uint64(10), uint64(5)).Return(bookings, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingWithEntryCode(parkingID, uuid.New()), nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)

	result, err := service.GetAllBookings(ctx, filter, 10, 5)
	if err != nil {
		t.Fatalf("GetAllBookings returned error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected one booking, got %+v", result)
	}

	if result[0].EntryCode != nil {
		t.Fatalf("the admin list must not carry entry codes, got %q", *result[0].EntryCode)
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
	ownerID := uuid.New()
	parkingID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusPending)

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(nil, errors.New("miss"))
	repo.EXPECT().GetByID(ctx, entity.BookingID(bookingID)).Return(booking, nil)
	cache.EXPECT().SetBooking(ctx, booking).Return(nil)
	// Read once for the booking response and once to find the owner to invalidate.
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil).Times(2)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)
	repo.EXPECT().Delete(ctx, entity.BookingID(bookingID)).Return(nil)
	cache.EXPECT().InvalidateBooking(ctx, bookingID, userID).Return(nil)
	// The listing owner's cached listings are cleared, not the driver's.
	parkingInvalidator.EXPECT().InvalidateParking(ctx, parkingID, ownerID).Return(nil)

	if err := service.DeleteBooking(ctx, bookingID, userID, string(entity.UserRoleRegular)); err != nil {
		t.Fatalf("DeleteBooking returned error: %v", err)
	}
}

func TestBooking_DeleteBookingInvalidatesParkingWhenOwnerLookupFails(t *testing.T) {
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

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(booking, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(nil, errors.New("db error")).Times(2)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)
	repo.EXPECT().Delete(ctx, entity.BookingID(bookingID)).Return(nil)
	cache.EXPECT().InvalidateBooking(ctx, bookingID, userID).Return(nil)
	// Without an owner, the listing's own entry and the explore list are still cleared.
	parkingInvalidator.EXPECT().InvalidateParking(ctx, parkingID, uuid.Nil).Return(nil)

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

func TestBooking_ChangeBookingStatusRejectsThenRefunds(t *testing.T) {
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
		repo.EXPECT().
			ChangeStatus(ctx, entity.BookingID(bookingID), entity.BookingStatusPending, entity.BookingStatusRejected).
			Return(nil),
		refunder.EXPECT().RefundBookingPayment(ctx, booking).Return(nil),
	)
	cache.EXPECT().DeleteBookingsByUserID(ctx, userID).Return(nil)

	if err := service.ChangeBookingStatus(ctx, bookingID, string(entity.BookingStatusRejected), ownerID, string(entity.OwnerRole)); err != nil {
		t.Fatalf("ChangeBookingStatus returned error: %v", err)
	}
}

func TestBooking_ChangeBookingStatusRestoresStatusWhenRefundFails(t *testing.T) {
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
	gomock.InOrder(
		repo.EXPECT().
			ChangeStatus(ctx, entity.BookingID(bookingID), entity.BookingStatusPending, entity.BookingStatusRejected).
			Return(nil),
		refunder.EXPECT().RefundBookingPayment(ctx, booking).Return(refundErr),
		cache.EXPECT().InvalidateBooking(ctx, bookingID, userID).Return(nil),
		repo.EXPECT().
			ChangeStatus(ctx, entity.BookingID(bookingID), entity.BookingStatusRejected, entity.BookingStatusPending).
			Return(nil),
	)

	err := service.ChangeBookingStatus(ctx, bookingID, string(entity.BookingStatusRejected), ownerID, string(entity.OwnerRole))
	if !errors.Is(err, refundErr) {
		t.Fatalf("expected refund error, got %v", err)
	}
}

func TestBooking_ChangeBookingStatusRestoreFailureIsInternal(t *testing.T) {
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
	parkingID := uuid.New()
	adminID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusActive)

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(booking, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, uuid.New()), nil)
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)
	gomock.InOrder(
		repo.EXPECT().
			ChangeStatus(ctx, entity.BookingID(bookingID), entity.BookingStatusActive, entity.BookingStatusCancelled).
			Return(nil),
		refunder.EXPECT().RefundBookingPayment(ctx, booking).Return(errors.New("refund failed")),
		cache.EXPECT().InvalidateBooking(ctx, bookingID, userID).Return(nil),
		repo.EXPECT().
			ChangeStatus(ctx, entity.BookingID(bookingID), entity.BookingStatusCancelled, entity.BookingStatusActive).
			Return(repoerrs.ErrBookingSlotTaken),
	)

	err := service.ChangeBookingStatus(ctx, bookingID, string(entity.BookingStatusCancelled), adminID, string(entity.AdminRole))
	if !errors.Is(err, errs.ErrorInternal) {
		t.Fatalf("expected internal error, got %v", err)
	}
}

func TestBooking_ChangeBookingStatusChangedConcurrently(t *testing.T) {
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
	// The cached booking still says pending, but the booking was confirmed in the meantime.
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusPending)

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(booking, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil).AnyTimes()
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)
	repo.EXPECT().
		ChangeStatus(ctx, entity.BookingID(bookingID), entity.BookingStatusPending, entity.BookingStatusRejected).
		Return(repoerrs.ErrBookingStatusChanged)
	cache.EXPECT().InvalidateBooking(ctx, bookingID, userID).Return(nil)
	// No refund: nothing was changed.

	err := service.ChangeBookingStatus(ctx, bookingID, string(entity.BookingStatusRejected), ownerID, string(entity.OwnerRole))
	if !errors.Is(err, errs.ErrorConcurrentUpdate) {
		t.Fatalf("expected concurrent update error, got %v", err)
	}
}

func TestBooking_ChangeBookingStatusConfirmDeadlockIsConcurrentUpdate(t *testing.T) {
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

	cache.EXPECT().GetBookingByID(ctx, bookingID).Return(booking, nil)
	parkingReader.EXPECT().GetParkingByID(ctx, parkingID).Return(testParkingDTO(parkingID, ownerID), nil).AnyTimes()
	userReader.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)
	repo.EXPECT().
		GetPendingOverlappingBookings(ctx, booking.ParkingID, booking.StartTime, booking.EndTime, entity.BookingID(bookingID)).
		Return(nil, nil)
	repo.EXPECT().
		ChangeStatus(ctx, entity.BookingID(bookingID), entity.BookingStatusPending, entity.BookingStatusActive).
		Return(fmt.Errorf("postgres.(BookingRepository).ChangeStatus: %w", repoerrs.ErrDeadlockDetected))
	cache.EXPECT().InvalidateBooking(ctx, bookingID, userID).Return(nil)

	err := service.ChangeBookingStatus(ctx, bookingID, string(entity.BookingStatusActive), ownerID, string(entity.OwnerRole))
	if !errors.Is(err, errs.ErrorConcurrentUpdate) {
		t.Fatalf("expected concurrent update error, got %v", err)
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
	repo.EXPECT().
		ChangeStatus(ctx, entity.BookingID(bookingID), entity.BookingStatusPending, entity.BookingStatusCancelled).
		Return(nil)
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
	repo.EXPECT().
		ChangeStatus(ctx, entity.BookingID(bookingID), entity.BookingStatusActive, entity.BookingStatusCompleted).
		Return(errors.New("db error"))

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
	repo.EXPECT().
		ChangeStatus(ctx, entity.BookingID(bookingID), entity.BookingStatusPending, entity.BookingStatusActive).
		Return(nil)
	cache.EXPECT().DeleteBookingsByUserID(ctx, userID).Return(nil)
	cache.EXPECT().InvalidateBooking(ctx, overlap.ID.UUID(), overlap.UserID.UUID()).Return(nil)

	if err := service.ChangeBookingStatus(ctx, bookingID, string(entity.BookingStatusActive), ownerID, string(entity.OwnerRole)); err != nil {
		t.Fatalf("ChangeBookingStatus returned error: %v", err)
	}
}
