package application

import (
	"context"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/google/uuid"
)

const maxPhotosPerParking = 5

type ParkingPhotoRepository interface {
	Create(ctx context.Context, photo *aggregates.ParkingPhoto) error
	GetByID(ctx context.Context, id uuid.UUID) (*aggregates.ParkingPhoto, error)
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregates.ParkingPhoto, error)
	Update(ctx context.Context, photo *aggregates.ParkingPhoto) error
	Delete(ctx context.Context, id uuid.UUID) error
	CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error)
}

type ParkingOwnerChecker interface {
	GetParkingByID(ctx context.Context, id uuid.UUID) (*aggregates.Parking, error)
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

func (s *parkingPhotoService) AddPhoto(ctx context.Context, ownerID, parkingID uuid.UUID, image []byte) (*aggregates.ParkingPhoto, error) {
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

	photo := &aggregates.ParkingPhoto{
		ID:        uuid.New(),
		ParkingID: entities.ParkingID(parkingID),
		Image:     image,
		IsCover:   count == 0,
		SortOrder: count + 1,
	}

	if err = s.photos.Create(ctx, photo); err != nil {
		return nil, errs.MapRepoError(err)
	}
	if s.cache != nil {
		_ = s.cache.DeletePhotosByParkingID(ctx, parkingID)
	}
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
		var existing []*aggregates.ParkingPhoto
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
	if s.cache != nil {
		_ = s.cache.InvalidatePhoto(ctx, photoID, parkingID)
	}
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
	if s.cache != nil {
		_ = s.cache.InvalidatePhoto(ctx, photoID, parkingID)
	}

	if wasCover {
		remaining, _ := s.photos.GetByParkingID(ctx, parkingID)
		if len(remaining) > 0 {
			remaining[0].IsCover = true
			_ = s.photos.Update(ctx, remaining[0])
		}
	}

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
