package application

import (
	"context"
	"fmt"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

const maxPhotosPerParking = 5

type ParkingPhotoRepository interface {
	Create(ctx context.Context, photo *aggregate.ParkingPhoto) error
	GetByID(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error)
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error)
	Update(ctx context.Context, photo *aggregate.ParkingPhoto) error
	UpdateAll(ctx context.Context, photos []*aggregate.ParkingPhoto) error
	Delete(ctx context.Context, id uuid.UUID) error
	CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error)
}

type ParkingOwnerChecker interface {
	GetParkingByID(ctx context.Context, id uuid.UUID) (*aggregate.Parking, error)
}

type ParkingPhotoCache interface {
	DeletePhotosByParkingID(ctx context.Context, parkingID uuid.UUID) error
	InvalidatePhoto(ctx context.Context, photoID uuid.UUID, parkingID uuid.UUID) error
}

type parkingPhotoService struct {
	photos   ParkingPhotoRepository
	parkings ParkingOwnerChecker
	cache    ParkingPhotoCache
}

func NewParkingPhotoService(photos ParkingPhotoRepository, parkings ParkingOwnerChecker, cache ParkingPhotoCache) *parkingPhotoService {
	return &parkingPhotoService{photos: photos, parkings: parkings, cache: cache}
}

func (s *parkingPhotoService) AddPhoto(ctx context.Context, ownerID, parkingID uuid.UUID, image []byte) (*aggregate.ParkingPhoto, error) {
	if err := s.checkOwnership(ctx, ownerID, parkingID); err != nil {
		return nil, err
	}

	count, err := s.photos.CountByParkingID(ctx, parkingID)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	if count >= maxPhotosPerParking {
		return nil, errs.ErrMaxPhotosReached("cannot add more than 5 photos for a single parking")
	}

	photo := &aggregate.ParkingPhoto{
		ID:        uuid.New(),
		ParkingID: entity.ParkingID(parkingID),
		Image:     image,
		IsCover:   count == 0,
		SortOrder: count + 1,
	}

	if err = s.photos.Create(ctx, photo); err != nil {
		return nil, errs.MapRepoError(err)
	}
	_ = s.cache.DeletePhotosByParkingID(ctx, parkingID)
	return photo, nil
}

func (s *parkingPhotoService) UpdatePhoto(ctx context.Context, ownerID, parkingID, photoID uuid.UUID, isCover *bool, sortOrder *int) error {
	if err := s.checkOwnership(ctx, ownerID, parkingID); err != nil {
		return err
	}

	photo, err := s.photos.GetByID(ctx, photoID)
	if err != nil {
		return errs.ErrParkingPhotoNotFound("parking photo with the provided ID does not exist")
	}
	if photo.ParkingID.UUID() != parkingID {
		return errs.ErrPhotoNotBelonging("photo does not belong to the specified parking")
	}

	if isCover != nil && *isCover {
		var existing []*aggregate.ParkingPhoto
		existing, err = s.photos.GetByParkingID(ctx, parkingID)
		if err != nil {
			return errs.MapRepoError(err)
		}
		for _, p := range existing {
			if p.IsCover && p.ID != photoID {
				p.IsCover = false
				if err = s.photos.Update(ctx, p); err != nil {
					return errs.MapRepoError(err)
				}
			}
		}
		photo.IsCover = true
	}

	if sortOrder != nil {
		photo.SortOrder = *sortOrder
	}

	if err = s.photos.Update(ctx, photo); err != nil {
		return errs.MapRepoError(err)
	}
	_ = s.cache.InvalidatePhoto(ctx, photoID, parkingID)
	return nil
}

func (s *parkingPhotoService) DeletePhoto(ctx context.Context, ownerID, parkingID, photoID uuid.UUID) error {
	if err := s.checkOwnership(ctx, ownerID, parkingID); err != nil {
		return err
	}

	photo, err := s.photos.GetByID(ctx, photoID)
	if err != nil {
		return errs.ErrParkingPhotoNotFound("parking photo with the provided ID does not exist")
	}
	if photo.ParkingID.UUID() != parkingID {
		return errs.ErrPhotoNotBelonging("photo does not belong to the specified parking")
	}

	wasCover := photo.IsCover

	if err = s.photos.Delete(ctx, photoID); err != nil {
		return errs.MapRepoError(err)
	}
	_ = s.cache.InvalidatePhoto(ctx, photoID, parkingID)

	if wasCover {
		remaining, _ := s.photos.GetByParkingID(ctx, parkingID)
		if len(remaining) > 0 {
			remaining[0].IsCover = true
			_ = s.photos.Update(ctx, remaining[0])
		}
	}

	return nil
}

// ReorderPhotos atomically reorders photos for a parking listing.
// photoIDs is the desired display order; position 0 becomes the cover.
// Every ID must belong to the specified parking.
func (s *parkingPhotoService) ReorderPhotos(ctx context.Context, ownerID, parkingID uuid.UUID, photoIDs []uuid.UUID) error {
	if err := s.checkOwnership(ctx, ownerID, parkingID); err != nil {
		return err
	}

	existing, err := s.photos.GetByParkingID(ctx, parkingID)
	if err != nil {
		return errs.MapRepoError(err)
	}

	byID := make(map[uuid.UUID]*aggregate.ParkingPhoto, len(existing))
	for _, p := range existing {
		byID[p.ID] = p
	}

	if len(photoIDs) != len(existing) {
		return errs.ErrValidationFailed(fmt.Sprintf("photo_ids must contain all %d photos for this parking", len(existing)))
	}

	updated := make([]*aggregate.ParkingPhoto, 0, len(photoIDs))
	for i, id := range photoIDs {
		p, ok := byID[id]
		if !ok {
			return errs.ErrPhotoNotBelonging(fmt.Sprintf("photo %s does not belong to parking %s", id, parkingID))
		}
		p.SortOrder = i + 1
		p.IsCover = i == 0
		updated = append(updated, p)
	}

	if err = s.photos.UpdateAll(ctx, updated); err != nil {
		return errs.MapRepoError(err)
	}
	_ = s.cache.DeletePhotosByParkingID(ctx, parkingID)
	return nil
}

func (s *parkingPhotoService) checkOwnership(ctx context.Context, ownerID, parkingID uuid.UUID) error {
	p, err := s.parkings.GetParkingByID(ctx, parkingID)
	if err != nil {
		return errs.MapRepoError(err)
	}
	if p.OwnerID.UUID() != ownerID {
		return errs.ErrNotOwner("only the owner of the parking can manage its photos")
	}
	return nil
}
