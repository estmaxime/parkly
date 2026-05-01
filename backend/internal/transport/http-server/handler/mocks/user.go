package mocks

import (
	"context"
	"io"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/google/uuid"
)

type FakeUserService struct {
	RegisterFn               func(ctx context.Context, firstname, lastname, password, email, role, deviceID string) (*appdto.AuthResult, error)
	LoginFn                  func(ctx context.Context, email, password, deviceID string) (*appdto.AuthResult, error)
	LoginOrCreateOAuthUserFn func(ctx context.Context, provider, providerUserID, email, firstname, lastname, deviceID string) (*appdto.AuthResult, error)
	RefreshTokensFn          func(ctx context.Context, refreshToken, deviceID string) (*appdto.AuthResult, error)
	LogoutFn                 func(ctx context.Context, refreshToken, deviceID string) error
	DeleteUserFn             func(ctx context.Context, id uuid.UUID) error
	GetUserByIDFn            func(ctx context.Context, id uuid.UUID) (*appdto.User, error)
	GetUsersFn               func(ctx context.Context, filter *appdto.UserFilter, limit, offset uint64) ([]*appdto.User, error)
	CountUsersFn             func(ctx context.Context) (int64, error)
	UpdateNameFn             func(ctx context.Context, id uuid.UUID, firstname, lastname string) error
	UploadWithFileFn         func(ctx context.Context, id uuid.UUID, contentType string, body io.Reader) error
	UploadURLFn              func(ctx context.Context, id uuid.UUID, contentType string) (string, error)
	ConfirmAvatarUploadFn    func(ctx context.Context, id uuid.UUID, contentType string) error
	DownloadAvatarURLFn      func(ctx context.Context, id uuid.UUID) (string, error)
	DownloadAvatarFileFn     func(ctx context.Context, id uuid.UUID) (io.ReadCloser, string, error)
	UpdateRoleFn             func(ctx context.Context, id uuid.UUID, role string) error
}

func (f *FakeUserService) Register(ctx context.Context, firstname, lastname, password, email, role, deviceID string) (*appdto.AuthResult, error) {
	if f.RegisterFn != nil {
		return f.RegisterFn(ctx, firstname, lastname, password, email, role, deviceID)
	}
	return nil, nil
}

func (f *FakeUserService) Login(ctx context.Context, email, password, deviceID string) (*appdto.AuthResult, error) {
	if f.LoginFn != nil {
		return f.LoginFn(ctx, email, password, deviceID)
	}
	return nil, nil
}

func (f *FakeUserService) LoginOrCreateOAuthUser(ctx context.Context, provider, providerUserID, email, firstname, lastname, deviceID string) (*appdto.AuthResult, error) {
	if f.LoginOrCreateOAuthUserFn != nil {
		return f.LoginOrCreateOAuthUserFn(ctx, provider, providerUserID, email, firstname, lastname, deviceID)
	}
	return nil, nil
}

func (f *FakeUserService) RefreshTokens(ctx context.Context, refreshToken, deviceID string) (*appdto.AuthResult, error) {
	if f.RefreshTokensFn != nil {
		return f.RefreshTokensFn(ctx, refreshToken, deviceID)
	}
	return nil, nil
}

func (f *FakeUserService) Logout(ctx context.Context, refreshToken, deviceID string) error {
	if f.LogoutFn != nil {
		return f.LogoutFn(ctx, refreshToken, deviceID)
	}
	return nil
}

func (f *FakeUserService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	if f.DeleteUserFn != nil {
		return f.DeleteUserFn(ctx, id)
	}
	return nil
}

func (f *FakeUserService) GetUserByID(ctx context.Context, id uuid.UUID) (*appdto.User, error) {
	if f.GetUserByIDFn != nil {
		return f.GetUserByIDFn(ctx, id)
	}
	return nil, nil
}

func (f *FakeUserService) GetUsers(ctx context.Context, filter *appdto.UserFilter, limit, offset uint64) ([]*appdto.User, error) {
	if f.GetUsersFn != nil {
		return f.GetUsersFn(ctx, filter, limit, offset)
	}
	return nil, nil
}

func (f *FakeUserService) CountUsers(ctx context.Context) (int64, error) {
	if f.CountUsersFn != nil {
		return f.CountUsersFn(ctx)
	}
	return 0, nil
}

func (f *FakeUserService) UpdateName(ctx context.Context, id uuid.UUID, firstname, lastname string) error {
	if f.UpdateNameFn != nil {
		return f.UpdateNameFn(ctx, id, firstname, lastname)
	}
	return nil
}

func (f *FakeUserService) UploadWithFile(ctx context.Context, id uuid.UUID, contentType string, body io.Reader) error {
	if f.UploadWithFileFn != nil {
		return f.UploadWithFileFn(ctx, id, contentType, body)
	}
	return nil
}

func (f *FakeUserService) UploadURL(ctx context.Context, id uuid.UUID, contentType string) (string, error) {
	if f.UploadURLFn != nil {
		return f.UploadURLFn(ctx, id, contentType)
	}
	return "", nil
}

func (f *FakeUserService) ConfirmAvatarUpload(ctx context.Context, id uuid.UUID, contentType string) error {
	if f.ConfirmAvatarUploadFn != nil {
		return f.ConfirmAvatarUploadFn(ctx, id, contentType)
	}
	return nil
}

func (f *FakeUserService) DownloadAvatarURL(ctx context.Context, id uuid.UUID) (string, error) {
	if f.DownloadAvatarURLFn != nil {
		return f.DownloadAvatarURLFn(ctx, id)
	}
	return "", nil
}

func (f *FakeUserService) DownloadAvatarFile(ctx context.Context, id uuid.UUID) (io.ReadCloser, string, error) {
	if f.DownloadAvatarFileFn != nil {
		return f.DownloadAvatarFileFn(ctx, id)
	}
	return nil, "", nil
}

func (f *FakeUserService) UpdateRole(ctx context.Context, id uuid.UUID, role string) error {
	if f.UpdateRoleFn != nil {
		return f.UpdateRoleFn(ctx, id, role)
	}
	return nil
}
