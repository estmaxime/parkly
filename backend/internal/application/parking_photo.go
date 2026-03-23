package application

import (
	"context"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/google/uuid"
)

// TODO: add more explainable messages for errors

type ParkingPhotoRepository interface {
	Create(ctx context.Context, photo *aggregates.ParkingPhoto) error
	GetByID(ctx context.Context, id uuid.UUID) (*aggregates.ParkingPhoto, error)
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregates.ParkingPhoto, error)
	Update(ctx context.Context, photo *aggregates.ParkingPhoto) error
	Delete(ctx context.Context, id uuid.UUID) error
	CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error)
}

type ParkingOwnerChecker interface {
	GetByID(ctx context.Context, id uuid.UUID) (*aggregates.Parking, error)
}

type ParkingPhotoService struct {
	photos   ParkingPhotoRepository
	parkings ParkingOwnerChecker
}

// TODO: maybe move to config
const maxPhotosPerParking = 5

func NewParkingPhotoService(photos ParkingPhotoRepository, parkings ParkingOwnerChecker) *ParkingPhotoService {
	return &ParkingPhotoService{photos: photos, parkings: parkings}
}

func (s *ParkingPhotoService) AddPhoto(ctx context.Context, ownerID, parkingID uuid.UUID, image []byte) (*aggregates.ParkingPhoto, error) {
	if err := s.checkOwnership(ctx, ownerID, parkingID); err != nil {
		return nil, err
	}

	count, err := s.photos.CountByParkingID(ctx, parkingID)
	if err != nil {
		return nil, err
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

	if err := s.photos.Create(ctx, photo); err != nil {
		return nil, err
	}
	return photo, nil
}

// TODO: many photos returning instead of one
func (s *ParkingPhotoService) UpdatePhoto(ctx context.Context, ownerID, parkingID, photoID uuid.UUID, isCover *bool, sortOrder *int) error {
	if err := s.checkOwnership(ctx, ownerID, parkingID); err != nil {
		return err
	}

	photo, err := s.photos.GetByID(ctx, photoID)
	if err != nil {
		return errs.ErrParkingPhotoNotFound("parking photo with the provided ID does not exist")
	}
	if uuid.UUID(photo.ParkingID) != parkingID {
		return errs.ErrPhotoNotBelonging("photo does not belong to the specified parking")
	}

	if isCover != nil && *isCover {
		var existing []*aggregates.ParkingPhoto
		existing, err = s.photos.GetByParkingID(ctx, parkingID)
		if err != nil {
			return err
		}
		for _, p := range existing {
			if p.IsCover && p.ID != photoID {
				p.IsCover = false
				if err = s.photos.Update(ctx, p); err != nil {
					return err
				}
			}
		}
		photo.IsCover = true
	}

	if sortOrder != nil {
		photo.SortOrder = *sortOrder
	}

	return s.photos.Update(ctx, photo)
}

func (s *ParkingPhotoService) DeletePhoto(ctx context.Context, ownerID, parkingID, photoID uuid.UUID) error {
	if err := s.checkOwnership(ctx, ownerID, parkingID); err != nil {
		return err
	}

	photo, err := s.photos.GetByID(ctx, photoID)
	if err != nil {
		return errs.ErrParkingPhotoNotFound("parking photo with the provided ID does not exist")
	}
	if uuid.UUID(photo.ParkingID) != parkingID {
		return errs.ErrPhotoNotBelonging("photo does not belong to the specified parking")
	}

	wasCover := photo.IsCover

	if err = s.photos.Delete(ctx, photoID); err != nil {
		return err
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

func (s *ParkingPhotoService) checkOwnership(ctx context.Context, ownerID, parkingID uuid.UUID) error {
	p, err := s.parkings.GetByID(ctx, parkingID)
	if err != nil {
		return err
	}
	if uuid.UUID(p.OwnerID) != ownerID {
		return errs.ErrNotOwner("only the owner of the parking can manage its photos")
	}
	return nil
}
