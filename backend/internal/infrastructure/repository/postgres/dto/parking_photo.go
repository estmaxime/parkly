package dto

import (
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

type ParkingPhoto struct {
	ID        uuid.UUID `db:"id"`
	ParkingID uuid.UUID `db:"parking_id"`
	Photo     Photo     `db:"photo"`
	IsCover   bool      `db:"is_cover"`
	SortOrder int       `db:"sort_order"`
}

func ParkingPhotoFromEntity(p *aggregate.ParkingPhoto) *ParkingPhoto {
	return &ParkingPhoto{
		ID:        p.ID,
		ParkingID: p.ParkingID.UUID(),
		Photo:     *PhotoFromEntity(p.Photo),
		IsCover:   p.IsCover,
		SortOrder: p.SortOrder,
	}
}

func (d *ParkingPhoto) ToEntity() (*aggregate.ParkingPhoto, error) {
	photoEntity, err := d.Photo.ToEntity()
	if err != nil {
		return nil, err
	}

	parkingPhoto, err := aggregate.NewParkingPhoto(entity.ParkingID(d.ParkingID), photoEntity, d.IsCover, d.SortOrder)
	if err != nil {
		return nil, err
	}

	parkingPhoto.ID = d.ID
	return parkingPhoto, nil
}

// ScanPartialDest scans only parking_photos columns (photo metadata fetched separately).
func (d *ParkingPhoto) ScanPartialDest() []any {
	return []any{
		&d.ID,
		&d.ParkingID,
		&d.Photo.ID,
		&d.IsCover,
		&d.SortOrder,
	}
}

// ScanDest scans the full JOIN result: parking_photos + photos columns.
func (d *ParkingPhoto) ScanDest() []any {
	return []any{
		&d.ID,
		&d.ParkingID,
		&d.Photo.ID,
		&d.Photo.StorageKey,
		&d.Photo.ContentType,
		&d.Photo.CreatedAt,
		&d.IsCover,
		&d.SortOrder,
	}
}
