package application_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/internal/application"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	repomocks "github.com/estmaxime/parkly/mocks/repository"
)

type accountBookingsFixture struct {
	repo     *repomocks.MockBookingRepository
	cache    *repomocks.MockBookingCache
	refunder *repomocks.MockBookingPaymentRefunder
	service  *application.BookingService
}

func newAccountBookingsFixture(t *testing.T) *accountBookingsFixture {
	t.Helper()

	ctrl := gomock.NewController(t)
	f := &accountBookingsFixture{
		repo:     repomocks.NewMockBookingRepository(ctrl),
		cache:    repomocks.NewMockBookingCache(ctrl),
		refunder: repomocks.NewMockBookingPaymentRefunder(ctrl),
		service:  nil,
	}
	f.service = application.NewBookingService(f.repo, f.cache, nil, nil, nil, f.refunder, nil)

	return f
}

func (f *accountBookingsFixture) expectOpen(userID uuid.UUID, bookings ...*aggregate.Booking) {
	f.repo.EXPECT().GetOpenByAccount(gomock.Any(), entity.UserID(userID), gomock.Any()).Return(bookings, nil)
}

func (f *accountBookingsFixture) expectCancel(booking *aggregate.Booking, err error) *gomock.Call {
	return f.repo.EXPECT().
		ChangeStatus(gomock.Any(), booking.ID, booking.Status, entity.BookingStatusCancelled).
		Return(err)
}

func (f *accountBookingsFixture) expectInvalidate(booking *aggregate.Booking) {
	f.cache.EXPECT().InvalidateBooking(gomock.Any(), booking.ID.UUID(), booking.UserID.UUID()).Return(nil)
}

func TestBooking_CancelAccountBookingsCancelsAndRefundsEach(t *testing.T) {
	t.Parallel()

	f := newAccountBookingsFixture(t)
	userID := uuid.New()
	made := testBooking(uuid.New(), userID, uuid.New(), entity.BookingStatusActive)
	onListing := testBooking(uuid.New(), uuid.New(), uuid.New(), entity.BookingStatusPending)
	free := testBooking(uuid.New(), userID, uuid.New(), entity.BookingStatusActive)
	free.TotalPrice = 0

	f.expectOpen(userID, made, onListing, free)
	gomock.InOrder(
		f.expectCancel(made, nil),
		f.refunder.EXPECT().RefundBookingPayment(gomock.Any(), made).Return(nil),
		f.expectCancel(onListing, nil),
		f.refunder.EXPECT().RefundBookingPayment(gomock.Any(), onListing).Return(nil),
		f.expectCancel(free, nil),
	)
	f.expectInvalidate(made)
	f.expectInvalidate(onListing)
	f.expectInvalidate(free)

	if err := f.service.CancelAccountBookings(t.Context(), userID); err != nil {
		t.Fatalf("CancelAccountBookings returned error: %v", err)
	}
}

// The mocks fail the test if the booking after the failed refund is touched.
func TestBooking_CancelAccountBookingsStopsAtAFailedRefund(t *testing.T) {
	t.Parallel()

	f := newAccountBookingsFixture(t)
	userID := uuid.New()
	first := testBooking(uuid.New(), userID, uuid.New(), entity.BookingStatusActive)
	next := testBooking(uuid.New(), userID, uuid.New(), entity.BookingStatusActive)
	refundErr := errors.New("stripe is down")

	f.expectOpen(userID, first, next)
	gomock.InOrder(
		f.expectCancel(first, nil),
		f.refunder.EXPECT().RefundBookingPayment(gomock.Any(), first).Return(refundErr),
		f.repo.EXPECT().
			ChangeStatus(gomock.Any(), first.ID, entity.BookingStatusCancelled, entity.BookingStatusActive).
			Return(nil),
	)
	f.expectInvalidate(first)

	if err := f.service.CancelAccountBookings(t.Context(), userID); !errors.Is(err, refundErr) {
		t.Fatalf("expected the refund error, got %v", err)
	}
}

// A booking someone else changed first is left alone, without a refund: DeleteCascade checks it again.
func TestBooking_CancelAccountBookingsSkipsABookingChangedMeanwhile(t *testing.T) {
	t.Parallel()

	f := newAccountBookingsFixture(t)
	userID := uuid.New()
	changed := testBooking(uuid.New(), userID, uuid.New(), entity.BookingStatusPending)
	next := testBooking(uuid.New(), userID, uuid.New(), entity.BookingStatusActive)

	f.expectOpen(userID, changed, next)
	gomock.InOrder(
		f.expectCancel(changed, repoerrs.ErrBookingStatusChanged),
		f.expectCancel(next, nil),
		f.refunder.EXPECT().RefundBookingPayment(gomock.Any(), next).Return(nil),
	)
	f.expectInvalidate(changed)
	f.expectInvalidate(next)

	if err := f.service.CancelAccountBookings(t.Context(), userID); err != nil {
		t.Fatalf("CancelAccountBookings returned error: %v", err)
	}
}
