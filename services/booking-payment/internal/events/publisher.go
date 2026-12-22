// Package events turns what happened in this service into the messages of
// services/protos and saves them in the outbox, which sends them to Kafka.
package events

import (
	"context"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/estmaxime/parkly/services/shared/outbox"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
)

// Publisher saves the booking-payment service's events.
type Publisher struct {
	outbox *outbox.Store
}

var _ service.EventPublisher = (*Publisher)(nil)

// NewPublisher returns a Publisher that saves events in store.
func NewPublisher(store *outbox.Store) *Publisher {
	return &Publisher{outbox: store}
}

// BookingRequested tells the owner about a paid booking that waits for them.
func (p *Publisher) BookingRequested(ctx context.Context, booking *aggregate.Booking, cancelBefore time.Time) error {
	return p.booking(ctx, booking, &bookingpaymentv1.BookingEvent{
		Event: &bookingpaymentv1.BookingEvent_BookingRequested{BookingRequested: &bookingpaymentv1.BookingRequested{
			Booking: toBooking(booking), CancelBefore: timestamppb.New(cancelBefore),
		}},
	})
}

// BookingConfirmed tells the driver that their booking stands.
func (p *Publisher) BookingConfirmed(ctx context.Context, booking *aggregate.Booking, cancelBefore time.Time) error {
	return p.booking(ctx, booking, &bookingpaymentv1.BookingEvent{
		Event: &bookingpaymentv1.BookingEvent_BookingConfirmed{BookingConfirmed: &bookingpaymentv1.BookingConfirmed{
			Booking: toBooking(booking), CancelBefore: timestamppb.New(cancelBefore),
		}},
	})
}

// BookingCalledOff sends BookingRejected for a rejected booking and BookingCancelled for a cancelled one.
func (p *Publisher) BookingCalledOff(ctx context.Context, booking *aggregate.Booking, refund *entity.Money) error {
	var refunded *bookingpaymentv1.Money
	if refund != nil {
		refunded = toMoney(*refund)
	}

	if booking.Status == entity.BookingStatusRejected {
		return p.booking(ctx, booking, &bookingpaymentv1.BookingEvent{
			Event: &bookingpaymentv1.BookingEvent_BookingRejected{BookingRejected: &bookingpaymentv1.BookingRejected{
				Booking: toBooking(booking), Reason: toReason(booking.CalledOffReason), Refund: refunded,
			}},
		})
	}

	return p.booking(ctx, booking, &bookingpaymentv1.BookingEvent{
		Event: &bookingpaymentv1.BookingEvent_BookingCancelled{BookingCancelled: &bookingpaymentv1.BookingCancelled{
			Booking: toBooking(booking), Reason: toReason(booking.CalledOffReason), Refund: refunded,
		}},
	})
}

// BookingEnded makes the notification service ask the driver for a review.
func (p *Publisher) BookingEnded(ctx context.Context, booking *aggregate.Booking) error {
	return p.booking(ctx, booking, &bookingpaymentv1.BookingEvent{
		Event: &bookingpaymentv1.BookingEvent_BookingEnded{BookingEnded: &bookingpaymentv1.BookingEnded{
			Booking: toBooking(booking),
		}},
	})
}

// BookingCountChanged updates the number of bookings a listing shows.
func (p *Publisher) BookingCountChanged(ctx context.Context, parkingID uuid.UUID, total int) error {
	return p.outbox.Add(ctx, parkingID.String(), &bookingpaymentv1.BookingCountChanged{
		ParkingId:     parkingID.String(),
		TotalBookings: int32(total), //nolint:gosec // a listing never has two billion bookings
	})
}

func (p *Publisher) booking(ctx context.Context, booking *aggregate.Booking, event *bookingpaymentv1.BookingEvent) error {
	return p.outbox.Add(ctx, booking.ID.String(), event)
}

func toBooking(b *aggregate.Booking) *bookingpaymentv1.Booking {
	return &bookingpaymentv1.Booking{
		Id:             b.ID.String(),
		ParkingId:      b.ParkingID.String(),
		DriverId:       b.UserID.String(),
		OwnerId:        b.OwnerID.String(),
		ParkingTitle:   b.Parking.Title,
		ParkingAddress: b.Parking.Address,
		StartTime:      timestamppb.New(b.StartTime),
		EndTime:        timestamppb.New(b.EndTime),
		Total:          toMoney(b.Price),
	}
}

func toMoney(m entity.Money) *bookingpaymentv1.Money {
	return &bookingpaymentv1.Money{AmountCents: m.AmountCents, Currency: m.Currency}
}

func toReason(r entity.CallOffReason) bookingpaymentv1.CallOffReason {
	switch r {
	case entity.CallOffByDriver:
		return bookingpaymentv1.CallOffReason_CALL_OFF_REASON_DRIVER
	case entity.CallOffByOwner:
		return bookingpaymentv1.CallOffReason_CALL_OFF_REASON_OWNER
	case entity.CallOffByAdmin:
		return bookingpaymentv1.CallOffReason_CALL_OFF_REASON_ADMIN
	case entity.CallOffSlotTaken:
		return bookingpaymentv1.CallOffReason_CALL_OFF_REASON_SLOT_TAKEN
	case entity.CallOffListingDeleted:
		return bookingpaymentv1.CallOffReason_CALL_OFF_REASON_LISTING_DELETED
	case entity.CallOffAccountDeleted:
		return bookingpaymentv1.CallOffReason_CALL_OFF_REASON_ACCOUNT_DELETED
	default:
		return bookingpaymentv1.CallOffReason_CALL_OFF_REASON_UNSPECIFIED
	}
}
