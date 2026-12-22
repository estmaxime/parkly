// Package service holds the user service's use cases: sign-up, sign-in and
// sessions, the signed-in user's profile and avatar, other users' public
// profiles, and the admin user list.
package service

import (
	"context"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/logger"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/user/internal/repository/errs"
	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/service/errs"
)

// UserRepository stores users. Reads skip deleted users.
type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	// UpdateName changes the names that aren't nil and returns the updated user.
	UpdateName(ctx context.Context, id uuid.UUID, firstname, lastname *string) (*entity.User, error)
	UpdateRole(ctx context.Context, id uuid.UUID, role entity.UserRole) error
	SetAvatar(ctx context.Context, id uuid.UUID, storageKey, contentType string) error
	// Delete marks the user deleted, unlinks their sign-in providers and
	// revokes their sessions, in one transaction.
	Delete(ctx context.Context, id uuid.UUID) error
}

// UserLister lists and counts users for admins.
type UserLister interface {
	List(ctx context.Context, filter dto.UserFilter, limit, offset uint64) ([]*entity.User, error)
	Count(ctx context.Context) (int64, error)
}

// SessionRepository stores refresh-token sessions. A user has at most one
// active session per device.
type SessionRepository interface {
	// Create revokes the user's active sessions on the session's device and
	// stores the new one, in one transaction.
	Create(ctx context.Context, session *entity.Session) error
	// FindActive returns the unrevoked, unexpired session with the token hash on
	// the device, or ErrSessionNotFound.
	FindActive(ctx context.Context, tokenHash, deviceID string) (*entity.Session, error)
	// Rotate revokes the session oldID, which must still be active (otherwise
	// ErrSessionNotFound), and creates next as Create does, in one transaction.
	Rotate(ctx context.Context, oldID uuid.UUID, next *entity.Session) error
	// Revoke revokes the active session id, or returns ErrSessionNotFound.
	Revoke(ctx context.Context, id uuid.UUID) error
}

// OAuthProviderRepository links users to their accounts at sign-in providers.
type OAuthProviderRepository interface {
	// FindUserID returns the user linked to the provider account, or ErrOAuthLinkNotFound.
	FindUserID(ctx context.Context, provider, providerUserID string) (uuid.UUID, error)
	Link(ctx context.Context, userID uuid.UUID, provider, providerUserID string) error
}

