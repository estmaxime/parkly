package mocks

import (
	"context"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/google/uuid"
)

type FakeParkingPhotoRepo struct {
	AddFn              func(ctx context.Context, photo *aggregate.ParkingPhoto) error
	BulkAddFn          func(ctx context.Context, photos []*aggregate.ParkingPhoto) error
	GetByIDFn          func(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error)
	GetByParkingIDFn   func(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error)
	UpdateFn           func(ctx context.Context, photo *aggregate.ParkingPhoto) error
	UpdateAllFn        func(ctx context.Context, photos []*aggregate.ParkingPhoto) error
	DeleteFn           func(ctx context.Context, id uuid.UUID) error
	CountByParkingIDFn func(ctx context.Context, parkingID uuid.UUID) (int, error)
}

func (f *FakeParkingPhotoRepo) Add(ctx context.Context, photo *aggregate.ParkingPhoto) error {
	if f.AddFn != nil {
		return f.AddFn(ctx, photo)
	}
	return nil
}

func (f *FakeParkingPhotoRepo) BulkAdd(ctx context.Context, photos []*aggregate.ParkingPhoto) error {
	if f.BulkAddFn != nil {
		return f.BulkAddFn(ctx, photos)
	}
	return nil
}

func (f *FakeParkingPhotoRepo) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error) {
	if f.GetByIDFn != nil {
		return f.GetByIDFn(ctx, id)
	}
	return nil, nil
}

func (f *FakeParkingPhotoRepo) GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error) {
	if f.GetByParkingIDFn != nil {
		return f.GetByParkingIDFn(ctx, parkingID)
	}
	return nil, nil
}

func (f *FakeParkingPhotoRepo) Update(ctx context.Context, photo *aggregate.ParkingPhoto) error {
	if f.UpdateFn != nil {
		return f.UpdateFn(ctx, photo)
	}
	return nil
}

func (f *FakeParkingPhotoRepo) UpdateAll(ctx context.Context, photos []*aggregate.ParkingPhoto) error {
	if f.UpdateAllFn != nil {
		return f.UpdateAllFn(ctx, photos)
	}
	return nil
}

func (f *FakeParkingPhotoRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if f.DeleteFn != nil {
		return f.DeleteFn(ctx, id)
	}
	return nil
}

func (f *FakeParkingPhotoRepo) CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error) {
	if f.CountByParkingIDFn != nil {
		return f.CountByParkingIDFn(ctx, parkingID)
	}
	return 0, nil
}

type FakeParkingPhotoCache struct {
	SetPhotoFn                func(ctx context.Context, photo *aggregate.ParkingPhoto) error
	GetPhotoByIDFn            func(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error)
	DeletePhotoFn             func(ctx context.Context, id uuid.UUID) error
	SetPhotosByParkingIDFn    func(ctx context.Context, parkingID uuid.UUID, photos []*aggregate.ParkingPhoto) error
	GetPhotosByParkingIDFn    func(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error)
	DeletePhotosByParkingIDFn func(ctx context.Context, parkingID uuid.UUID) error
	InvalidatePhotoFn         func(ctx context.Context, photoID uuid.UUID, parkingID uuid.UUID) error
}

func (f *FakeParkingPhotoCache) SetPhoto(ctx context.Context, photo *aggregate.ParkingPhoto) error {
	if f.SetPhotoFn != nil {
		return f.SetPhotoFn(ctx, photo)
	}
	return nil
}

func (f *FakeParkingPhotoCache) GetPhotoByID(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error) {
	if f.GetPhotoByIDFn != nil {
		return f.GetPhotoByIDFn(ctx, id)
	}
	return nil, errCacheMiss
}

func (f *FakeParkingPhotoCache) DeletePhoto(ctx context.Context, id uuid.UUID) error {
	if f.DeletePhotoFn != nil {
		return f.DeletePhotoFn(ctx, id)
	}
	return nil
}

func (f *FakeParkingPhotoCache) SetPhotosByParkingID(ctx context.Context, parkingID uuid.UUID, photos []*aggregate.ParkingPhoto) error {
	if f.SetPhotosByParkingIDFn != nil {
		return f.SetPhotosByParkingIDFn(ctx, parkingID, photos)
	}
	return nil
}

func (f *FakeParkingPhotoCache) GetPhotosByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error) {
	if f.GetPhotosByParkingIDFn != nil {
		return f.GetPhotosByParkingIDFn(ctx, parkingID)
	}
	return nil, errCacheMiss
}

func (f *FakeParkingPhotoCache) DeletePhotosByParkingID(ctx context.Context, parkingID uuid.UUID) error {
	if f.DeletePhotosByParkingIDFn != nil {
		return f.DeletePhotosByParkingIDFn(ctx, parkingID)
	}
	return nil
}

func (f *FakeParkingPhotoCache) InvalidatePhoto(ctx context.Context, photoID uuid.UUID, parkingID uuid.UUID) error {
	if f.InvalidatePhotoFn != nil {
		return f.InvalidatePhotoFn(ctx, photoID, parkingID)
	}
	return nil
}
