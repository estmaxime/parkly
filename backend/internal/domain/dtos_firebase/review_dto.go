package dtos_firebase

import (
	"time"

	"parkly-backend/internal/domain/entities"

	"github.com/google/uuid"
)

type ReviewDTO struct {
	ID              string    `firestore:"id"`
	ParkingID       string    `firestore:"parking_id"`
	UserID          string    `firestore:"user_id"`
	Rating          int       `firestore:"rating"`
	ReviewText      *string   `firestore:"review_text"`
	EasyAccess      bool      `firestore:"easy_access"`
	Safe            bool      `firestore:"safe"`
	AccurateListing bool      `firestore:"accurate_listing"`
	GreatHost       bool      `firestore:"great_host"`
	Clean           bool      `firestore:"clean"`
	CreatedAt       time.Time `firestore:"created_at"`
	UpdatedAt       time.Time `firestore:"updated_at"`
}

func ReviewDTOFromEntity(r *entities.Review) *ReviewDTO {
	return &ReviewDTO{
		ID:              r.ID.String(),
		ParkingID:       r.ParkingID.String(),
		UserID:          r.UserID.String(),
		Rating:          r.Rating,
		ReviewText:      nullStringToPtr(r.ReviewText),
		EasyAccess:      r.EasyAccess,
		Safe:            r.Safe,
		AccurateListing: r.AccurateListing,
		GreatHost:       r.GreatHost,
		Clean:           r.Clean,
		CreatedAt:       r.CreatedAt,
		UpdatedAt:       r.UpdatedAt,
	}
}

func (d *ReviewDTO) ToEntity() (*entities.Review, error) {
	id, err := uuid.Parse(d.ID)
	if err != nil {
		return nil, err
	}
	parkingID, err := uuid.Parse(d.ParkingID)
	if err != nil {
		return nil, err
	}
	userID, err := uuid.Parse(d.UserID)
	if err != nil {
		return nil, err
	}
	return &entities.Review{
		ID:              id,
		ParkingID:       parkingID,
		UserID:          userID,
		Rating:          d.Rating,
		ReviewText:      ptrToNullString(d.ReviewText),
		EasyAccess:      d.EasyAccess,
		Safe:            d.Safe,
		AccurateListing: d.AccurateListing,
		GreatHost:       d.GreatHost,
		Clean:           d.Clean,
		CreatedAt:       d.CreatedAt,
		UpdatedAt:       d.UpdatedAt,
	}, nil
}
