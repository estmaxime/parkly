package aggregates

import (
	"fmt"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"github.com/google/uuid"
)

// ParkingPhoto stores image data associated with a parking listing.
type ParkingPhoto struct {
	ID        uuid.UUID
	ParkingID entities.ParkingID
	Image     []byte
	IsCover   bool
	SortOrder int
}

func NewParkingPhoto(parkingID entities.ParkingID, image []byte, isCover bool, sortOrder int) (*ParkingPhoto, error) {
	photo := &ParkingPhoto{
		ID:        uuid.New(),
		ParkingID: parkingID,
		Image:     image,
		IsCover:   isCover,
		SortOrder: sortOrder,
	}

	if err := photo.validate(); err != nil {
		return nil, fmt.Errorf("failed to validate parking photo entity: %w", err)
	}

	return photo, nil
}

func (pph *ParkingPhoto) validate() error {
	if len(pph.Image) == 0 {
		return errs.ErrInvalidImage
	}

	if pph.SortOrder < 0 {
		return errs.ErrInvalidSortOrder
	}

	return nil
}
