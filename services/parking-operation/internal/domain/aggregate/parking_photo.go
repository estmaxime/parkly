package aggregate

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"
)

// ParkingPhoto stores image data associated with a parking listing.
type ParkingPhoto struct {
	ID        uuid.UUID
	ParkingID entity.ParkingID
	Photo     *entity.Photo
	SortOrder int
	IsCover   bool
}

// NewParkingPhoto returns a photo of a listing at sortOrder.
func NewParkingPhoto(parkingID entity.ParkingID, photo *entity.Photo, isCover bool, sortOrder int) (*ParkingPhoto, error) {
	parkingPhoto := &ParkingPhoto{
		ID:        uuid.Must(uuid.NewV7()),
		ParkingID: parkingID,
		IsCover:   isCover,
		SortOrder: sortOrder,
		Photo:     photo,
	}

	if err := parkingPhoto.validate(); err != nil {
		return nil, fmt.Errorf("failed to validate parking photo entity: %w", err)
	}

	return parkingPhoto, nil
}

func (pph *ParkingPhoto) validate() error {
	if pph.Photo == nil {
		return errs.ErrInvalidImage
	}

	if pph.SortOrder < 0 {
		return errs.ErrInvalidSortOrder
	}

	return nil
}
