package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
)

// ActiveBookingRepository answers questions about active bookings.
type ActiveBookingRepository interface {
	// HasActiveBooking reports whether the user has an active booking at the listing.
	HasActiveBooking(ctx context.Context, userID entity.UserID, parkingID entity.ParkingID) (bool, error)
	// GetBookedParkingIDsInRange returns the listings with an active booking that overlaps [start, end).
	GetBookedParkingIDsInRange(ctx context.Context, start, end time.Time) ([]uuid.UUID, error)
}

// ActiveBookingService answers other services' questions about active bookings.
type ActiveBookingService struct {
	repo ActiveBookingRepository
}

// NewActiveBookingService returns an ActiveBookingService.
func NewActiveBookingService(repo ActiveBookingRepository) *ActiveBookingService {
	return &ActiveBookingService{repo: repo}
}

// HasActiveBooking reports whether the user has an active booking at the
// listing, whenever it takes place. parking-operation shows the entry code only
// to those drivers.
func (s *ActiveBookingService) HasActiveBooking(ctx context.Context, userID, parkingID uuid.UUID) (bool, error) {
	active, err := s.repo.HasActiveBooking(ctx, entity.UserID(userID), entity.ParkingID(parkingID))
	if err != nil {
		return false, errs.MapRepoError(err)
	}

	return active, nil
}

// BookedParkingIDs returns the listings with an active booking that overlaps
// [start, end), or, when the two are equal, that covers that moment.
// find-parking leaves them out of a search.
func (s *ActiveBookingService) BookedParkingIDs(ctx context.Context, start, end time.Time) ([]uuid.UUID, error) {
	// An empty range overlaps nothing, so a moment becomes the shortest range
	// Postgres can tell from it.
	if end.Equal(start) {
		end = start.Add(time.Microsecond)
	}

	ids, err := s.repo.GetBookedParkingIDsInRange(ctx, start, end)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	return ids, nil
}
