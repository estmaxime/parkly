package aggregate

import (
	"fmt"
	"time"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"
)

// Review captures user feedback and rating for a parking spot.
type Review struct {
	ID          entity.ReviewID
	ParkingID   entity.ParkingID
	UserID      entity.UserID
	Rating      int
	Description *string
	Perks       entity.ParkingPerks
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewReview returns a validated review of a listing by userID.
func NewReview(
	parkingID entity.ParkingID,
	userID entity.UserID,
	description *string,
	rating int,
	perks entity.ParkingPerks,
) (*Review, error) {
	const op = "aggregates.NewReview"

	r := &Review{
		ID:          entity.NewReviewID(),
		ParkingID:   parkingID,
		UserID:      userID,
		Rating:      rating,
		Perks:       perks,
		Description: description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := r.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return r, nil
}

func (r *Review) validate() error {
	if r.Rating < 1 || r.Rating > 5 {
		return errs.ErrInvalidRating
	}

	return nil
}
