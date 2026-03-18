package aggregates

import (
	"fmt"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"time"
)

type ReviewOpt func(*Review)

func ReviewWithDescription(description string) ReviewOpt {
	return func(r *Review) {
		r.Description = &description
	}
}

// Review captures user feedback and rating for a parking spot.
type Review struct {
	ID          entities.ReviewID
	ParkingID   entities.ParkingID
	UserID      entities.UserID
	Rating      int
	Description *string
	Perks       entities.ParkingPerks
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewReview(
	parkingID entities.ParkingID,
	userID entities.UserID,
	rating int,
	perks entities.ParkingPerks,
	opts ...ReviewOpt,
) (*Review, error) {
	const op = "aggregates.NewReview"
	r := &Review{
		ID:        entities.NewReviewID(),
		ParkingID: parkingID,
		UserID:    userID,
		Rating:    rating,
		Perks:     perks,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	for _, opt := range opts {
		opt(r)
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
