package service_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/booking-payment/internal/repository/errs"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
	repomocks "github.com/estmaxime/parkly/services/booking-payment/mocks/repository"
)

var (
	errCacheMiss = errors.New("value not found by provided key")
	errTestDB    = errors.New("connection reset")
)

type bookingFixture struct {
	svc              *service.BookingService
	events           *repomocks.MockEventPublisher
	repo             *repomocks.MockBookingRepository
	cache            *repomocks.MockBookingCache
	parkingOperation *repomocks.MockParkingOperationService
	refunder         *repomocks.MockBookingPaymentRefunder
}

// newBookingFixture returns a BookingService whose cache always misses and
// accepts every write, so tests only state what Postgres and the other
// services are asked.
func newBookingFixture(t *testing.T) bookingFixture {
	t.Helper()

	return newBookingFixtureWith(t, func(cache *repomocks.MockBookingCache) {
		cache.EXPECT().InvalidateBooking(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	})
}

// newBookingFixtureWith is newBookingFixture with the cache's invalidations
// left to expectCache.
func newBookingFixtureWith(t *testing.T, expectCache func(*repomocks.MockBookingCache)) bookingFixture {
	t.Helper()

	ctrl := gomock.NewController(t)
	f := bookingFixture{
		events:           repomocks.NewMockEventPublisher(ctrl),
		repo:             repomocks.NewMockBookingRepository(ctrl),
		cache:            repomocks.NewMockBookingCache(ctrl),
		parkingOperation: repomocks.NewMockParkingOperationService(ctrl),
		refunder:         repomocks.NewMockBookingPaymentRefunder(ctrl),
	}

	f.cache.EXPECT().GetBookingByID(gomock.Any(), gomock.Any()).Return(nil, errCacheMiss).AnyTimes()
	f.cache.EXPECT().GetBookingsByUserID(gomock.Any(), gomock.Any()).Return(nil, errCacheMiss).AnyTimes()
	f.cache.EXPECT().SetBooking(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	f.cache.EXPECT().SetBookingsByUserID(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	f.cache.EXPECT().DeleteBookingsByUserID(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	expectCache(f.cache)

	f.svc = service.NewBookingService(fakeTx{}, f.events, f.repo, f.cache, f.parkingOperation, f.refunder)

	return f
}

// expectCount expects the listing's booking count to be read and published in the transaction of the change.
func (f bookingFixture) expectCount(parkingID entity.ParkingID, total int) {
	f.repo.EXPECT().CountByParking(inTx(), parkingID).Return(total, nil)
	f.events.EXPECT().BookingCountChanged(inTx(), parkingID.UUID(), total).Return(nil)
}

func ptr[T any](v T) *T {
	return &v
}

func testParking(ownerID uuid.UUID, rate dto.ParkingRate) *dto.Parking {
	return &dto.Parking{
		ID: uuid.New(), OwnerID: ownerID, Title: "Garage",
		Location: &dto.ParkingLocation{Address: "1 Main St", Latitude: 48.1486, Longitude: 17.1077},
		Rate:     rate, EntryCode: ptr("1234#"),
	}
}

// testBooking is a booking that starts in three days, well outside the cancellation cutoff.
func testBooking(driverID uuid.UUID, status entity.BookingStatus) *aggregate.Booking {
	start := time.Now().Add(72 * time.Hour).Truncate(time.Hour).UTC()

	return &aggregate.Booking{
		ID:        entity.NewBookingID(),
		ParkingID: entity.NewParkingID(),
		UserID:    entity.UserID(driverID),
		OwnerID:   entity.NewUserID(),
		Status:    status,
		StartTime: start,
		EndTime:   start.Add(2 * time.Hour),
		Price:     entity.Money{AmountCents: 1600, Currency: "EUR"},
		Parking:   entity.ParkingSnapshot{Title: "Garage", Address: "1 Main St", Latitude: 48.1486, Longitude: 17.1077},
		CreatedAt: start.Add(-24 * time.Hour),
		UpdatedAt: start.Add(-24 * time.Hour),
	}
}

func expectErr(t *testing.T, err, want error) {
	t.Helper()

	if !errors.Is(err, want) {
		t.Fatalf("expected %v, got %v", want, err)
	}

	var appErr *errs.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected an AppError, got %T: %v", err, err)
	}
}

func TestCreateBooking_Pricing(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)

	testCases := []struct {
		name     string
		rate     dto.ParkingRate
		duration time.Duration
		want     int64
	}{
		{name: "hourly rate", rate: dto.ParkingRate{HourlyRate: ptr(8.0)}, duration: 2 * time.Hour, want: 1600},
		{name: "part hours are charged pro rata", rate: dto.ParkingRate{HourlyRate: ptr(7.5)}, duration: 150 * time.Minute, want: 1875},
		{
			name:     "the hourly rate wins over the daily rate",
			rate:     dto.ParkingRate{HourlyRate: ptr(5.0), DailyRate: ptr(30.0)},
			duration: 4 * time.Hour, want: 2000,
		},
		{name: "a daily rate only is split into hours", rate: dto.ParkingRate{DailyRate: ptr(50.0)}, duration: 3 * time.Hour, want: 624},
		{
			name:     "exactly the minimum duration",
			rate:     dto.ParkingRate{HourlyRate: ptr(4.0), MinimumBookingDurationHours: 3},
			duration: 3 * time.Hour, want: 1200,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f := newBookingFixture(t)
			userID, ownerID := uuid.New(), uuid.New()
			parking := testParking(ownerID, tc.rate)
			bookingID := uuid.New()

			f.parkingOperation.EXPECT().GetParking(gomock.Any(), parking.ID).Return(parking, nil)
			f.repo.EXPECT().Create(inTx(), gomock.Any()).DoAndReturn(func(_ any, b *aggregate.Booking) (uuid.UUID, error) {
				if b.Price != (entity.Money{AmountCents: tc.want, Currency: service.BookingCurrency}) {
					t.Errorf("stored price %+v, want %d %s", b.Price, tc.want, service.BookingCurrency)
				}

				if b.Status != entity.BookingStatusPending || b.UserID.UUID() != userID || b.ParkingID.UUID() != parking.ID ||
					b.OwnerID.UUID() != ownerID {
					t.Errorf("unexpected booking %+v", b)
				}

				if b.Parking.Title != "Garage" || b.Parking.Address != "1 Main St" || b.Parking.Latitude != 48.1486 {
					t.Errorf("listing not copied onto the booking: %+v", b.Parking)
				}

				return bookingID, nil
			})
			f.expectCount(entity.ParkingID(parking.ID), 5)

			info, err := f.svc.CreateBooking(t.Context(), userID, parking.ID, start, start.Add(tc.duration))
			if err != nil {
				t.Fatalf("CreateBooking: %v", err)
			}

			if info.Booking.ID.UUID() != bookingID || info.Booking.Price.AmountCents != tc.want {
				t.Fatalf("unexpected booking %+v", info.Booking)
			}

			if info.EntryCode != nil {
				t.Fatal("a new booking must not carry the entry code")
			}
		})
	}
}

func TestCreateBooking_Rejected(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)

	t.Run("end before start is 400 without reading the listing", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		_, err := f.svc.CreateBooking(t.Context(), uuid.New(), uuid.New(), start, start)
		expectErr(t, err, errs.ErrorValidationFailed)
	})

	t.Run("shorter than the listing's minimum is 400", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		parking := testParking(uuid.New(), dto.ParkingRate{HourlyRate: ptr(4.0), MinimumBookingDurationHours: 3})
		f.parkingOperation.EXPECT().GetParking(gomock.Any(), parking.ID).Return(parking, nil)

		_, err := f.svc.CreateBooking(t.Context(), uuid.New(), parking.ID, start, start.Add(2*time.Hour))
		expectErr(t, err, errs.ErrorValidationFailed)
	})

	t.Run("a listing without rates is 400", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		parking := testParking(uuid.New(), dto.ParkingRate{})
		f.parkingOperation.EXPECT().GetParking(gomock.Any(), parking.ID).Return(parking, nil)

		_, err := f.svc.CreateBooking(t.Context(), uuid.New(), parking.ID, start, start.Add(time.Hour))
		expectErr(t, err, errs.ErrorInvalidParkingPricing)
	})

	t.Run("503 while parking-operation can't be reached", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		parkingID := uuid.New()
		f.parkingOperation.EXPECT().GetParking(gomock.Any(), parkingID).
			Return(nil, errs.ErrDependencyUnavailable("listings can't be read right now; try again later", errTestDB))

		_, err := f.svc.CreateBooking(t.Context(), uuid.New(), parkingID, start, start.Add(time.Hour))
		expectErr(t, err, errs.ErrorDependencyUnavailable)
	})

	t.Run("404 for a listing that doesn't exist", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		parkingID := uuid.New()
		f.parkingOperation.EXPECT().GetParking(gomock.Any(), parkingID).Return(nil, errs.ErrParkingNotFound("parking listing not found"))

		_, err := f.svc.CreateBooking(t.Context(), uuid.New(), parkingID, start, start.Add(time.Hour))
		expectErr(t, err, errs.ErrorParkingNotFound)
	})

	t.Run("409 when an active booking holds the slot", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		parking := testParking(uuid.New(), dto.ParkingRate{HourlyRate: ptr(8.0)})
		f.parkingOperation.EXPECT().GetParking(gomock.Any(), parking.ID).Return(parking, nil)
		f.repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(uuid.Nil, repoerrs.ErrBookingSlotTaken)

		_, err := f.svc.CreateBooking(t.Context(), uuid.New(), parking.ID, start, start.Add(time.Hour))
		expectErr(t, err, errs.ErrorBookingSlotTaken)
	})
}

