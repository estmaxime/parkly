// Package handler implements the user API, the generated
// oapi.StrictServerInterface, on top of the service layer.
package handler

import (
	"context"
	"io"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/transport/http/oapi"
)

// AuthService signs users up and in, and manages their sessions.
type AuthService interface {
	Register(ctx context.Context, in dto.Registration) (*dto.AuthResult, error)
	Login(ctx context.Context, email, password, deviceID string) (*dto.AuthResult, error)
	LoginWithGoogle(ctx context.Context, idToken, deviceID string) (*dto.AuthResult, error)
	RefreshTokens(ctx context.Context, refreshToken, deviceID string) (*dto.AuthResult, error)
	Logout(ctx context.Context, refreshToken, deviceID string) error
}

// AccountService reads and changes user accounts.
type AccountService interface {
	GetUser(ctx context.Context, id uuid.UUID) (*dto.User, error)
	UpdateName(ctx context.Context, id uuid.UUID, update dto.NameUpdate) (*dto.User, error)
	UpdateRole(ctx context.Context, id uuid.UUID, role string) error
	DeleteUser(ctx context.Context, id uuid.UUID, byAdmin bool) error
}

// AvatarService stores and serves avatar images.
type AvatarService interface {
	OpenAvatar(ctx context.Context, id uuid.UUID) (*dto.AvatarFile, error)
	UploadAvatar(ctx context.Context, id uuid.UUID, contentType string, body io.Reader) error
	AvatarUploadURL(ctx context.Context, id uuid.UUID, contentType string) (string, error)
	ConfirmAvatarUpload(ctx context.Context, id uuid.UUID, contentType string) error
	AvatarDownloadURL(ctx context.Context, id uuid.UUID) (string, error)
}

// AdminService lists, counts and deletes users for admins.
type AdminService interface {
	ListUsers(ctx context.Context, filter dto.UserFilter, limit, offset uint64) ([]*dto.User, error)
	CountUsers(ctx context.Context) (int64, error)
	DeleteUser(ctx context.Context, id uuid.UUID, byAdmin bool) error
}

// Handler serves every operation of api/openapi.yaml.
type Handler struct {
	auth     AuthService
	accounts AccountService
	avatars  AvatarService
	admin    AdminService
}

var _ oapi.StrictServerInterface = (*Handler)(nil)

// New returns a Handler backed by the given services.
func New(auth AuthService, accounts AccountService, avatars AvatarService, admin AdminService) *Handler {
	return &Handler{
		auth:     auth,
		accounts: accounts,
		avatars:  avatars,
		admin:    admin,
	}
}
