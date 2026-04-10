package dto

import (
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
	"time"
)

type Photo struct {
	ID          uuid.UUID `db:"id"`
	StorageKey  string    `db:"storage_key"`
	UploadedBy  uuid.UUID `db:"uploaded_by"`
	ContentType string    `db:"content_type"`
	CreatedAt   time.Time `db:"created_at"`
}

func (d *Photo) ScanDest() []any {
	return []any{
		&d.ID,
		&d.StorageKey,
		&d.UploadedBy,
		&d.ContentType,
		&d.CreatedAt,
	}
}

func PhotoFromEntity(p *entity.Photo) *Photo {
	return &Photo{
		ID:          p.ID,
		StorageKey:  p.StorageKey,
		UploadedBy:  uuid.UUID(p.UploadedBy),
		ContentType: p.ContentType,
		CreatedAt:   p.CreatedAt,
	}
}

func (d *Photo) ToEntity() (*entity.Photo, error) {
	photo, err := entity.NewPhoto(entity.UserID(d.UploadedBy), d.ContentType, d.StorageKey)
	if err != nil {
		return nil, err
	}
	photo.ID = d.ID
	photo.CreatedAt = d.CreatedAt
	return photo, nil
}