// UserCache caches users by ID. GetByID returns ErrCacheMiss for a user it doesn't hold.
type UserCache interface {
	SetUser(ctx context.Context, user *entity.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
}

// AvatarStore writes avatar images to object storage and pre-signs links to
// them. *s3.S3Client from shared/storage/s3 is the implementation.
type AvatarStore interface {
	UploadFile(ctx context.Context, body io.Reader, contentType, key string) error
	// CreateUploadLink returns a pre-signed URL to PUT the object with contentType.
	CreateUploadLink(ctx context.Context, contentType, key string) (string, error)
	// CreateDownloadLink returns a pre-signed URL to GET the object.
	CreateDownloadLink(ctx context.Context, key string) (string, error)
}

// AvatarReader reads avatar images back from object storage, which
// shared/storage/s3 can't do.
type AvatarReader interface {
	// Open returns the object's content and its size (0 if unknown). The caller closes it.
	Open(ctx context.Context, key string) (io.ReadCloser, int64, error)
	Exists(ctx context.Context, key string) (bool, error)
}

// GoogleTokenVerifier checks ID tokens from Google sign-in.
type GoogleTokenVerifier interface {
	Verify(ctx context.Context, idToken string) (*dto.GoogleIdentity, error)
}

// AccessTokenSigner signs access tokens; *auth.Signer is the implementation.
type AccessTokenSigner interface {
	Sign(userID uuid.UUID, role auth.Role) (string, error)
}

// Transactor runs fn in one database transaction, which every repository and the event
// publisher use when they get the context fn gets. *postgres.DB is the implementation.
type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// EventPublisher tells the other services what happened. It must run inside a Transactor's
// transaction, so an event goes out exactly when its change is stored.
type EventPublisher interface {
	UserDeleted(ctx context.Context, event dto.UserDeleted) error
}

// Deps are what UserService runs on.
type Deps struct {
	Tx             Transactor
	Events         EventPublisher
	Users          UserRepository
	Lister         UserLister
	Sessions       SessionRepository
	OAuthProviders OAuthProviderRepository
	Cache          UserCache
	Avatars        AvatarStore
	AvatarReader   AvatarReader
	Google         GoogleTokenVerifier
	Tokens         AccessTokenSigner
	// RefreshTokenTTL is how long a refresh token can be used.
	RefreshTokenTTL time.Duration
	Logger          *zap.Logger
}

// UserService implements the user service's use cases.
type UserService struct {
	tx             Transactor
	events         EventPublisher
	users          UserRepository
	lister         UserLister
	sessions       SessionRepository
	oauthProviders OAuthProviderRepository
	cache          UserCache
	avatars        AvatarStore
	avatarReader   AvatarReader
	google         GoogleTokenVerifier
	tokens         AccessTokenSigner
	refreshTTL     time.Duration
	counters       accountCounters
	l              *zap.Logger
}

// NewUserService returns a UserService on deps.
func NewUserService(deps Deps) *UserService {
	return &UserService{
		tx:             deps.Tx,
		events:         deps.Events,
		users:          deps.Users,
		lister:         deps.Lister,
		sessions:       deps.Sessions,
		oauthProviders: deps.OAuthProviders,
		cache:          deps.Cache,
		avatars:        deps.Avatars,
		avatarReader:   deps.AvatarReader,
		google:         deps.Google,
		tokens:         deps.Tokens,
		refreshTTL:     deps.RefreshTokenTTL,
		counters:       newAccountCounters(),
		l:              deps.Logger,
	}
}

// GetUser returns the user's profile.
func (s *UserService) GetUser(ctx context.Context, id uuid.UUID) (*dto.User, error) {
	user, err := s.cachedUser(ctx, id)
	if err != nil {
		return nil, err
	}

	return dto.UserFromEntity(user), nil
}

// UpdateName changes the names update sets and returns the updated profile.
func (s *UserService) UpdateName(ctx context.Context, id uuid.UUID, update dto.NameUpdate) (*dto.User, error) {
	if update.Firstname == nil && update.Lastname == nil {
		return nil, errs.ErrValidationFailed("Send firstname, lastname or both.", errNothingToUpdate)
	}

	if isBlank(update.Firstname) || isBlank(update.Lastname) {
		return nil, errs.ErrValidationFailed("Names can't be blank.", errBlankName)
	}

	user, err := s.users.UpdateName(ctx, id, update.Firstname, update.Lastname)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	s.dropCached(ctx, id)

	return dto.UserFromEntity(user), nil
}

// UpdateRole switches the user between driver and parking owner.
func (s *UserService) UpdateRole(ctx context.Context, id uuid.UUID, role string) error {
	userRole, err := selfAssignableRole(role)
	if err != nil {
		return err
	}

	if err := s.users.UpdateRole(ctx, id, userRole); err != nil {
		return errs.MapRepoError(err)
	}

	s.dropCached(ctx, id)

	return nil
}

// DeleteUser deletes the user's account and revokes all its sessions. byAdmin is
// whether an admin does it rather than the user. The other services delete the
// user's data when they get the "user deleted" event.
func (s *UserService) DeleteUser(ctx context.Context, id uuid.UUID, byAdmin bool) error {
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		user, err := s.users.GetByID(ctx, id)
		if err != nil {
			return err //nolint:wrapcheck // mapped below
		}

		if err := s.users.Delete(ctx, id); err != nil {
			return err //nolint:wrapcheck // mapped below
		}

		return s.events.UserDeleted(ctx, dto.UserDeleted{ //nolint:wrapcheck // mapped below
			UserID:    id,
			Email:     user.Email,
			Firstname: user.Firstname,
			ByAdmin:   byAdmin,
		})
	})
	if err != nil {
		return errs.MapRepoError(err)
	}

	s.dropCached(ctx, id)

	return nil
}

// cachedUser is the cache-aside lookup of a user. Every read of a whole user
// goes through it.
func (s *UserService) cachedUser(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	cached, err := s.cache.GetByID(ctx, id)
	if err == nil {
		return cached, nil
	}

	if !errors.Is(err, repoerrs.ErrCacheMiss) {
		s.logger(ctx).Warn("read user from cache", zap.Stringer("user_id", id), zap.Error(err))
	}

	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	s.cacheUser(ctx, user)

	return user, nil
}

// cacheUser stores user in the cache. A cache failure only costs a database read later.
func (s *UserService) cacheUser(ctx context.Context, user *entity.User) {
	if err := s.cache.SetUser(ctx, user); err != nil {
		s.logger(ctx).Warn("cache user", zap.Stringer("user_id", user.ID), zap.Error(err))
	}
}

// dropCached removes the user from the cache after a write.
func (s *UserService) dropCached(ctx context.Context, id uuid.UUID) {
	if err := s.cache.DeleteUser(ctx, id); err != nil {
		s.logger(ctx).Warn("drop cached user", zap.Stringer("user_id", id), zap.Error(err))
	}
}

// logger returns the request's logger, or the service's outside a request.
func (s *UserService) logger(ctx context.Context) *zap.Logger {
	if l, ok := logger.FromCtx(ctx); ok {
		return l
	}

	return s.l
}

// isBlank reports whether name is set to only whitespace.
func isBlank(name *string) bool {
	return name != nil && strings.TrimSpace(*name) == ""
}
