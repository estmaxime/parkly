package dtos_firebase

import (
	"parkly-backend/internal/domain/entities"

	"github.com/google/uuid"
)

type ParkingPhotoDTO struct {
	ID        string `firestore:"id"`
	ParkingID string `firestore:"parking_id"`
	Image     []byte `firestore:"image"`
	IsCover   bool   `firestore:"is_cover"`
	SortOrder int    `firestore:"sort_order"`
}

func ParkingPhotoDTOFromEntity(p *entities.ParkingPhoto) *ParkingPhotoDTO {
	return &ParkingPhotoDTO{
		ID:        p.ID.String(),
		ParkingID: p.ParkingID.String(),
		Image:     p.Image,
		IsCover:   p.IsCover,
		SortOrder: p.SortOrder,
	}
}

func (d *ParkingPhotoDTO) ToEntity() (*entities.ParkingPhoto, error) {
	id, err := uuid.Parse(d.ID)
	if err != nil {
		return nil, err
	}
	parkingID, err := uuid.Parse(d.ParkingID)
	if err != nil {
		return nil, err
	}
	return &entities.ParkingPhoto{
		ID:        id,
		ParkingID: parkingID,
		Image:     d.Image,
		IsCover:   d.IsCover,
		SortOrder: d.SortOrder,
	}, nil
}
