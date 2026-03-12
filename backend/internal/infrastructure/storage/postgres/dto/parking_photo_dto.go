package dto

import (
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/google/uuid"
)

type ParkingPhotoDBDTO struct {
	ID        uuid.UUID `db:"id"`
	ParkingID uuid.UUID `db:"parking_id"`
	Image     []byte    `db:"image"`
	IsCover   bool      `db:"is_cover"`
	SortOrder int       `db:"sort_order"`
}

func ParkingPhotoDBDTOFromEntity(p *entities.ParkingPhoto) *ParkingPhotoDBDTO {
	return &ParkingPhotoDBDTO{
		ID:        p.ID,
		ParkingID: p.ParkingID,
		Image:     p.Image,
		IsCover:   p.IsCover,
		SortOrder: p.SortOrder,
	}
}

func (d *ParkingPhotoDBDTO) ToEntity() *entities.ParkingPhoto {
	return &entities.ParkingPhoto{
		ID:        d.ID,
		ParkingID: d.ParkingID,
		Image:     d.Image,
		IsCover:   d.IsCover,
		SortOrder: d.SortOrder,
	}
}

func (d *ParkingPhotoDBDTO) ScanDest() []any {
	return []any{
		&d.ID,
		&d.ParkingID,
		&d.Image,
		&d.IsCover,
		&d.SortOrder,
	}
}
