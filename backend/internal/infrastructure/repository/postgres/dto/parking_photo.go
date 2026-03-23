package dto

import (
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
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

func ParkingPhotoDBDTOFromEntity(p *aggregates.ParkingPhoto) *ParkingPhotoDBDTO {
	return &ParkingPhotoDBDTO{
		ID:        p.ID,
		ParkingID: uuid.UUID(p.ParkingID),
		Image:     p.Image,
		IsCover:   p.IsCover,
		SortOrder: p.SortOrder,
	}
}

func (d *ParkingPhotoDBDTO) ToEntity() *aggregates.ParkingPhoto {
	return &aggregates.ParkingPhoto{
		ID:        d.ID,
		ParkingID: entities.ParkingID(d.ParkingID),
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
