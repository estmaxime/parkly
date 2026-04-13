package mocks

import (
	"context"
	"io"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/google/uuid"
)

type FakeParkingPhotoService struct {
	UploadPhotoWithFileFn func(ctx context.Context, parkingID uuid.UUID, contentType string, body io.Reader) (*aggregate.ParkingPhoto, error)
	UploadPhotoURLFn      func(ctx context.Context, parkingID uuid.UUID, contentType string) (string, uuid.UUID, error)
	ConfirmPhotoUploadFn  func(ctx context.Context, parkingID, photoID uuid.UUID, contentType string) (*aggregate.ParkingPhoto, error)
	DownloadPhotoFileFn   func(ctx context.Context, photoID uuid.UUID) (io.ReadCloser, string, error)
	DownloadPhotoURLFn    func(ctx context.Context, photoID uuid.UUID) (string, error)
	UpdatePhotoFn         func(ctx context.Context, parkingID, photoID uuid.UUID, isCover *bool, sortOrder *int) error
	DeletePhotoFn         func(ctx context.Context, parkingID, photoID uuid.UUID) error
	ReorderPhotosFn       func(ctx context.Context, parkingID uuid.UUID, photoIDs []uuid.UUID) error
	BulkUploadPhotosFn    func(ctx context.Context, parkingID uuid.UUID, inputs []appdto.PhotoUploadInput) ([]*aggregate.ParkingPhoto, error)
}

func (f *FakeParkingPhotoService) UploadPhotoWithFile(ctx context.Context, parkingID uuid.UUID, contentType string, body io.Reader) (*aggregate.ParkingPhoto, error) {
	if f.UploadPhotoWithFileFn != nil {
		return f.UploadPhotoWithFileFn(ctx, parkingID, contentType, body)
	}
	return nil, nil
}

func (f *FakeParkingPhotoService) UploadPhotoURL(ctx context.Context, parkingID uuid.UUID, contentType string) (string, uuid.UUID, error) {
	if f.UploadPhotoURLFn != nil {
		return f.UploadPhotoURLFn(ctx, parkingID, contentType)
	}
	return "", uuid.Nil, nil
}

func (f *FakeParkingPhotoService) ConfirmPhotoUpload(ctx context.Context, parkingID, photoID uuid.UUID, contentType string) (*aggregate.ParkingPhoto, error) {
	if f.ConfirmPhotoUploadFn != nil {
		return f.ConfirmPhotoUploadFn(ctx, parkingID, photoID, contentType)
	}
	return nil, nil
}

func (f *FakeParkingPhotoService) DownloadPhotoFile(ctx context.Context, photoID uuid.UUID) (io.ReadCloser, string, error) {
	if f.DownloadPhotoFileFn != nil {
		return f.DownloadPhotoFileFn(ctx, photoID)
	}
	return nil, "", nil
}

func (f *FakeParkingPhotoService) DownloadPhotoURL(ctx context.Context, photoID uuid.UUID) (string, error) {
	if f.DownloadPhotoURLFn != nil {
		return f.DownloadPhotoURLFn(ctx, photoID)
	}
	return "", nil
}

func (f *FakeParkingPhotoService) UpdatePhoto(ctx context.Context, parkingID, photoID uuid.UUID, isCover *bool, sortOrder *int) error {
	if f.UpdatePhotoFn != nil {
		return f.UpdatePhotoFn(ctx, parkingID, photoID, isCover, sortOrder)
	}
	return nil
}

func (f *FakeParkingPhotoService) DeletePhoto(ctx context.Context, parkingID, photoID uuid.UUID) error {
	if f.DeletePhotoFn != nil {
		return f.DeletePhotoFn(ctx, parkingID, photoID)
	}
	return nil
}

func (f *FakeParkingPhotoService) ReorderPhotos(ctx context.Context, parkingID uuid.UUID, photoIDs []uuid.UUID) error {
	if f.ReorderPhotosFn != nil {
		return f.ReorderPhotosFn(ctx, parkingID, photoIDs)
	}
	return nil
}

func (f *FakeParkingPhotoService) BulkUploadPhotos(ctx context.Context, parkingID uuid.UUID, inputs []appdto.PhotoUploadInput) ([]*aggregate.ParkingPhoto, error) {
	if f.BulkUploadPhotosFn != nil {
		return f.BulkUploadPhotosFn(ctx, parkingID, inputs)
	}
	return nil, nil
}
