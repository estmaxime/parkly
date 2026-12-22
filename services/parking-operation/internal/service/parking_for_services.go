package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
)

// GetListingForService returns a listing for another service, entry code
// included: that service decides who sees it. It must never ask booking-payment
// anything, because booking-payment is the one calling and the two would wait for
// each other.
func (s *ParkingService) GetListingForService(ctx context.Context, parkingID uuid.UUID) (*aggregate.Parking, error) {
	p, err := s.cachedParking(ctx, parkingID)
	if err != nil {
		return nil, err
	}

	return p.Parking, nil
}
