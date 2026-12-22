// Package handler handles the events the parking-operation service gets from the
// other services, on top of the service layer.
package handler

import (
	"context"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/kafka"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"
	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
)

// ListingService changes listings after something happened in another service.
type ListingService interface {
	DeleteOwnerListings(ctx context.Context, ownerID uuid.UUID) error
	SetBookingCount(ctx context.Context, parkingID uuid.UUID, total int) error
}

// Handler handles the events of the topics in Subscriptions.
type Handler struct {
	listings ListingService
}

// New returns a Handler.
func New(listings ListingService) *Handler {
	return &Handler{listings: listings}
}

// Subscriptions are the topics this service reads.
func (h *Handler) Subscriptions() []kafka.Subscription {
	return []kafka.Subscription{kafka.On(h.UserEvent), kafka.On(h.BookingCountChanged)}
}

// UserEvent handles parkly.users: a deleted user's listings are deleted.
func (h *Handler) UserEvent(ctx context.Context, _ kafka.Meta, event *userv1.UserEvent) error {
	deleted := event.GetUserDeleted()
	if deleted == nil {
		return kafka.SkipUnknown(ctx)
	}

	userID, err := kafka.ParseID("user_id", deleted.GetUserId())
	if err != nil {
		return err
	}

	return h.listings.DeleteOwnerListings(ctx, userID) //nolint:wrapcheck // the consumer logs service errors as they are
}

// BookingCountChanged handles parkly.booking-counts: the listing shows the new count.
func (h *Handler) BookingCountChanged(ctx context.Context, _ kafka.Meta, event *bookingpaymentv1.BookingCountChanged) error {
	parkingID, err := kafka.ParseID("parking_id", event.GetParkingId())
	if err != nil {
		return err
	}

	err = h.listings.SetBookingCount(ctx, parkingID, int(event.GetTotalBookings()))

	// A count the database refuses would hold up the partition forever.
	return kafka.PermanentIf(err, errs.ErrorInvalidInput) //nolint:wrapcheck // the consumer logs service errors as they are
}
