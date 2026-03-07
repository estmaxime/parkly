package entities

import (
	"time"

	"github.com/google/uuid"
)

// Review captures user feedback and rating for a parking spot.
type Review struct {
	ID              uuid.UUID
	ParkingID       uuid.UUID
	UserID          uuid.UUID
	Rating          int
	ReviewText      *string
	EasyAccess      bool
	Safe            bool
	AccurateListing bool
	GreatHost       bool
	Clean           bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
