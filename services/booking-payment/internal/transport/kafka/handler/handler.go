// Package handler handles the events the booking-payment service gets from the
// other services, on top of the service layer.
package handler

import (
	"context"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/kafka"

	parkingoperationv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/parking_operation/v1"
	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
)

// BookingService calls bookings off after their driver, owner or listing is gone.
type BookingService interface {
	CancelAccountBookings(ctx context.Context, userID uuid.UUID) error
	CancelListingBookings(ctx context.Context, parkingID uuid.UUID, reason entity.CallOffReason) error
}

// Handler handles the events of the topics in Subscriptions.
type Handler struct {
	bookings BookingService
}

// New returns a Handler.
func New(bookings BookingService) *Handler {
	return &Handler{bookings: bookings}
}

// Subscriptions are the topics this service reads.
func (h *Handler) Subscriptions() []kafka.Subscription {
	return []kafka.Subscription{kafka.On(h.UserEvent), kafka.On(h.ListingEvent)}
}

// UserEvent handles parkly.users: a deleted user's open bookings, and the ones on their
// listings, are cancelled and refunded.
func (h *Handler) UserEvent(ctx context.Context, _ kafka.Meta, event *userv1.UserEvent) error {
	deleted := event.GetUserDeleted()
	if deleted == nil {
		return kafka.SkipUnknown(ctx)
	}

	userID, err := kafka.ParseID("user_id", deleted.GetUserId())
	if err != nil {
		return err
	}

	return h.bookings.CancelAccountBookings(ctx, userID) //nolint:wrapcheck // the consumer logs service errors as they are
}

// ListingEvent handles parkly.listings: a deleted listing's open bookings are cancelled and refunded.
func (h *Handler) ListingEvent(ctx context.Context, _ kafka.Meta, event *parkingoperationv1.ListingEvent) error {
	switch e := event.GetEvent().(type) {
	case *parkingoperationv1.ListingEvent_ListingDeleted:
		parkingID, err := kafka.ParseID("parking_id", e.ListingDeleted.GetParkingId())
		if err != nil {
			return err
		}

		reason := entity.CallOffListingDeleted
		// The same as from UserEvent, whichever of the two comes first.
		if e.ListingDeleted.GetReason() == parkingoperationv1.ListingDeletionReason_LISTING_DELETION_REASON_ACCOUNT_DELETED {
			reason = entity.CallOffAccountDeleted
		}

		//nolint:wrapcheck // the consumer logs service errors as they are
		return h.bookings.CancelListingBookings(ctx, parkingID, reason)
	case *parkingoperationv1.ListingEvent_ListingChanged:
		return nil // a booking keeps the listing as it was
	default:
		return kafka.SkipUnknown(ctx)
	}
}
