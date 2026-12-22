package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	repoerrs "github.com/estmaxime/parkly/services/find-parking/internal/repository/errs"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/dto"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/errs"
)

// IndexRepository writes the index search reads. Every write replaces what was there, so
// doing one twice changes nothing.
type IndexRepository interface {
	// SaveListing adds the listing or replaces its fields. It never brings a deleted one back.
	SaveListing(ctx context.Context, listing dto.Listing) error
	// DeleteListing takes the listing out of search for good. An unknown one is ignored.
	DeleteListing(ctx context.Context, id uuid.UUID) error
	SaveRating(ctx context.Context, parkingID uuid.UUID, rating dto.Rating) error
	SaveBookingCount(ctx context.Context, parkingID uuid.UUID, total int) error
}

// IndexService keeps the search index up to date with the services that own the data.
//
// It applies every change as it comes. A listing's changes arrive in the order they happened,
// so the last one applied is the latest.
type IndexService struct {
	repo IndexRepository
}

// NewIndexService returns an IndexService.
func NewIndexService(repo IndexRepository) *IndexService {
	return &IndexService{repo: repo}
}

// SaveListing puts a new or changed listing in the index.
func (s *IndexService) SaveListing(ctx context.Context, listing dto.Listing) error {
	return indexError("save the listing", s.repo.SaveListing(ctx, listing))
}

// DeleteListing takes a deleted listing out of search.
func (s *IndexService) DeleteListing(ctx context.Context, id uuid.UUID) error {
	return indexError("delete the listing", s.repo.DeleteListing(ctx, id))
}

// SaveRating stores a listing's rating. The listing itself may not have arrived yet.
func (s *IndexService) SaveRating(ctx context.Context, parkingID uuid.UUID, rating dto.Rating) error {
	return indexError("save the rating", s.repo.SaveRating(ctx, parkingID, rating))
}

// SaveBookingCount stores how many bookings a listing has had. The listing itself may not
// have arrived yet.
func (s *IndexService) SaveBookingCount(ctx context.Context, parkingID uuid.UUID, total int) error {
	return indexError("save the booking count", s.repo.SaveBookingCount(ctx, parkingID, total))
}

// indexError turns a repository error into an AppError. ErrorInvalidInput means the index
// refuses the values, so trying again is pointless.
func indexError(msg string, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, repoerrs.ErrInvalidInput):
		return errs.ErrInvalidInput(msg, err)
	default:
		return errs.ErrInternal(msg, err)
	}
}
