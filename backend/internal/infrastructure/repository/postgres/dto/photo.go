package dto

import (
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
	"net/url"
	"time"
)

type Photo struct {
	ID          uuid.UUID `db:"id"`
	StorageKey  string    `db:"storage_key"`
	PublicURL   string    `db:"public_url"`
	UploadedBy  uuid.UUID `db:"uploaded_by"`
	ContentType string    `db:"content_type"`
	CreatedAt   time.Time `db:"created_at"`
}

func (d *Photo) ScanDest() []any {
	return []any{
		&d.ID,
		&d.StorageKey,
		&d.PublicURL,
		&d.UploadedBy,
		&d.ContentType,
		&d.CreatedAt,
	}
}

func PhotoFromEntity(p *entity.Photo) *Photo {
	return &Photo{
		ID:          p.ID,
		StorageKey:  p.StorageKey,
		PublicURL:   p.PublicURL.String(),
		UploadedBy:  uuid.UUID(p.UploadedBy),
		ContentType: p.ContentType,
		CreatedAt:   p.CreatedAt,
	}
}

func (d *Photo) ToEntity() (*entity.Photo, error) {
	publicURL, err := url.Parse(d.PublicURL)
	if err != nil {
		return nil, err
	}

	return entity.NewPhoto(entity.UserID(d.UploadedBy), *publicURL, d.ContentType, d.StorageKey)
}
