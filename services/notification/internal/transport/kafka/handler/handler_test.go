package handler_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/estmaxime/parkly/services/shared/kafka"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"
	chattingv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/chatting/v1"
	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/notification/internal/transport/kafka/handler"
)

var errDown = errors.New("expo is down")

// fakeNotifications records the ids of every call, in the order of its arguments.
type fakeNotifications struct {
	calls   [][]uuid.UUID
	content string
	err     error
}

func (f *fakeNotifications) NotifyChatMessage(
	_ context.Context, eventID, recipientID, conversationID, messageID, senderID uuid.UUID, content string,
) error {
	f.calls = append(f.calls, []uuid.UUID{eventID, recipientID, conversationID, messageID, senderID})
	f.content = content

	return f.err
}

func (f *fakeNotifications) NotifyBookingOverReview(_ context.Context, eventID, userID, bookingID, parkingID uuid.UUID) error {
	f.calls = append(f.calls, []uuid.UUID{eventID, userID, bookingID, parkingID})

	return f.err
}

func (f *fakeNotifications) RemoveAllDevices(_ context.Context, userID uuid.UUID) error {
	f.calls = append(f.calls, []uuid.UUID{userID})

	return f.err
}

func metaOf(age time.Duration) kafka.Meta {
	return kafka.Meta{ID: uuid.New(), OccurredAt: time.Now().Add(-age)}
}

// check fails t unless the handler called the service with want (nil for no call) and returned a
// fitting error.
func check(t *testing.T, f *fakeNotifications, err error, want []uuid.UUID, permanent bool) {
	t.Helper()

	if want == nil && len(f.calls) != 0 {
		t.Errorf("called the service with %v, want no call", f.calls)
	}

	if want != nil && (len(f.calls) != 1 || !slices.Equal(f.calls[0], want)) {
		t.Errorf("called the service with %v, want %v", f.calls, want)
	}

	if kafka.IsPermanent(err) != permanent {
		t.Errorf("error = %v, want a permanent one: %t", err, permanent)
	}

	if !permanent && !errors.Is(err, f.err) {
		t.Errorf("error = %v, want %v", err, f.err)
	}
}

func TestHandler_ChatEvent(t *testing.T) {
	t.Parallel()

	recipientID, conversationID, messageID, senderID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	sent := func(recipient string) *chattingv1.ChatEvent {
		return &chattingv1.ChatEvent{Event: &chattingv1.ChatEvent_MessageSent{MessageSent: &chattingv1.MessageSent{
			MessageId: messageID.String(), ConversationId: conversationID.String(), SenderId: senderID.String(),
			RecipientId: recipient, Preview: "hi",
		}}}
	}
	fresh, late := metaOf(59*time.Minute), metaOf(61*time.Minute)
	call := []uuid.UUID{fresh.ID, recipientID, conversationID, messageID, senderID}

	for name, tc := range map[string]struct {
		meta      kafka.Meta
		event     *chattingv1.ChatEvent
		err       error
		call      []uuid.UUID
		permanent bool
	}{
		"new message":     {meta: fresh, event: sent(recipientID.String()), call: call},
		"failure":         {meta: fresh, event: sent(recipientID.String()), err: errDown, call: call},
		"an hour too old": {meta: late, event: sent(recipientID.String())},
		"bad id":          {meta: fresh, event: sent("nobody"), permanent: true},
		"unknown event":   {meta: fresh, event: &chattingv1.ChatEvent{}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := &fakeNotifications{err: tc.err}
			err := handler.New(f).ChatEvent(t.Context(), tc.meta, tc.event)
			check(t, f, err, tc.call, tc.permanent)

			if tc.call != nil && f.content != "hi" {
				t.Errorf("content = %q", f.content)
			}
		})
	}
}

func TestHandler_BookingEvent(t *testing.T) {
	t.Parallel()

	driverID, bookingID, parkingID := uuid.New(), uuid.New(), uuid.New()
	ended := func(driver string, ago time.Duration) *bookingpaymentv1.BookingEvent {
		return &bookingpaymentv1.BookingEvent{Event: &bookingpaymentv1.BookingEvent_BookingEnded{
			BookingEnded: &bookingpaymentv1.BookingEnded{Booking: &bookingpaymentv1.Booking{
				Id: bookingID.String(), ParkingId: parkingID.String(), DriverId: driver, OwnerId: uuid.NewString(),
				EndTime: timestamppb.New(time.Now().Add(-ago)),
			}},
		}}
	}
	fresh := metaOf(0)
	call := []uuid.UUID{fresh.ID, driverID, bookingID, parkingID}

	for name, tc := range map[string]struct {
		event     *bookingpaymentv1.BookingEvent
		err       error
		call      []uuid.UUID
		permanent bool
	}{
		"ended":         {event: ended(driverID.String(), 47*time.Hour), call: call},
		"failure":       {event: ended(driverID.String(), time.Minute), err: errDown, call: call},
		"long over":     {event: ended(driverID.String(), 49*time.Hour)},
		"bad id":        {event: ended("nobody", time.Minute), permanent: true},
		"no booking":    {event: &bookingpaymentv1.BookingEvent{Event: &bookingpaymentv1.BookingEvent_BookingEnded{}}, permanent: true},
		"for an email":  {event: &bookingpaymentv1.BookingEvent{Event: &bookingpaymentv1.BookingEvent_BookingConfirmed{}}},
		"unknown event": {event: &bookingpaymentv1.BookingEvent{}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := &fakeNotifications{err: tc.err}
			check(t, f, handler.New(f).BookingEvent(t.Context(), fresh, tc.event), tc.call, tc.permanent)
		})
	}
}

func TestHandler_UserEvent(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	deleted := func(id string) *userv1.UserEvent {
		return &userv1.UserEvent{Event: &userv1.UserEvent_UserDeleted{UserDeleted: &userv1.UserDeleted{UserId: id}}}
	}

	for name, tc := range map[string]struct {
		event     *userv1.UserEvent
		err       error
		call      []uuid.UUID
		permanent bool
	}{
		"deleted, however long ago": {event: deleted(userID.String()), call: []uuid.UUID{userID}},
		"failure":                   {event: deleted(userID.String()), err: errDown, call: []uuid.UUID{userID}},
		"bad id":                    {event: deleted("nobody"), permanent: true},
		"unknown event":             {event: &userv1.UserEvent{}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := &fakeNotifications{err: tc.err}
			check(t, f, handler.New(f).UserEvent(t.Context(), metaOf(6*24*time.Hour), tc.event), tc.call, tc.permanent)
		})
	}
}
