package events_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/estmaxime/parkly/services/shared/outbox"
	"github.com/estmaxime/parkly/services/shared/outbox/outboxtest"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/events"
)

func TestPublisher_BookingEvents(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	cancelBefore := start.Add(-2 * time.Hour)
	booking := func(status entity.BookingStatus, reason entity.CallOffReason) *aggregate.Booking {
		return &aggregate.Booking{
			ID: entity.NewBookingID(), ParkingID: entity.NewParkingID(), UserID: entity.NewUserID(), OwnerID: entity.NewUserID(),
			Status: status, StartTime: start, EndTime: start.Add(2 * time.Hour), CalledOffReason: reason,
			Price:   entity.Money{AmountCents: 1600, Currency: "EUR"},
			Parking: entity.ParkingSnapshot{Title: "Garage", Address: "1 Main St", Latitude: 48.1, Longitude: 17.1},
		}
	}
	price := &bookingpaymentv1.Money{AmountCents: 1600, Currency: "EUR"}

	for name, tc := range map[string]struct {
		booking *aggregate.Booking
		publish func(ctx context.Context, p *events.Publisher, b *aggregate.Booking) error
		want    func(b *bookingpaymentv1.Booking) *bookingpaymentv1.BookingEvent
	}{
		"requested": {
			booking: booking(entity.BookingStatusPending, ""),
			publish: func(ctx context.Context, p *events.Publisher, b *aggregate.Booking) error {
				return p.BookingRequested(ctx, b, cancelBefore)
			},
			want: func(b *bookingpaymentv1.Booking) *bookingpaymentv1.BookingEvent {
				return &bookingpaymentv1.BookingEvent{Event: &bookingpaymentv1.BookingEvent_BookingRequested{
					BookingRequested: &bookingpaymentv1.BookingRequested{Booking: b, CancelBefore: timestamppb.New(cancelBefore)},
				}}
			},
		},
		"confirmed": {
			booking: booking(entity.BookingStatusPending, ""),
			publish: func(ctx context.Context, p *events.Publisher, b *aggregate.Booking) error {
				return p.BookingConfirmed(ctx, b, cancelBefore)
			},
			want: func(b *bookingpaymentv1.Booking) *bookingpaymentv1.BookingEvent {
				return &bookingpaymentv1.BookingEvent{Event: &bookingpaymentv1.BookingEvent_BookingConfirmed{
					BookingConfirmed: &bookingpaymentv1.BookingConfirmed{Booking: b, CancelBefore: timestamppb.New(cancelBefore)},
				}}
			},
		},
		"rejected, not paid": {
			booking: booking(entity.BookingStatusRejected, entity.CallOffSlotTaken),
			publish: func(ctx context.Context, p *events.Publisher, b *aggregate.Booking) error {
				return p.BookingCalledOff(ctx, b, nil)
			},
			want: func(b *bookingpaymentv1.Booking) *bookingpaymentv1.BookingEvent {
				return &bookingpaymentv1.BookingEvent{Event: &bookingpaymentv1.BookingEvent_BookingRejected{
					BookingRejected: &bookingpaymentv1.BookingRejected{
						Booking: b, Reason: bookingpaymentv1.CallOffReason_CALL_OFF_REASON_SLOT_TAKEN, Refund: nil,
					},
				}}
			},
		},
		"cancelled and refunded": {
			booking: booking(entity.BookingStatusCancelled, entity.CallOffAccountDeleted),
			publish: func(ctx context.Context, p *events.Publisher, b *aggregate.Booking) error {
				return p.BookingCalledOff(ctx, b, &b.Price)
			},
			want: func(b *bookingpaymentv1.Booking) *bookingpaymentv1.BookingEvent {
				return &bookingpaymentv1.BookingEvent{Event: &bookingpaymentv1.BookingEvent_BookingCancelled{
					BookingCancelled: &bookingpaymentv1.BookingCancelled{
						Booking: b, Reason: bookingpaymentv1.CallOffReason_CALL_OFF_REASON_ACCOUNT_DELETED, Refund: price,
					},
				}}
			},
		},
		"ended": {
			booking: booking(entity.BookingStatusActive, ""),
			publish: func(ctx context.Context, p *events.Publisher, b *aggregate.Booking) error {
				return p.BookingEnded(ctx, b)
			},
			want: func(b *bookingpaymentv1.Booking) *bookingpaymentv1.BookingEvent {
				return &bookingpaymentv1.BookingEvent{Event: &bookingpaymentv1.BookingEvent_BookingEnded{
					BookingEnded: &bookingpaymentv1.BookingEnded{Booking: b},
				}}
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			b := tc.booking
			key, got := outboxtest.Saved[*bookingpaymentv1.BookingEvent](t, func(ctx context.Context, store *outbox.Store) error {
				return tc.publish(ctx, events.NewPublisher(store), b)
			})

			want := tc.want(&bookingpaymentv1.Booking{
				Id: b.ID.String(), ParkingId: b.ParkingID.String(), DriverId: b.UserID.String(), OwnerId: b.OwnerID.String(),
				ParkingTitle: "Garage", ParkingAddress: "1 Main St",
				StartTime: timestamppb.New(b.StartTime), EndTime: timestamppb.New(b.EndTime), Total: price,
			})
			if key != b.ID.String() || !proto.Equal(got, want) {
				t.Errorf("saved %s: %v\nwant %s: %v", key, got, b.ID, want)
			}
		})
	}
}

// Every reason needs its own value in the contract: an unspecified one tells the reader nothing.
func TestPublisher_CallOffReasons(t *testing.T) {
	t.Parallel()

	seen := make(map[bookingpaymentv1.CallOffReason]entity.CallOffReason)

	for _, reason := range []entity.CallOffReason{
		entity.CallOffByDriver, entity.CallOffByOwner, entity.CallOffByAdmin,
		entity.CallOffSlotTaken, entity.CallOffListingDeleted, entity.CallOffAccountDeleted,
	} {
		b := &aggregate.Booking{ID: entity.NewBookingID(), Status: entity.BookingStatusCancelled, CalledOffReason: reason}

		_, event := outboxtest.Saved[*bookingpaymentv1.BookingEvent](t, func(ctx context.Context, store *outbox.Store) error {
			return events.NewPublisher(store).BookingCalledOff(ctx, b, nil)
		})

		got := event.GetBookingCancelled().GetReason()
		if other, taken := seen[got]; taken || got == bookingpaymentv1.CallOffReason_CALL_OFF_REASON_UNSPECIFIED {
			t.Errorf("%s is published as %s, like %q", reason, got, other)
		}

		seen[got] = reason
	}
}

func TestPublisher_BookingCountChanged(t *testing.T) {
	t.Parallel()

	parkingID := uuid.New()
	key, got := outboxtest.Saved[*bookingpaymentv1.BookingCountChanged](t, func(ctx context.Context, store *outbox.Store) error {
		return events.NewPublisher(store).BookingCountChanged(ctx, parkingID, 12)
	})

	if key != parkingID.String() || got.GetParkingId() != parkingID.String() || got.GetTotalBookings() != 12 {
		t.Errorf("saved %s: %v", key, got)
	}
}