func TestGetBooking_AccessAndEntryCode(t *testing.T) {
	t.Parallel()

	t.Run("the driver of an active booking gets the entry code", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		driverID := uuid.New()
		booking := testBooking(driverID, entity.BookingStatusActive)
		f.repo.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)
		f.parkingOperation.EXPECT().GetParking(gomock.Any(), booking.ParkingID.UUID()).Return(testParking(uuid.New(), dto.ParkingRate{}), nil)

		info, err := f.svc.GetBooking(t.Context(), booking.ID.UUID(), dto.Caller{ID: driverID, Admin: false})
		if err != nil {
			t.Fatalf("GetBooking: %v", err)
		}

		if info.EntryCode == nil || *info.EntryCode != "1234#" {
			t.Fatalf("expected the entry code, got %v", info.EntryCode)
		}
	})

	t.Run("the driver of an active booking still gets it, without the code, while parking-operation is down", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		driverID := uuid.New()
		booking := testBooking(driverID, entity.BookingStatusActive)
		f.repo.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)
		f.parkingOperation.EXPECT().GetParking(gomock.Any(), booking.ParkingID.UUID()).
			Return(nil, errs.ErrDependencyUnavailable("down", errTestDB))

		info, err := f.svc.GetBooking(t.Context(), booking.ID.UUID(), dto.Caller{ID: driverID, Admin: false})
		if err != nil || info.EntryCode != nil {
			t.Fatalf("expected the booking without a code, got (%+v, %v)", info, err)
		}
	})

	t.Run("no entry code for a pending booking, and no listing read", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		driverID := uuid.New()
		booking := testBooking(driverID, entity.BookingStatusPending)
		f.repo.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)

		info, err := f.svc.GetBooking(t.Context(), booking.ID.UUID(), dto.Caller{ID: driverID, Admin: false})
		if err != nil || info.EntryCode != nil {
			t.Fatalf("expected no code, got (%+v, %v)", info, err)
		}
	})

	t.Run("the listing's owner gets the booking without the code", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		ownerID := uuid.New()
		booking := testBooking(uuid.New(), entity.BookingStatusActive)
		f.repo.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)
		f.parkingOperation.EXPECT().GetParking(gomock.Any(), booking.ParkingID.UUID()).Return(testParking(ownerID, dto.ParkingRate{}), nil)

		info, err := f.svc.GetBooking(t.Context(), booking.ID.UUID(), dto.Caller{ID: ownerID, Admin: false})
		if err != nil || info.EntryCode != nil {
			t.Fatalf("expected the booking without a code, got (%+v, %v)", info, err)
		}
	})

	t.Run("an admin gets any booking without asking parking-operation", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		booking := testBooking(uuid.New(), entity.BookingStatusActive)
		f.repo.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)

		if _, err := f.svc.GetBooking(t.Context(), booking.ID.UUID(), dto.Caller{ID: uuid.New(), Admin: true}); err != nil {
			t.Fatalf("GetBooking: %v", err)
		}
	})

	t.Run("403 for anyone else, 503 while the owner can't be told", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		booking := testBooking(uuid.New(), entity.BookingStatusPending)
		f.repo.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil).Times(2)
		gomock.InOrder(
			f.parkingOperation.EXPECT().GetParking(gomock.Any(), booking.ParkingID.UUID()).Return(testParking(uuid.New(), dto.ParkingRate{}), nil),
			f.parkingOperation.EXPECT().GetParking(gomock.Any(), booking.ParkingID.UUID()).
				Return(nil, errs.ErrDependencyUnavailable("down", errTestDB)),
		)

		stranger := dto.Caller{ID: uuid.New(), Admin: false}

		_, err := f.svc.GetBooking(t.Context(), booking.ID.UUID(), stranger)
		expectErr(t, err, errs.ErrorNotOwner)

		_, err = f.svc.GetBooking(t.Context(), booking.ID.UUID(), stranger)
		expectErr(t, err, errs.ErrorDependencyUnavailable)
	})

	t.Run("404 for a missing booking", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		bookingID := uuid.New()
		f.repo.EXPECT().GetByID(gomock.Any(), entity.BookingID(bookingID)).Return(nil, repoerrs.ErrBookingNotFound)

		_, err := f.svc.GetBooking(t.Context(), bookingID, dto.Caller{ID: uuid.New(), Admin: false})
		expectErr(t, err, errs.ErrorBookingNotFound)
	})
}

