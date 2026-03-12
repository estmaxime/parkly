package entities

import "github.com/google/uuid"

// ParkingPhoto stores image data associated with a parking listing.
type ParkingPhoto struct {
	ID        uuid.UUID
	ParkingID uuid.UUID
	Image     []byte
	IsCover   bool
	SortOrder int
}
