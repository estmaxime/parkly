package dto

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
)

// ParkingPhoto is a row of parking_photos joined with its photos row.
type ParkingPhoto struct {
	ID        uuid.UUID `db:"id"`
	ParkingID uuid.UUID `db:"parking_id"`
	Photo     Photo     `db:"photo"`
	IsCover   bool      `db:"is_cover"`
	SortOrder int       `db:"sort_order"`
}

// ParkingPhotoFromEntity returns the rows of a listing's photo.
func ParkingPhotoFromEntity(p *aggregate.ParkingPhoto) *ParkingPhoto {
	return &ParkingPhoto{
		ID:        p.ID,
		ParkingID: p.ParkingID.UUID(),
		Photo:     *PhotoFromEntity(p.Photo),
		IsCover:   p.IsCover,
		SortOrder: p.SortOrder,
	}
}

// ToEntity returns the listing's photo.
func (d *ParkingPhoto) ToEntity() (*aggregate.ParkingPhoto, error) {
	photo, err := d.Photo.ToEntity()
	if err != nil {
		return nil, err
	}

	parkingPhoto, err := aggregate.NewParkingPhoto(entity.ParkingID(d.ParkingID), photo, d.IsCover, d.SortOrder)
	if err != nil {
		return nil, fmt.Errorf("parking photo %s: %w", d.ID, err)
	}

	parkingPhoto.ID = d.ID

	return parkingPhoto, nil
}

// ScanDest returns scan destinations for the parking_photos and photos columns the repository selects.
func (d *ParkingPhoto) ScanDest() []any {
	return []any{
		&d.ID, &d.ParkingID, &d.Photo.ID, &d.Photo.StorageKey, &d.Photo.ContentType, &d.Photo.CreatedAt,
		&d.IsCover, &d.SortOrder,
	}
}
