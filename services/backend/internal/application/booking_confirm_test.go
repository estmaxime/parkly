package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/estmaxime/parkly/internal/application"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	repomocks "github.com/estmaxime/parkly/mocks/repository"
)

// confirmFixture is a pending booking about to be confirmed by its listing's owner, which rejects two
// overlapping ones.
type confirmFixture struct {
	repo     *repomocks.MockBookingRepository
	refunder *repomocks.MockBookingPaymentRefunder
	service  *application.BookingService
	logs     *observer.ObservedLogs
	ownerID  uuid.UUID
	booking  *aggregate.Booking
	rejected []*aggregate.Booking
}

func newConfirmFixture(t *testing.T) *confirmFixture {
	t.Helper()

	ctrl := gomock.NewController(t)
	cache := repomocks.NewMockBookingCache(ctrl)
	parkings := repomocks.NewMockParkingReader(ctrl)
	core, logs := observer.New(zap.ErrorLevel)
	parkingID := uuid.New()

	f := &confirmFixture{
		repo:     repomocks.NewMockBookingRepository(ctrl),
		refunder: repomocks.NewMockBookingPaymentRefunder(ctrl),
		service:  nil,
		logs:     logs,
		ownerID:  uuid.New(),
		booking:  testBooking(uuid.New(), uuid.New(), parkingID, entity.BookingStatusPending),
		rejected: []*aggregate.Booking{
			testBooking(uuid.New(), uuid.New(), parkingID, entity.BookingStatusRejected),
			testBooking(uuid.New(), uuid.New(), parkingID, entity.BookingStatusRejected),
		},
	}
	f.service = application.NewBookingService(f.repo, cache, nil, parkings, nil, f.refunder, zap.New(core))

	parkings.EXPECT().GetParkingByID(gomock.Any(), parkingID).Return(testParkingDTO(parkingID, f.ownerID), nil).AnyTimes()
	cache.EXPECT().GetBookingByID(gomock.Any(), f.booking.ID.UUID()).Return(f.booking, nil)
	cache.EXPECT().SetBooking(gomock.Any(), f.booking).Return(nil)
	cache.EXPECT().DeleteBookingsByUserID(gomock.Any(), f.booking.UserID.UUID()).Return(nil)

	for _, b := range f.rejected {
		cache.EXPECT().InvalidateBooking(gomock.Any(), b.ID.UUID(), b.UserID.UUID()).Return(nil)
	}

	return f
}

func (f *confirmFixture) confirm(ctx context.Context) error {
	return f.service.ChangeBookingStatus(
		ctx, f.booking.ID.UUID(), string(entity.BookingStatusActive), f.ownerID, string(entity.OwnerRole))
}

// This is the bug the refunds guard against: the confirm trigger rejected paid bookings and nobody
// refunded them.
func TestBooking_ConfirmRefundsEachRejectedBookingOnce(t *testing.T) {
	t.Parallel()

	f := newConfirmFixture(t)

	gomock.InOrder(
		f.repo.EXPECT().Confirm(gomock.Any(), f.booking.ID).Return(f.rejected, nil),
		f.refunder.EXPECT().RefundBookingPayment(gomock.Any(), f.rejected[0]).Return(nil),
		f.refunder.EXPECT().RefundBookingPayment(gomock.Any(), f.rejected[1]).Return(nil),
	)

	if err := f.confirm(t.Context()); err != nil {
		t.Fatalf("confirm: %v", err)
	}
}

func TestBooking_ConfirmRefundsNothingForAFreeBooking(t *testing.T) {
	t.Parallel()

	f := newConfirmFixture(t)
	f.rejected[0].TotalPrice = 0
	f.repo.EXPECT().Confirm(gomock.Any(), f.booking.ID).Return(f.rejected, nil)
	f.refunder.EXPECT().RefundBookingPayment(gomock.Any(), f.rejected[1]).Return(nil)

	if err := f.confirm(t.Context()); err != nil {
		t.Fatalf("confirm: %v", err)
	}
}

func TestBooking_ConfirmStandsWhenARefundFails(t *testing.T) {
	t.Parallel()

	f := newConfirmFixture(t)
	f.repo.EXPECT().Confirm(gomock.Any(), f.booking.ID).Return(f.rejected, nil)
	f.refunder.EXPECT().RefundBookingPayment(gomock.Any(), f.rejected[0]).Return(errors.New("stripe is down"))
	f.refunder.EXPECT().RefundBookingPayment(gomock.Any(), f.rejected[1]).Return(nil)

	if err := f.confirm(t.Context()); err != nil || f.booking.Status != entity.BookingStatusActive {
		t.Fatalf("the confirm must stand, got status %s and %v", f.booking.Status, err)
	}

	entries := f.logs.All()
	if len(entries) != 1 || entries[0].ContextMap()["booking_id"] != f.rejected[0].ID.String() {
		t.Fatalf("expected one error for booking %s, got %+v", f.rejected[0].ID, entries)
	}
}

func TestBooking_ConfirmRefundsGoOnWhenTheCallerGoesAway(t *testing.T) {
	t.Parallel()

	f := newConfirmFixture(t)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	f.repo.EXPECT().Confirm(gomock.Any(), f.booking.ID).
		DoAndReturn(func(context.Context, entity.BookingID) ([]*aggregate.Booking, error) {
			cancel()

			return f.rejected, nil
		})
	f.refunder.EXPECT().RefundBookingPayment(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ *aggregate.Booking) error {
			if _, bounded := ctx.Deadline(); !bounded {
				t.Error("the refunds must have a deadline")
			}

			return ctx.Err()
		}).Times(len(f.rejected))

	if err := f.confirm(ctx); err != nil || f.logs.Len() != 0 {
		t.Fatalf("confirm = %v, logged %+v", err, f.logs.All())
	}
}
