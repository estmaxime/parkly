package dto

import "github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"

// CreateReviewInput is a new review of a listing.
type CreateReviewInput struct {
	Rating int
	Text   *string
	Perks  entity.ParkingPerks
}
