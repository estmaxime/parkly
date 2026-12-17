package entity

import (
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"
	"github.com/google/uuid"
	"time"
)

type Photo struct {
	ID          uuid.UUID
	ContentType string
	StorageKey  string
	CreatedAt   time.Time
}

func NewPhoto(contentType string, storageKey string) (*Photo, error) {
	photo := &Photo{
		ID:          uuid.New(),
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
	var contentTypes = map[string]bool{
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
