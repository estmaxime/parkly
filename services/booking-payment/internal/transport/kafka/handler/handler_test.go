package handler_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/kafka"

	parkingoperationv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/parking_operation/v1"
	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/kafka/handler"
)

var errDown = errors.New("database is down")

type call struct {
	account, listing uuid.UUID
	reason           entity.CallOffReason
}

type fakeBookings struct {
	calls []call
	err   error
}

func (f *fakeBookings) CancelAccountBookings(_ context.Context, userID uuid.UUID) error {
	f.calls = append(f.calls, call{account: userID})

	return f.err
}

func (f *fakeBookings) CancelListingBookings(_ context.Context, parkingID uuid.UUID, reason entity.CallOffReason) error {
	f.calls = append(f.calls, call{listing: parkingID, reason: reason})

	return f.err
}

func TestHandler(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	userDeleted := func(userID string) *userv1.UserEvent {
		return &userv1.UserEvent{Event: &userv1.UserEvent_UserDeleted{UserDeleted: &userv1.UserDeleted{UserId: userID}}}
	}
	listingDeleted := func(parkingID string, reason parkingoperationv1.ListingDeletionReason) *parkingoperationv1.ListingEvent {
		return &parkingoperationv1.ListingEvent{Event: &parkingoperationv1.ListingEvent_ListingDeleted{
			ListingDeleted: &parkingoperationv1.ListingDeleted{ParkingId: parkingID, Reason: reason},
		}}
	}
	byOwner := parkingoperationv1.ListingDeletionReason_LISTING_DELETION_REASON_OWNER
	withAccount := parkingoperationv1.ListingDeletionReason_LISTING_DELETION_REASON_ACCOUNT_DELETED

	for name, tc := range map[string]struct {
		user      *userv1.UserEvent
		listing   *parkingoperationv1.ListingEvent
		err       error
		call      *call
		permanent bool
	}{
		"a deleted user":              {user: userDeleted(id.String()), call: &call{account: id}},
		"a deleted user, but no luck": {user: userDeleted(id.String()), err: errDown, call: &call{account: id}},
		"a deleted user without id":   {user: userDeleted(""), permanent: true},
		"an unknown user event":       {user: &userv1.UserEvent{}},
		"a deleted listing": {
			listing: listingDeleted(id.String(), byOwner), call: &call{listing: id, reason: entity.CallOffListingDeleted},
		},
		"a deleted listing, but no luck": {
			listing: listingDeleted(id.String(), byOwner), err: errDown, call: &call{listing: id, reason: entity.CallOffListingDeleted},
		},
		"a listing deleted with its owner": {
			listing: listingDeleted(id.String(), withAccount), call: &call{listing: id, reason: entity.CallOffAccountDeleted},
		},
		"a deleted listing without id": {listing: listingDeleted("", byOwner), permanent: true},
		"a changed listing": {
			listing: &parkingoperationv1.ListingEvent{Event: &parkingoperationv1.ListingEvent_ListingChanged{}},
		},
		"an unknown listing event": {listing: &parkingoperationv1.ListingEvent{}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var err error

			f := &fakeBookings{err: tc.err}
			if tc.user != nil {
				err = handler.New(f).UserEvent(t.Context(), kafka.Meta{}, tc.user)
			} else {
				err = handler.New(f).ListingEvent(t.Context(), kafka.Meta{}, tc.listing)
			}

			if kafka.IsPermanent(err) != tc.permanent || (!tc.permanent && !errors.Is(err, tc.err)) {
				t.Errorf("error = %v, want %v or a permanent one: %t", err, tc.err, tc.permanent)
			}

			switch {
			case tc.call == nil && len(f.calls) != 0:
				t.Errorf("calls = %+v, want none", f.calls)
			case tc.call != nil && (len(f.calls) != 1 || f.calls[0] != *tc.call):
				t.Errorf("calls = %+v, want %+v", f.calls, *tc.call)
			}
		})
	}
}
