package entity

import (
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"
)

// Photo is an image in object storage.
type Photo struct {
	ID          uuid.UUID
	ContentType string
	StorageKey  string
	CreatedAt   time.Time
}

// NewPhoto returns a photo stored at storageKey, with a new id.
func NewPhoto(contentType, storageKey string) (*Photo, error) {
	photo := &Photo{
		ID:          uuid.Must(uuid.NewV7()),
		StorageKey:  storageKey,
		ContentType: contentType,
		CreatedAt:   time.Now(),
	}

	if err := photo.validate(); err != nil {
		return nil, err
	}

	return photo, nil
}

func (p *Photo) validate() error {
	contentTypes := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/gif":  true,
		"image/jpg":  true,
		"image/webp": true,
	}

	if !contentTypes[p.ContentType] {
		return errs.ErrUnsupportedContentType
	}

	if p.ContentType == "" {
		return errs.ErrInvalidContentType
	}

	if p.StorageKey == "" {
		return errs.ErrInvalidStorageKey
	}

	return nil
}
