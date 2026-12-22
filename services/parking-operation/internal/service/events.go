package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
)

// Transactor runs fn in one database transaction, which every repository and the event
// publisher use when they get the context fn gets. *postgres.DB is the implementation.
type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// EventPublisher tells the other services what happened. It must run inside a Transactor's
// transaction, so an event goes out exactly when its change is stored.
type EventPublisher interface {
	// ListingChanged sends the whole listing, which find-parking puts in its search index.
	// coverPhotoID is nil while the listing has no photos.
	ListingChanged(ctx context.Context, listing *aggregate.Parking, coverPhotoID *uuid.UUID) error
	ListingDeleted(ctx context.Context, listing dto.DeletedListing, reason dto.DeletionReason) error
	ListingRatingChanged(ctx context.Context, parkingID uuid.UUID, rating *dto.Rating) error
}

// listingPublisher publishes a listing after something in it changed, its photos included.
type listingPublisher struct {
	parkings ParkingReader
	photos   ParkingPhotoLister
	events   EventPublisher
}

// changed publishes the listing as the transaction in ctx sees it. Call it after the write:
// the write locks the listing's row, so what is read here is the latest, and the events of
// one listing are saved in the order of its changes.
func (p listingPublisher) changed(ctx context.Context, parkingID uuid.UUID) error {
	listing, err := p.parkings.GetParkingByID(ctx, parkingID)
	if err != nil {
		return err //nolint:wrapcheck // the caller maps repository errors
	}

	photos, err := p.photos.GetByParkingID(ctx, parkingID)
	if err != nil {
		return err //nolint:wrapcheck // the caller maps repository errors
	}

	var coverPhotoID *uuid.UUID

	for _, photo := range photos {
		if photo.IsCover {
			coverPhotoID = &photo.ID
		}
	}

	return p.events.ListingChanged(ctx, listing.Parking, coverPhotoID) //nolint:wrapcheck // the caller maps it
}
