package handler_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/kafka"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"
	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/kafka/handler"
)

var errDown = errors.New("database is down")

// fakeListings records what was asked of it.
type fakeListings struct {
	owners []uuid.UUID
	counts map[uuid.UUID]int
	err    error
}

func (f *fakeListings) DeleteOwnerListings(_ context.Context, ownerID uuid.UUID) error {
	f.owners = append(f.owners, ownerID)

	return f.err
}

func (f *fakeListings) SetBookingCount(_ context.Context, parkingID uuid.UUID, total int) error {
	f.counts = map[uuid.UUID]int{parkingID: total}

	return f.err
}

func userDeleted(id string) *userv1.UserEvent {
	return &userv1.UserEvent{Event: &userv1.UserEvent_UserDeleted{UserDeleted: &userv1.UserDeleted{UserId: id}}}
}

func TestHandler_UserEvent(t *testing.T) {
	t.Parallel()

	userID := uuid.New()

	for name, tc := range map[string]struct {
		event     *userv1.UserEvent
		err       error
		deletes   int
		permanent bool
		wantErr   bool
	}{
		"deleted user":                {event: userDeleted(userID.String()), deletes: 1},
		"a failure is tried again":    {event: userDeleted(userID.String()), err: errDown, deletes: 1, wantErr: true},
		"a bad id never works":        {event: userDeleted("nobody"), permanent: true, wantErr: true},
		"an unknown event is skipped": {event: &userv1.UserEvent{}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			listings := &fakeListings{err: tc.err}

			err := handler.New(listings).UserEvent(t.Context(), kafka.Meta{}, tc.event)
			if (err != nil) != tc.wantErr || kafka.IsPermanent(err) != tc.permanent {
				t.Errorf("UserEvent() = %v, want an error: %t, a permanent one: %t", err, tc.wantErr, tc.permanent)
			}

			if len(listings.owners) != tc.deletes || (tc.deletes > 0 && listings.owners[0] != userID) {
				t.Errorf("deleted the listings of %v", listings.owners)
			}
		})
	}
}

func TestHandler_BookingCountChanged(t *testing.T) {
	t.Parallel()

	parkingID := uuid.New()
	event := &bookingpaymentv1.BookingCountChanged{ParkingId: parkingID.String(), TotalBookings: 12}
	listings := &fakeListings{}

	if err := handler.New(listings).BookingCountChanged(t.Context(), kafka.Meta{}, event); err != nil {
		t.Fatalf("BookingCountChanged: %v", err)
	}

	if listings.counts[parkingID] != 12 {
		t.Errorf("stored %v", listings.counts)
	}

	err := handler.New(&fakeListings{err: errDown}).BookingCountChanged(t.Context(), kafka.Meta{}, event)
	if !errors.Is(err, errDown) || kafka.IsPermanent(err) {
		t.Errorf("BookingCountChanged() = %v, want an error that is tried again", err)
	}

	err = handler.New(listings).BookingCountChanged(t.Context(), kafka.Meta{}, &bookingpaymentv1.BookingCountChanged{})
	if !kafka.IsPermanent(err) {
		t.Errorf("BookingCountChanged() without an id = %v, want a permanent error", err)
	}
}
