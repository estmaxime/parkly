package mocks

import (
	"context"
	"io"
	"time"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

type FakeUserRepo struct {
	CreateFn         func(ctx context.Context, user *entity.User) (uuid.UUID, error)
	GetByIDFn        func(ctx context.Context, userID entity.UserID) (*entity.User, error)
	GetAllFn         func(ctx context.Context, filter *dto.UserFilter, limit, offset uint64) ([]*entity.User, error)
	CountFn          func(ctx context.Context) (int64, error)
	UpdateNameFn     func(ctx context.Context, userID entity.UserID, firstName, lastName string) error
	UpdateAvatarFn   func(ctx context.Context, userID entity.UserID, photo *entity.Photo) error
	GetAvatarPhotoFn func(ctx context.Context, userID entity.UserID) (*entity.Photo, error)
	UpdatePasswordFn func(ctx context.Context, userID entity.UserID, newPassword string) error
	UpdateRoleFn     func(ctx context.Context, userID entity.UserID, role entity.UserRole) error
	UpdateStripeIDFn func(ctx context.Context, userID entity.UserID, stripeCustomerID string) error
	DeleteFn         func(ctx context.Context, userID entity.UserID) error
	GetByEmailFn     func(ctx context.Context, email string) (*entity.User, error)
}

func (f *FakeUserRepo) Create(ctx context.Context, user *entity.User) (uuid.UUID, error) {
	if f.CreateFn != nil {
		return f.CreateFn(ctx, user)
	}
	return uuid.Nil, nil
}

func (f *FakeUserRepo) GetByID(ctx context.Context, userID entity.UserID) (*entity.User, error) {
	if f.GetByIDFn != nil {
		return f.GetByIDFn(ctx, userID)
	}
	return nil, nil
}

func (f *FakeUserRepo) GetAll(ctx context.Context, filter *dto.UserFilter, limit, offset uint64) ([]*entity.User, error) {
	if f.GetAllFn != nil {
		return f.GetAllFn(ctx, filter, limit, offset)
	}
	return nil, nil
}

func (f *FakeUserRepo) Count(ctx context.Context) (int64, error) {
	if f.CountFn != nil {
		return f.CountFn(ctx)
	}
	return 0, nil
}

func (f *FakeUserRepo) UpdateName(ctx context.Context, userID entity.UserID, firstName, lastName string) error {
	if f.UpdateNameFn != nil {
		return f.UpdateNameFn(ctx, userID, firstName, lastName)
	}
	return nil
}

func (f *FakeUserRepo) UpdateAvatar(ctx context.Context, userID entity.UserID, photo *entity.Photo) error {
	if f.UpdateAvatarFn != nil {
		return f.UpdateAvatarFn(ctx, userID, photo)
	}
	return nil
}

func (f *FakeUserRepo) GetAvatarPhoto(ctx context.Context, userID entity.UserID) (*entity.Photo, error) {
	if f.GetAvatarPhotoFn != nil {
		return f.GetAvatarPhotoFn(ctx, userID)
	}
	return nil, nil
}

func (f *FakeUserRepo) UpdatePassword(ctx context.Context, userID entity.UserID, newPassword string) error {
	if f.UpdatePasswordFn != nil {
		return f.UpdatePasswordFn(ctx, userID, newPassword)
	}
	return nil
}

func (f *FakeUserRepo) UpdateRole(ctx context.Context, userID entity.UserID, role entity.UserRole) error {
	if f.UpdateRoleFn != nil {
		return f.UpdateRoleFn(ctx, userID, role)
	}
	return nil
}

func (f *FakeUserRepo) UpdateStripeID(ctx context.Context, userID entity.UserID, stripeCustomerID string) error {
	if f.UpdateStripeIDFn != nil {
		return f.UpdateStripeIDFn(ctx, userID, stripeCustomerID)
	}
	return nil
}

func (f *FakeUserRepo) Delete(ctx context.Context, userID entity.UserID) error {
	if f.DeleteFn != nil {
		return f.DeleteFn(ctx, userID)
	}
	return nil
}

func (f *FakeUserRepo) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	if f.GetByEmailFn != nil {
		return f.GetByEmailFn(ctx, email)
	}
	return nil, nil
}

type FakeUserCache struct {
	SetUserFn    func(ctx context.Context, user *entity.User) error
	GetByIDFn    func(ctx context.Context, id uuid.UUID) (*entity.User, error)
	DeleteUserFn func(ctx context.Context, id uuid.UUID) error
}

