// Package events turns what happened in this service into the messages of
// services/protos and saves them in the outbox, which sends them to Kafka.
package events

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/estmaxime/parkly/services/shared/outbox"

	parkingoperationv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/parking_operation/v1"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/protoconv"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
)

// Publisher saves the parking-operation service's events.
type Publisher struct {
	outbox *outbox.Store
}

var _ service.EventPublisher = (*Publisher)(nil)

// NewPublisher returns a Publisher that saves events in store.
func NewPublisher(store *outbox.Store) *Publisher {
	return &Publisher{outbox: store}
}

// ListingChanged sends what search shows of a listing. Its access rules, the entry code
// included, never leave this service in an event.
func (p *Publisher) ListingChanged(ctx context.Context, listing *aggregate.Parking, coverPhotoID *uuid.UUID) error {
	changed := &parkingoperationv1.ListingChanged{
		ParkingId:      listing.ID.String(),
		OwnerId:        listing.OwnerID.String(),
		Title:          listing.Title,
		Description:    listing.Description,
		Location:       protoconv.Location(listing.Location),
		SpotType:       spotType(listing.SpotType),
		MaxVehicleSize: vehicleSize(listing.MaxVehicleSize),
		Rate:           protoconv.Rate(listing.Rate),
		CoverPhotoId:   nil,
		CreatedAt:      timestamppb.New(listing.CreatedAt),
		UpdatedAt:      timestamppb.New(listing.UpdatedAt),
	}

	if coverPhotoID != nil {
		id := coverPhotoID.String()
		changed.CoverPhotoId = &id
	}

	return p.outbox.Add(ctx, changed.GetParkingId(), &parkingoperationv1.ListingEvent{
		Event: &parkingoperationv1.ListingEvent_ListingChanged{ListingChanged: changed},
	})
}

// ListingDeleted takes the listing out of search and makes booking-payment cancel its
// upcoming bookings.
func (p *Publisher) ListingDeleted(ctx context.Context, listing dto.DeletedListing, reason dto.DeletionReason) error {
	return p.outbox.Add(ctx, listing.ID.String(), &parkingoperationv1.ListingEvent{
		Event: &parkingoperationv1.ListingEvent_ListingDeleted{
			ListingDeleted: &parkingoperationv1.ListingDeleted{
				ParkingId: listing.ID.String(),
				OwnerId:   listing.OwnerID.String(),
				Title:     listing.Title,
				Reason:    deletionReason(reason),
			},
		},
	})
}

// ListingRatingChanged updates the rating search shows and filters by.
func (p *Publisher) ListingRatingChanged(ctx context.Context, parkingID uuid.UUID, rating *dto.Rating) error {
	return p.outbox.Add(ctx, parkingID.String(), &parkingoperationv1.ListingRatingChanged{
		ParkingId:       parkingID.String(),
		Average:         rating.Average,
		Count:           int32(rating.Count), //nolint:gosec // a listing never has two billion reviews
		EasyAccess:      rating.EasyAccess,
		Safe:            rating.Safe,
		AccurateListing: rating.AccurateListing,
		GreatHost:       rating.GreatHost,
		Clean:           rating.Clean,
	})
}

func spotType(s entity.SpotType) parkingoperationv1.SpotType {
	switch s {
	case entity.SpotTypeDriveway:
		return parkingoperationv1.SpotType_SPOT_TYPE_DRIVEWAY
	case entity.SpotTypeGarage:
		return parkingoperationv1.SpotType_SPOT_TYPE_GARAGE
	case entity.SpotTypeStreet:
		return parkingoperationv1.SpotType_SPOT_TYPE_STREET
	case entity.SpotTypeElectricVehicle:
		return parkingoperationv1.SpotType_SPOT_TYPE_ELECTRIC_VEHICLE
	default:
		return parkingoperationv1.SpotType_SPOT_TYPE_UNSPECIFIED
	}
}

func vehicleSize(v entity.VehicleSize) parkingoperationv1.VehicleSize {
	switch v {
	case entity.VehicleSizeCompact:
		return parkingoperationv1.VehicleSize_VEHICLE_SIZE_COMPACT
	case entity.VehicleSizeSUV:
		return parkingoperationv1.VehicleSize_VEHICLE_SIZE_SUV
	case entity.VehicleSizeVan:
		return parkingoperationv1.VehicleSize_VEHICLE_SIZE_VAN
	default:
		return parkingoperationv1.VehicleSize_VEHICLE_SIZE_UNSPECIFIED
	}
}

func deletionReason(r dto.DeletionReason) parkingoperationv1.ListingDeletionReason {
	switch r {
	case dto.DeletedByOwner:
		return parkingoperationv1.ListingDeletionReason_LISTING_DELETION_REASON_OWNER
	case dto.DeletedByAdmin:
		return parkingoperationv1.ListingDeletionReason_LISTING_DELETION_REASON_ADMIN
	case dto.DeletedWithAccount:
		return parkingoperationv1.ListingDeletionReason_LISTING_DELETION_REASON_ACCOUNT_DELETED
	default:
		return parkingoperationv1.ListingDeletionReason_LISTING_DELETION_REASON_UNSPECIFIED
	}
}
