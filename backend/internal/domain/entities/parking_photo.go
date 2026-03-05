package entities

import "github.com/google/uuid"

// ParkingPhoto stores image data associated with a parking listing.
type ParkingPhoto struct {
	ID        uuid.UUID `db:"id"`
	ParkingID uuid.UUID `db:"parking_id"`
	Image     []byte    `db:"image"`
	IsCover   bool      `db:"is_cover"`
	SortOrder int       `db:"sort_order"`
}
