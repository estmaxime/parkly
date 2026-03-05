package entities

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// Review captures user feedback and rating for a parking spot.
type Review struct {
	ID              uuid.UUID      `db:"id"`
	ParkingID       uuid.UUID      `db:"parking_id"`
	UserID          uuid.UUID      `db:"user_id"`
	Rating          int            `db:"rating"`
	ReviewText      sql.NullString `db:"review_text"`
	EasyAccess      bool           `db:"easy_access"`
	Safe            bool           `db:"safe"`
	AccurateListing bool           `db:"accurate_listing"`
	GreatHost       bool           `db:"great_host"`
	Clean           bool           `db:"clean"`
	CreatedAt       time.Time      `db:"created_at"`
	UpdatedAt       time.Time      `db:"updated_at"`
}
