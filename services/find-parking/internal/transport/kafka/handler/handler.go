// Package handler handles the events the find-parking service builds its search
// index from, on top of the service layer.
package handler

import (
	"context"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/kafka"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"
	parkingoperationv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/parking_operation/v1"

	"github.com/estmaxime/parkly/services/find-parking/internal/domain/entity"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/dto"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/errs"
)

// IndexService writes the search index.
type IndexService interface {
	SaveListing(ctx context.Context, listing dto.Listing) error
	DeleteListing(ctx context.Context, id uuid.UUID) error
	SaveRating(ctx context.Context, parkingID uuid.UUID, rating dto.Rating) error
	SaveBookingCount(ctx context.Context, parkingID uuid.UUID, total int) error
}

// Handler handles the events of the topics in Subscriptions.
type Handler struct {
	index IndexService
}

// New returns a Handler.
func New(index IndexService) *Handler {
	return &Handler{index: index}
}

// Subscriptions are the topics this service reads.
func (h *Handler) Subscriptions() []kafka.Subscription {
	return []kafka.Subscription{
		kafka.On(h.ListingEvent),
		kafka.On(h.ListingRatingChanged),
		kafka.On(h.BookingCountChanged),
	}
}

// ListingEvent handles parkly.listings: search shows the listing as it is now, or no longer.
func (h *Handler) ListingEvent(ctx context.Context, _ kafka.Meta, event *parkingoperationv1.ListingEvent) error {
	switch e := event.GetEvent().(type) {
	case *parkingoperationv1.ListingEvent_ListingChanged:
		return h.listingChanged(ctx, e.ListingChanged)
	case *parkingoperationv1.ListingEvent_ListingDeleted:
		id, err := kafka.ParseID("parking_id", e.ListingDeleted.GetParkingId())
		if err != nil {
			return err
		}

		return result(h.index.DeleteListing(ctx, id))
	default:
		return kafka.SkipUnknown(ctx)
	}
}

// ListingRatingChanged handles parkly.listing-ratings.
func (h *Handler) ListingRatingChanged(
	ctx context.Context, _ kafka.Meta, event *parkingoperationv1.ListingRatingChanged,
) error {
	id, err := kafka.ParseID("parking_id", event.GetParkingId())
	if err != nil {
		return err
	}

	return result(h.index.SaveRating(ctx, id, dto.Rating{
		Average: event.GetAverage(),
		Count:   int(event.GetCount()),
		Perks: entity.ParkingPerks{
			EasyAccess:      event.GetEasyAccess(),
			Safe:            event.GetSafe(),
			AccurateListing: event.GetAccurateListing(),
			GreatHost:       event.GetGreatHost(),
			Clean:           event.GetClean(),
		},
	}))
}

// BookingCountChanged handles parkly.booking-counts.
func (h *Handler) BookingCountChanged(ctx context.Context, _ kafka.Meta, event *bookingpaymentv1.BookingCountChanged) error {
	id, err := kafka.ParseID("parking_id", event.GetParkingId())
	if err != nil {
		return err
	}

	return result(h.index.SaveBookingCount(ctx, id, int(event.GetTotalBookings())))
}

func (h *Handler) listingChanged(ctx context.Context, event *parkingoperationv1.ListingChanged) error {
	// Search is by distance, so a listing without coordinates can't be found. A listing that has
	// them never loses them.
	if event.GetLocation() == nil {
		return nil
	}

	listing, err := toListing(event)
	if err != nil {
		return err
	}

	return result(h.index.SaveListing(ctx, listing))
}

// result makes the consumer put an event on the dead-letter topic when the index refuses its
// values: trying again would hold up every later event of the partition forever.
func result(err error) error {
	return kafka.PermanentIf(err, errs.ErrorInvalidInput) //nolint:wrapcheck // the consumer logs service errors as they are
}