func TestListBookings(t *testing.T) {
	t.Parallel()

	t.Run("the first default page of my bookings comes from the cache when cached", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		repo, cache := repomocks.NewMockBookingRepository(ctrl), repomocks.NewMockBookingCache(ctrl)
		svc := service.NewBookingService(fakeTx{}, nil, repo, cache, repomocks.NewMockParkingOperationService(ctrl), nil)
		userID := uuid.New()

		cache.EXPECT().GetBookingsByUserID(gomock.Any(), userID).
			Return([]*aggregate.Booking{testBooking(userID, entity.BookingStatusPending)}, nil)

		infos, err := svc.ListMyBookings(t.Context(), userID, dto.Page{Limit: 20, Offset: 0})
		if err != nil || len(infos) != 1 {
			t.Fatalf("expected the cached booking, got (%v, %v)", infos, err)
		}
	})

	t.Run("other pages skip the cache", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		userID := uuid.New()
		f.repo.EXPECT().GetByUserID(gomock.Any(), entity.UserID(userID), dto.Page{Limit: 5, Offset: 5}).Return(nil, nil)

		infos, err := f.svc.ListMyBookings(t.Context(), userID, dto.Page{Limit: 5, Offset: 5})
		if err != nil || len(infos) != 0 {
			t.Fatalf("expected an empty page, got (%v, %v)", infos, err)
		}
	})

	t.Run("a listing's bookings for its owner, without entry codes", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		ownerID := uuid.New()
		parking := testParking(ownerID, dto.ParkingRate{})
		page := dto.Page{Limit: 20, Offset: 0}

		f.parkingOperation.EXPECT().GetParking(gomock.Any(), parking.ID).Return(parking, nil)
		f.repo.EXPECT().GetByParkingID(gomock.Any(), entity.ParkingID(parking.ID), page).
			Return([]*aggregate.Booking{testBooking(uuid.New(), entity.BookingStatusActive)}, nil)

		infos, err := f.svc.ListParkingBookings(t.Context(), parking.ID, dto.Caller{ID: ownerID, Admin: false}, page)
		if err != nil || len(infos) != 1 || infos[0].EntryCode != nil {
			t.Fatalf("unexpected result (%v, %v)", infos, err)
		}
	})

	t.Run("a listing's bookings: 403 for another user, 503 while the owner can't be read", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		parking := testParking(uuid.New(), dto.ParkingRate{})
		gomock.InOrder(
			f.parkingOperation.EXPECT().GetParking(gomock.Any(), parking.ID).Return(parking, nil),
			f.parkingOperation.EXPECT().GetParking(gomock.Any(), parking.ID).Return(nil, errs.ErrDependencyUnavailable("down", errTestDB)),
		)

		caller := dto.Caller{ID: uuid.New(), Admin: false}

		_, err := f.svc.ListParkingBookings(t.Context(), parking.ID, caller, dto.Page{Limit: 20, Offset: 0})
		expectErr(t, err, errs.ErrorNotOwner)

		_, err = f.svc.ListParkingBookings(t.Context(), parking.ID, caller, dto.Page{Limit: 20, Offset: 0})
		expectErr(t, err, errs.ErrorDependencyUnavailable)
	})

	t.Run("an admin lists a listing's bookings without asking parking-operation", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		parkingID := uuid.New()
		f.repo.EXPECT().GetByParkingID(gomock.Any(), entity.ParkingID(parkingID), gomock.Any()).Return(nil, nil)

		if _, err := f.svc.ListParkingBookings(t.Context(), parkingID, dto.Caller{ID: uuid.New(), Admin: true}, dto.Page{}); err != nil {
			t.Fatalf("ListParkingBookings: %v", err)
		}
	})
}

