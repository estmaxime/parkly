package service_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	repomocks "github.com/estmaxime/parkly/services/booking-payment/mocks/repository"
)

func TestBookingReminder(t *testing.T) {
	t.Parallel()

	booking := testBooking(uuid.New(), entity.BookingStatusActive)
	other := testBooking(uuid.New(), entity.BookingStatusActive)

	for name, expect := range map[string]func(bookings *repomocks.MockEndedBookingRepository, events *repomocks.MockEventPublisher){
		"publishes an ended booking and marks it, in one transaction": func(
			bookings *repomocks.MockEndedBookingRepository, events *repomocks.MockEventPublisher,
		) {
			gomock.InOrder(
				bookings.EXPECT().GetReviewDue(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, cutoff time.Time) ([]*aggregate.Booking, error) {
						if !cutoff.Equal(time.Now()) {
							t.Errorf("looks for bookings that ended before %v", cutoff)
						}

						return []*aggregate.Booking{booking}, nil
					}),
				bookings.EXPECT().MarkReviewReminded(inTx(), booking.ID).Return(true, nil),
				events.EXPECT().BookingEnded(inTx(), booking).Return(nil),
				bookings.EXPECT().GetReviewDue(gomock.Any(), gomock.Any()).Return(nil, nil),
			)
		},
		"publishes nothing for a booking that another instance took": func(
			bookings *repomocks.MockEndedBookingRepository, _ *repomocks.MockEventPublisher,
		) {
			bookings.EXPECT().GetReviewDue(gomock.Any(), gomock.Any()).Return([]*aggregate.Booking{booking}, nil).Times(2)
			bookings.EXPECT().MarkReviewReminded(inTx(), booking.ID).Return(false, nil).Times(2)
		},
		"a failure holds up neither the other bookings nor the next check": func(
			bookings *repomocks.MockEndedBookingRepository, events *repomocks.MockEventPublisher,
		) {
			gomock.InOrder(
				bookings.EXPECT().GetReviewDue(gomock.Any(), gomock.Any()).Return([]*aggregate.Booking{booking, other}, nil),
				bookings.EXPECT().MarkReviewReminded(inTx(), booking.ID).Return(true, nil),
				events.EXPECT().BookingEnded(inTx(), booking).Return(errTestDB),
				bookings.EXPECT().MarkReviewReminded(inTx(), other.ID).Return(true, nil),
				events.EXPECT().BookingEnded(inTx(), other).Return(nil),
				bookings.EXPECT().GetReviewDue(gomock.Any(), gomock.Any()).Return(nil, errTestDB),
			)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				bookings, events := repomocks.NewMockEndedBookingRepository(ctrl), repomocks.NewMockEventPublisher(ctrl)
				expect(bookings, events)

				// Two checks: at once and after five minutes.
				ctx, cancel := context.WithTimeout(t.Context(), 6*time.Minute)
				defer cancel()

				service.NewBookingReminderJob(fakeTx{}, bookings, events, 5*time.Minute, zap.NewNop()).Run(ctx)
			})
		})
	}
}
