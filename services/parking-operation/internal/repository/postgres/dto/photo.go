package dto

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
)

// Photo is a row of photos.
type Photo struct {
	ID          uuid.UUID `db:"id"`
	StorageKey  string    `db:"storage_key"`
	ContentType string    `db:"content_type"`
	CreatedAt   time.Time `db:"created_at"`
}

// PhotoFromEntity returns the row of a photo.
func PhotoFromEntity(p *entity.Photo) *Photo {
	return &Photo{
		ID:          p.ID,
		StorageKey:  p.StorageKey,
		ContentType: p.ContentType,
		CreatedAt:   p.CreatedAt,
	}
}

// ToEntity returns the photo.
func (d *Photo) ToEntity() (*entity.Photo, error) {
	photo, err := entity.NewPhoto(d.ContentType, d.StorageKey)
	if err != nil {
		return nil, fmt.Errorf("photo %s: %w", d.ID, err)
	}

	photo.ID = d.ID
	photo.CreatedAt = d.CreatedAt

	return photo, nil
}