func (f *FakeUserCache) SetUser(ctx context.Context, user *entity.User) error {
	if f.SetUserFn != nil {
		return f.SetUserFn(ctx, user)
	}
	return nil
}

func (f *FakeUserCache) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	if f.GetByIDFn != nil {
		return f.GetByIDFn(ctx, id)
	}
	return nil, errCacheMiss
}

func (f *FakeUserCache) DeleteUser(ctx context.Context, id uuid.UUID) error {
	if f.DeleteUserFn != nil {
		return f.DeleteUserFn(ctx, id)
	}
	return nil
}

type FakeRefreshTokenRepo struct {
	CreateFn                      func(ctx context.Context, userID uuid.UUID, token string, deviceID string, expiresAt time.Time) error
	GetActiveSessionsByDeviceIDFn func(ctx context.Context, deviceID string) ([]entity.Session, error)
	RevokeByIDFn                  func(ctx context.Context, id uuid.UUID) error
	RevokeAllForUserFn            func(ctx context.Context, userID uuid.UUID) error
	RevokeByUserDeviceFn          func(ctx context.Context, userID uuid.UUID, deviceID string) error
}

func (f *FakeRefreshTokenRepo) Create(ctx context.Context, userID uuid.UUID, token string, deviceID string, expiresAt time.Time) error {
	if f.CreateFn != nil {
		return f.CreateFn(ctx, userID, token, deviceID, expiresAt)
	}
	return nil
}

func (f *FakeRefreshTokenRepo) GetActiveSessionsByDeviceID(ctx context.Context, deviceID string) ([]entity.Session, error) {
	if f.GetActiveSessionsByDeviceIDFn != nil {
		return f.GetActiveSessionsByDeviceIDFn(ctx, deviceID)
	}
	return nil, nil
}

func (f *FakeRefreshTokenRepo) RevokeByID(ctx context.Context, id uuid.UUID) error {
	if f.RevokeByIDFn != nil {
		return f.RevokeByIDFn(ctx, id)
	}
	return nil
}

func (f *FakeRefreshTokenRepo) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	if f.RevokeAllForUserFn != nil {
		return f.RevokeAllForUserFn(ctx, userID)
	}
	return nil
}

func (f *FakeRefreshTokenRepo) RevokeByUserDevice(ctx context.Context, userID uuid.UUID, deviceID string) error {
	if f.RevokeByUserDeviceFn != nil {
		return f.RevokeByUserDeviceFn(ctx, userID, deviceID)
	}
	return nil
}

type FakeObjectStore struct {
	GetBucketNameFn      func() string
	TestConnectionFn     func(ctx context.Context) error
	UploadFileFn         func(ctx context.Context, body io.Reader, contentType string, key string) error
	DownloadFileFn       func(ctx context.Context, key string, downloadTo string) error
	CreateUploadLinkFn   func(ctx context.Context, contentType string, key string) (string, error)
	CreateDownloadLinkFn func(ctx context.Context, key string) (string, error)
}

func (f *FakeObjectStore) GetBucketName() string {
	if f.GetBucketNameFn != nil {
		return f.GetBucketNameFn()
	}
	return ""
}

func (f *FakeObjectStore) TestConnection(ctx context.Context) error {
	if f.TestConnectionFn != nil {
		return f.TestConnectionFn(ctx)
	}
	return nil
}

func (f *FakeObjectStore) UploadFile(ctx context.Context, body io.Reader, contentType string, key string) error {
	if f.UploadFileFn != nil {
		return f.UploadFileFn(ctx, body, contentType, key)
	}
	return nil
}

func (f *FakeObjectStore) DownloadFile(ctx context.Context, key string, downloadTo string) error {
	if f.DownloadFileFn != nil {
		return f.DownloadFileFn(ctx, key, downloadTo)
	}
	return nil
}

func (f *FakeObjectStore) CreateUploadLink(ctx context.Context, contentType string, key string) (string, error) {
	if f.CreateUploadLinkFn != nil {
		return f.CreateUploadLinkFn(ctx, contentType, key)
	}
	return "", nil
}

func (f *FakeObjectStore) CreateDownloadLink(ctx context.Context, key string) (string, error) {
	if f.CreateDownloadLinkFn != nil {
		return f.CreateDownloadLinkFn(ctx, key)
	}
	return "", nil
}
