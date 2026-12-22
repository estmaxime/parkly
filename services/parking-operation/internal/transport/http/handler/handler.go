// Package handler implements the parking-operation API, the generated
// oapi.StrictServerInterface, on top of the service layer.
package handler

import (
	"context"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/http/oapi"
)

// ListingService manages listings. It checks ownership itself.
type ListingService interface {
	CreateListing(ctx context.Context, ownerID uuid.UUID, in dto.CreateListingInput) (*dto.Parking, error)
	// GetParking returns a listing; caller is nil for an anonymous request.
	GetParking(ctx context.Context, parkingID uuid.UUID, caller *service.Caller) (*dto.Parking, error)
	ListOwnerParkings(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*dto.Parking, error)
	CountParkings(ctx context.Context) (int64, error)
	UpdateParking(
		ctx context.Context, caller service.Caller, parkingID uuid.UUID, in dto.UpdateListingInput,
	) (*dto.Parking, error)
	DeleteParking(ctx context.Context, caller service.Caller, parkingID uuid.UUID) error
}

// PhotoService manages listings' photos. It checks ownership itself.
type PhotoService interface {
	BulkUploadPhotos(
		ctx context.Context, caller service.Caller, parkingID uuid.UUID, inputs []dto.PhotoUploadInput,
	) ([]*aggregate.ParkingPhoto, error)
	UploadPhotoURL(ctx context.Context, caller service.Caller, parkingID uuid.UUID, contentType string) (string, uuid.UUID, error)
	ConfirmPhotoUpload(
		ctx context.Context, caller service.Caller, parkingID, photoID uuid.UUID, contentType string,
	) (*aggregate.ParkingPhoto, error)
	DownloadPhotoFile(ctx context.Context, parkingID, photoID uuid.UUID) (*dto.PhotoFile, error)
	DownloadPhotoURL(ctx context.Context, parkingID, photoID uuid.UUID) (string, error)
	UpdatePhoto(ctx context.Context, caller service.Caller, parkingID, photoID uuid.UUID, isCover *bool, sortOrder *int) error
	DeletePhoto(ctx context.Context, caller service.Caller, parkingID, photoID uuid.UUID) error
	ReorderPhotos(ctx context.Context, caller service.Caller, parkingID uuid.UUID, photoIDs []uuid.UUID) error
}

// ReviewService manages reviews. It checks who may delete one itself.
type ReviewService interface {
	CreateReview(ctx context.Context, userID, parkingID uuid.UUID, in dto.CreateReviewInput) (*aggregate.Review, error)
	GetReview(ctx context.Context, id uuid.UUID) (*aggregate.Review, error)
	ListParkingReviews(ctx context.Context, parkingID uuid.UUID, limit, offset uint64) ([]*aggregate.Review, error)
	DeleteReview(ctx context.Context, caller service.Caller, id uuid.UUID) error
}

// Handler serves every operation of api/openapi.yaml.
type Handler struct {
	listings ListingService
	photos   PhotoService
	reviews  ReviewService
}

var _ oapi.StrictServerInterface = (*Handler)(nil)

// New returns a Handler backed by the three services.
func New(listings ListingService, photos PhotoService, reviews ReviewService) *Handler {
	return &Handler{listings: listings, photos: photos, reviews: reviews}
}