func TestDeleteBooking(t *testing.T) {
	t.Parallel()

	t.Run("the driver deletes an unpaid booking", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		driverID := uuid.New()
		booking := testBooking(driverID, entity.BookingStatusPending)
		f.repo.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)
		f.repo.EXPECT().DeleteUnpaid(inTx(), booking.ID).Return(nil)
		f.expectCount(booking.ParkingID, 0)

		if err := f.svc.DeleteBooking(t.Context(), booking.ID.UUID(), dto.Caller{ID: driverID, Admin: false}); err != nil {
			t.Fatalf("DeleteBooking: %v", err)
		}
	})

	t.Run("409 for a paid booking", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		driverID := uuid.New()
		booking := testBooking(driverID, entity.BookingStatusActive)
		f.repo.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)
		f.repo.EXPECT().DeleteUnpaid(gomock.Any(), booking.ID).Return(repoerrs.ErrBookingPaid)

		err := f.svc.DeleteBooking(t.Context(), booking.ID.UUID(), dto.Caller{ID: driverID, Admin: false})
		expectErr(t, err, errs.ErrorBookingPaid)
	})

	t.Run("403 for the listing's owner: only the driver or an admin deletes", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		booking := testBooking(uuid.New(), entity.BookingStatusPending)
		f.repo.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)

		err := f.svc.DeleteBooking(t.Context(), booking.ID.UUID(), dto.Caller{ID: uuid.New(), Admin: false})
		expectErr(t, err, errs.ErrorNotOwner)
	})

	t.Run("404 for a booking deleted in between", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		booking := testBooking(uuid.New(), entity.BookingStatusPending)
		f.repo.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)
		f.repo.EXPECT().DeleteUnpaid(gomock.Any(), booking.ID).Return(repoerrs.ErrBookingNotFound)

		err := f.svc.DeleteBooking(t.Context(), booking.ID.UUID(), dto.Caller{ID: uuid.New(), Admin: true})
		expectErr(t, err, errs.ErrorBookingNotFound)
	})
}

// A listing without coordinates must not be booked at latitude 0, longitude 0.
func TestCreateBooking_ListingWithoutLocation(t *testing.T) {
	t.Parallel()

	f := newBookingFixture(t) // the repository is never called
	parking := testParking(uuid.New(), dto.ParkingRate{HourlyRate: ptr(8.0), DailyRate: nil, MinimumBookingDurationHours: 1})
	parking.Location = nil
	f.parkingOperation.EXPECT().GetParking(gomock.Any(), parking.ID).Return(parking, nil)

	start := time.Now().Add(24 * time.Hour)
	_, err := f.svc.CreateBooking(t.Context(), uuid.New(), parking.ID, start, start.Add(2*time.Hour))
	expectErr(t, err, errs.ErrorValidationFailed)
}
