// Package handler handles the events the notification service gets from the other
// services, on top of the service layer.
package handler

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/kafka"
	"github.com/estmaxime/parkly/services/shared/logger"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"
	chattingv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/chatting/v1"
	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"
)

// A push that comes too late is worse than none, for example after this service was down.
const (
	maxChatMessageAge = time.Hour
	maxReviewAge      = 48 * time.Hour
)

// NotificationService sends pushes, once per event id, and forgets users' devices.
type NotificationService interface {
	NotifyChatMessage(
		ctx context.Context, eventID, recipientID, conversationID, messageID, senderID uuid.UUID, content string,
	) error
	NotifyBookingOverReview(ctx context.Context, eventID, userID, bookingID, parkingID uuid.UUID) error
	RemoveAllDevices(ctx context.Context, userID uuid.UUID) error
}

// Handler handles the events of the topics in Subscriptions.
type Handler struct {
	notifications NotificationService
}

// New returns a Handler.
func New(notifications NotificationService) *Handler {
	return &Handler{notifications: notifications}
}

// Subscriptions are the topics this service reads.
func (h *Handler) Subscriptions() []kafka.Subscription {
	return []kafka.Subscription{kafka.On(h.ChatEvent), kafka.On(h.BookingEvent), kafka.On(h.UserEvent)}
}

// ChatEvent handles parkly.chat-messages: the recipient gets a push.
func (h *Handler) ChatEvent(ctx context.Context, meta kafka.Meta, event *chattingv1.ChatEvent) error {
	sent := event.GetMessageSent()
	if sent == nil {
		return kafka.SkipUnknown(ctx)
	}

	if tooOld(ctx, meta.OccurredAt, maxChatMessageAge) {
		return nil
	}

	ids, err := parseIDs(
		field{"recipient_id", sent.GetRecipientId()}, field{"conversation_id", sent.GetConversationId()},
		field{"message_id", sent.GetMessageId()}, field{"sender_id", sent.GetSenderId()},
	)
	if err != nil {
		return err
	}

	//nolint:wrapcheck // the consumer logs service errors as they are
	return h.notifications.NotifyChatMessage(ctx, meta.ID, ids[0], ids[1], ids[2], ids[3], sent.GetPreview())
}

// BookingEvent handles parkly.bookings: when a booking has ended, its driver is asked for a review.
func (h *Handler) BookingEvent(ctx context.Context, meta kafka.Meta, event *bookingpaymentv1.BookingEvent) error {
	switch e := event.GetEvent().(type) {
	case *bookingpaymentv1.BookingEvent_BookingEnded:
		booking := e.BookingEnded.GetBooking()

		ids, err := parseIDs(
			field{"driver_id", booking.GetDriverId()}, field{"id", booking.GetId()}, field{"parking_id", booking.GetParkingId()},
		)
		if err != nil {
			return err
		}

		// The booking's age, not the event's: a booking can be long over when booking-payment publishes it.
		if tooOld(ctx, booking.GetEndTime().AsTime(), maxReviewAge) {
			return nil
		}

		//nolint:wrapcheck // the consumer logs service errors as they are
		return h.notifications.NotifyBookingOverReview(ctx, meta.ID, ids[0], ids[1], ids[2])
	case *bookingpaymentv1.BookingEvent_BookingRequested, *bookingpaymentv1.BookingEvent_BookingConfirmed,
		*bookingpaymentv1.BookingEvent_BookingRejected, *bookingpaymentv1.BookingEvent_BookingCancelled:
		return nil // for the emails, which aren't sent yet
	default:
		return kafka.SkipUnknown(ctx)
	}
}

// UserEvent handles parkly.users: a deleted user's devices are forgotten.
func (h *Handler) UserEvent(ctx context.Context, _ kafka.Meta, event *userv1.UserEvent) error {
	deleted := event.GetUserDeleted()
	if deleted == nil {
		return kafka.SkipUnknown(ctx)
	}

	userID, err := kafka.ParseID("user_id", deleted.GetUserId())
	if err != nil {
		return err
	}

	return h.notifications.RemoveAllDevices(ctx, userID) //nolint:wrapcheck // the consumer logs service errors as they are
}

func tooOld(ctx context.Context, since time.Time, maxAge time.Duration) bool {
	if time.Since(since) <= maxAge {
		return false
	}

	if l, ok := logger.FromCtx(ctx); ok {
		l.Info("skipping a push that comes too late")
	}

	return true
}

type field struct{ name, value string }

func parseIDs(fields ...field) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, len(fields))

	for i, f := range fields {
		id, err := kafka.ParseID(f.name, f.value)
		if err != nil {
			return nil, err
		}

		ids[i] = id
	}

	return ids, nil
}
