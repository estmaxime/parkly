package application_test

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/PureTeamLead/parkly/internal/application"
	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/application/mocks"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/PureTeamLead/parkly/pkg/hasher"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const strongPassword = "V3ry$trongPass123!"

func newUserService(
	repo *mocks.FakeUserRepo,
	refreshRepo *mocks.FakeRefreshTokenRepo,
	oauthRepo *mocks.FakeOAuthProviderRepo,
	cache *mocks.FakeUserCache,
	objectStore *mocks.FakeObjectStore,
) *application.UserService {
	return application.NewUserService(
		repo,
		refreshRepo,
		oauthRepo,
		cache,
		objectStore,
		"test-signing-key",
		time.Hour,
		24*time.Hour,
	)
}

func mustHashPassword(t *testing.T, password string) string {
	t.Helper()
	hashed, err := hasher.HashStr(password)
	require.NoError(t, err)
	return hashed
}

func validUserEntity(t *testing.T, role entity.UserRole) *entity.User {
	t.Helper()
	user, err := entity.NewUser("John", "Doe", mustHashPassword(t, strongPassword), "john@example.com", role)
	require.NoError(t, err)
	return user
}

func validOAuthUserEntity(t *testing.T, role entity.UserRole) *entity.User {
	t.Helper()
	user, err := entity.NewOAuthUser("John", "Doe", "john@example.com", role)
	require.NoError(t, err)
	return user
}

func TestUserService_Register(t *testing.T) {
	t.Parallel()

	t.Run("success creates user caches it and issues tokens", func(t *testing.T) {
		t.Parallel()

		userID := uuid.New()
		createdUser := validUserEntity(t, entity.OwnerRole)
		createdUser.ID = entity.UserID(userID)

		var storedUser *entity.User
		cacheSet := false
		refreshTokenCreated := false

		repo := &mocks.FakeUserRepo{
			CreateFn: func(_ context.Context, user *entity.User) (uuid.UUID, error) {
				storedUser = user
				return userID, nil
			},
			GetByIDFn: func(_ context.Context, id entity.UserID) (*entity.User, error) {
				assert.Equal(t, userID, id.UUID())
				return createdUser, nil
			},
		}
		cache := &mocks.FakeUserCache{
			SetUserFn: func(_ context.Context, user *entity.User) error {
				cacheSet = true
				assert.Equal(t, createdUser, user)
				return nil
			},
		}
		refreshRepo := &mocks.FakeRefreshTokenRepo{
			CreateFn: func(_ context.Context, id uuid.UUID, tokenHash, deviceID string, expiresAt time.Time) error {
				refreshTokenCreated = true
				assert.Equal(t, userID, id)
				assert.NotEmpty(t, tokenHash)
				assert.Equal(t, "device-1", deviceID)
				assert.True(t, expiresAt.After(time.Now()))
				return nil
			},
		}

		result, err := newUserService(repo, refreshRepo, &mocks.FakeOAuthProviderRepo{}, cache, &mocks.FakeObjectStore{}).
			Register(context.Background(), "John", "Doe", strongPassword, "john@example.com", string(entity.OwnerRole), "device-1")
		require.NoError(t, err)
		require.NotNil(t, result)
		require.NotNil(t, storedUser)
		assert.True(t, hasher.CheckStr(strongPassword, storedUser.Password))
		assert.True(t, cacheSet)
		assert.True(t, refreshTokenCreated)
		assert.Equal(t, userID, result.UserID)
		assert.Equal(t, string(entity.OwnerRole), result.Role)
		assert.NotEmpty(t, result.TokenPair.AccessToken)
		assert.NotEmpty(t, result.TokenPair.RefreshToken)
	})

	t.Run("invalid email returns validation error", func(t *testing.T) {
		t.Parallel()

		_, err := newUserService(
			&mocks.FakeUserRepo{},
			&mocks.FakeRefreshTokenRepo{},
			&mocks.FakeOAuthProviderRepo{},
			&mocks.FakeUserCache{},
			&mocks.FakeObjectStore{},
		).Register(context.Background(), "John", "Doe", strongPassword, "bad-email", string(entity.UserRoleRegular), "device-1")
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, "email validation failed", appErr.Message)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})
}

func TestUserService_Login(t *testing.T) {
	t.Parallel()

	t.Run("success issues token pair for matching password", func(t *testing.T) {
		t.Parallel()

		user := validUserEntity(t, entity.UserRoleRegular)
		refreshTokenCreated := false

		repo := &mocks.FakeUserRepo{
			GetByEmailFn: func(_ context.Context, email string) (*entity.User, error) {
				assert.Equal(t, "john@example.com", email)
				return user, nil
			},
		}
		refreshRepo := &mocks.FakeRefreshTokenRepo{
			CreateFn: func(_ context.Context, id uuid.UUID, tokenHash, deviceID string, expiresAt time.Time) error {
				refreshTokenCreated = true
				assert.Equal(t, user.ID.UUID(), id)
				assert.NotEmpty(t, tokenHash)
				assert.Equal(t, "device-2", deviceID)
				assert.True(t, expiresAt.After(time.Now()))
				return nil
			},
		}

		result, err := newUserService(repo, refreshRepo, &mocks.FakeOAuthProviderRepo{}, &mocks.FakeUserCache{}, &mocks.FakeObjectStore{}).
			Login(context.Background(), "john@example.com", strongPassword, "device-2")
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.True(t, refreshTokenCreated)
		assert.Equal(t, user.ID.UUID(), result.UserID)
		assert.Equal(t, string(entity.UserRoleRegular), result.Role)
	})

	t.Run("wrong password returns wrong-password error", func(t *testing.T) {
		t.Parallel()

		user := validUserEntity(t, entity.UserRoleRegular)
		repo := &mocks.FakeUserRepo{
			GetByEmailFn: func(_ context.Context, _ string) (*entity.User, error) {
				return user, nil
			},
		}

		_, err := newUserService(repo, &mocks.FakeRefreshTokenRepo{}, &mocks.FakeOAuthProviderRepo{}, &mocks.FakeUserCache{}, &mocks.FakeObjectStore{}).
			Login(context.Background(), "john@example.com", "wrong-password", "device-2")
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorWrongPassword)
	})
}

func TestUserService_LoginOrCreateOAuthUser(t *testing.T) {
	t.Parallel()

	t.Run("links existing email account and issues tokens", func(t *testing.T) {
		t.Parallel()

		user := validUserEntity(t, entity.UserRoleRegular)
		linkCalled := false
		refreshTokenCreated := false

		repo := &mocks.FakeUserRepo{
			GetByEmailFn: func(_ context.Context, email string) (*entity.User, error) {
				assert.Equal(t, "john@example.com", email)
				return user, nil
			},
		}
		oauthRepo := &mocks.FakeOAuthProviderRepo{
			FindUserByProviderFn: func(_ context.Context, provider, providerUserID string) (uuid.UUID, error) {
				assert.Equal(t, "google", provider)
				assert.Equal(t, "google-user-1", providerUserID)
				return uuid.Nil, repoerrs.ErrUserNotFoundByOAuthProvider
			},
			LinkFn: func(_ context.Context, userID uuid.UUID, provider, providerUserID string) error {
				linkCalled = true
				assert.Equal(t, user.ID.UUID(), userID)
				assert.Equal(t, "google", provider)
				assert.Equal(t, "google-user-1", providerUserID)
				return nil
			},
		}
		refreshRepo := &mocks.FakeRefreshTokenRepo{
			CreateFn: func(_ context.Context, id uuid.UUID, tokenHash, deviceID string, expiresAt time.Time) error {
				refreshTokenCreated = true
				assert.Equal(t, user.ID.UUID(), id)
				assert.NotEmpty(t, tokenHash)
				assert.Equal(t, "device-3", deviceID)
				assert.True(t, expiresAt.After(time.Now()))
				return nil
			},
		}

		result, err := newUserService(repo, refreshRepo, oauthRepo, &mocks.FakeUserCache{}, &mocks.FakeObjectStore{}).
			LoginOrCreateOAuthUser(context.Background(), "google", "google-user-1", "john@example.com", "John", "Doe", "device-3")
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.True(t, linkCalled)
		assert.True(t, refreshTokenCreated)
		assert.Equal(t, user.ID.UUID(), result.UserID)
	})
}

func TestUserService_RefreshTokens(t *testing.T) {
	t.Parallel()

	t.Run("success rotates refresh token and revokes old session", func(t *testing.T) {
		t.Parallel()

		user := validUserEntity(t, entity.OwnerRole)
		sessionID := uuid.New()
		plainToken := "existing-refresh-token"
		tokenHash := mustHashPassword(t, plainToken)
		refreshTokenCreated := false
		revoked := false

		cache := &mocks.FakeUserCache{
			GetByIDFn: func(_ context.Context, id uuid.UUID) (*entity.User, error) {
				assert.Equal(t, user.ID.UUID(), id)
				return user, nil
			},
		}
		refreshRepo := &mocks.FakeRefreshTokenRepo{
			GetActiveSessionsByDeviceIDFn: func(_ context.Context, deviceID string) ([]entity.Session, error) {
				assert.Equal(t, "device-4", deviceID)
				return []entity.Session{{ID: sessionID, UserID: user.ID.UUID(), DeviceID: deviceID, TokenHash: tokenHash}}, nil
			},
			CreateFn: func(_ context.Context, id uuid.UUID, newTokenHash, deviceID string, expiresAt time.Time) error {
				refreshTokenCreated = true
				assert.Equal(t, user.ID.UUID(), id)
				assert.NotEmpty(t, newTokenHash)
				assert.Equal(t, "device-4", deviceID)
				assert.True(t, expiresAt.After(time.Now()))
				return nil
			},
			RevokeByIDFn: func(_ context.Context, id uuid.UUID) error {
				revoked = true
				assert.Equal(t, sessionID, id)
				return nil
			},
		}

		result, err := newUserService(&mocks.FakeUserRepo{}, refreshRepo, &mocks.FakeOAuthProviderRepo{}, cache, &mocks.FakeObjectStore{}).
			RefreshTokens(context.Background(), plainToken, "device-4")
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.True(t, refreshTokenCreated)
		assert.True(t, revoked)
		assert.Equal(t, user.ID.UUID(), result.UserID)
		assert.Equal(t, string(entity.OwnerRole), result.Role)
	})

	t.Run("unknown refresh token returns validation error", func(t *testing.T) {
		t.Parallel()

		refreshRepo := &mocks.FakeRefreshTokenRepo{
			GetActiveSessionsByDeviceIDFn: func(_ context.Context, _ string) ([]entity.Session, error) {
				return []entity.Session{}, nil
			},
		}

		_, err := newUserService(&mocks.FakeUserRepo{}, refreshRepo, &mocks.FakeOAuthProviderRepo{}, &mocks.FakeUserCache{}, &mocks.FakeObjectStore{}).
			RefreshTokens(context.Background(), "missing-token", "device-4")
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, "invalid or expired refresh token", appErr.Message)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})
}

func TestUserService_Logout(t *testing.T) {
	t.Parallel()

	plainToken := "logout-token"
	tokenHash := mustHashPassword(t, plainToken)
	sessionID := uuid.New()
	revoked := false

	refreshRepo := &mocks.FakeRefreshTokenRepo{
		GetActiveSessionsByDeviceIDFn: func(_ context.Context, deviceID string) ([]entity.Session, error) {
			assert.Equal(t, "device-5", deviceID)
			return []entity.Session{{ID: sessionID, UserID: uuid.New(), DeviceID: deviceID, TokenHash: tokenHash}}, nil
		},
		RevokeByIDFn: func(_ context.Context, id uuid.UUID) error {
			revoked = true
			assert.Equal(t, sessionID, id)
			return nil
		},
	}

	err := newUserService(&mocks.FakeUserRepo{}, refreshRepo, &mocks.FakeOAuthProviderRepo{}, &mocks.FakeUserCache{}, &mocks.FakeObjectStore{}).
		Logout(context.Background(), plainToken, "device-5")
	require.NoError(t, err)
	assert.True(t, revoked)
}

func TestUserService_GetUserByID(t *testing.T) {
	t.Parallel()

	user := validUserEntity(t, entity.UserRoleRegular)
	cacheSet := false

	repo := &mocks.FakeUserRepo{
		GetByIDFn: func(_ context.Context, id entity.UserID) (*entity.User, error) {
			assert.Equal(t, user.ID.UUID(), id.UUID())
			return user, nil
		},
	}
	cache := &mocks.FakeUserCache{
		SetUserFn: func(_ context.Context, cached *entity.User) error {
			cacheSet = true
			assert.Equal(t, user, cached)
			return nil
		},
	}

	result, err := newUserService(repo, &mocks.FakeRefreshTokenRepo{}, &mocks.FakeOAuthProviderRepo{}, cache, &mocks.FakeObjectStore{}).
		GetUserByID(context.Background(), user.ID.UUID())
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, cacheSet)
	assert.Equal(t, user.ID.UUID(), result.ID)
	assert.Equal(t, user.Email, result.Email)
}

func TestUserService_GetUsers(t *testing.T) {
	t.Parallel()

	user := validUserEntity(t, entity.OwnerRole)
	repo := &mocks.FakeUserRepo{
		GetAllFn: func(_ context.Context, filter *appdto.UserFilter, limit, offset uint64) ([]*entity.User, error) {
			require.NotNil(t, filter)
			assert.Equal(t, uint64(20), limit)
			assert.Equal(t, uint64(5), offset)
			return []*entity.User{user}, nil
		},
	}

	result, err := newUserService(repo, &mocks.FakeRefreshTokenRepo{}, &mocks.FakeOAuthProviderRepo{}, &mocks.FakeUserCache{}, &mocks.FakeObjectStore{}).
		GetUsers(context.Background(), &appdto.UserFilter{}, 20, 5)
	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, user.ID.UUID(), result[0].ID)
	assert.Equal(t, string(entity.OwnerRole), result[0].Role)
}

func TestUserService_UpdateName(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	repoCalled := false
	cacheDeleted := false

	repo := &mocks.FakeUserRepo{
		UpdateNameFn: func(_ context.Context, id entity.UserID, firstName, lastName string) error {
			repoCalled = true
			assert.Equal(t, userID, id.UUID())
			assert.Equal(t, "Jane", firstName)
			assert.Equal(t, "Smith", lastName)
			return nil
		},
	}
	cache := &mocks.FakeUserCache{
		DeleteUserFn: func(_ context.Context, id uuid.UUID) error {
			cacheDeleted = true
			assert.Equal(t, userID, id)
			return nil
		},
	}

	err := newUserService(repo, &mocks.FakeRefreshTokenRepo{}, &mocks.FakeOAuthProviderRepo{}, cache, &mocks.FakeObjectStore{}).
		UpdateName(context.Background(), userID, "Jane", "Smith")
	require.NoError(t, err)
	assert.True(t, repoCalled)
	assert.True(t, cacheDeleted)
}

func TestUserService_UpdateRole(t *testing.T) {
	t.Parallel()

	t.Run("success updates role and invalidates cache", func(t *testing.T) {
		t.Parallel()

		userID := uuid.New()
		repoCalled := false
		cacheDeleted := false

		repo := &mocks.FakeUserRepo{
			UpdateRoleFn: func(_ context.Context, id entity.UserID, role entity.UserRole) error {
				repoCalled = true
				assert.Equal(t, userID, id.UUID())
				assert.Equal(t, entity.OwnerRole, role)
				return nil
			},
		}
		cache := &mocks.FakeUserCache{
			DeleteUserFn: func(_ context.Context, id uuid.UUID) error {
				cacheDeleted = true
				assert.Equal(t, userID, id)
				return nil
			},
		}

		err := newUserService(repo, &mocks.FakeRefreshTokenRepo{}, &mocks.FakeOAuthProviderRepo{}, cache, &mocks.FakeObjectStore{}).
			UpdateRole(context.Background(), userID, string(entity.OwnerRole))
		require.NoError(t, err)
		assert.True(t, repoCalled)
		assert.True(t, cacheDeleted)
	})

	t.Run("invalid role returns validation error", func(t *testing.T) {
		t.Parallel()

		err := newUserService(&mocks.FakeUserRepo{}, &mocks.FakeRefreshTokenRepo{}, &mocks.FakeOAuthProviderRepo{}, &mocks.FakeUserCache{}, &mocks.FakeObjectStore{}).
			UpdateRole(context.Background(), uuid.New(), "admin")
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, "role must be normal_user or parking_owner", appErr.Message)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})
}

func TestUserService_UploadWithFile(t *testing.T) {
	t.Parallel()

	t.Run("success uploads avatar updates repo and invalidates cache", func(t *testing.T) {
		t.Parallel()

		userID := uuid.New()
		cacheDeleted := false
		var uploadedBody string
		var uploadedKey string

		objectStore := &mocks.FakeObjectStore{
			UploadFileFn: func(_ context.Context, body io.Reader, contentType string, key string) error {
				bytes, err := io.ReadAll(body)
				require.NoError(t, err)
				uploadedBody = string(bytes)
				uploadedKey = key
				assert.Equal(t, "image/png", contentType)
				return nil
			},
		}
		repo := &mocks.FakeUserRepo{
			UpdateAvatarFn: func(_ context.Context, id entity.UserID, photo *entity.Photo) error {
				assert.Equal(t, userID, id.UUID())
				require.NotNil(t, photo)
				assert.Equal(t, "image/png", photo.ContentType)
				assert.Equal(t, uploadedKey, photo.StorageKey)
				return nil
			},
		}
		cache := &mocks.FakeUserCache{
			DeleteUserFn: func(_ context.Context, id uuid.UUID) error {
				cacheDeleted = true
				assert.Equal(t, userID, id)
				return nil
			},
		}

		err := newUserService(repo, &mocks.FakeRefreshTokenRepo{}, &mocks.FakeOAuthProviderRepo{}, cache, objectStore).
			UploadWithFile(context.Background(), userID, "image/png", strings.NewReader("avatar-bytes"))
		require.NoError(t, err)
		assert.Equal(t, "avatar-bytes", uploadedBody)
		assert.Equal(t, "users/"+userID.String()+"/avatar.png", uploadedKey)
		assert.True(t, cacheDeleted)
	})

	t.Run("unsupported content type returns validation error", func(t *testing.T) {
		t.Parallel()

		err := newUserService(&mocks.FakeUserRepo{}, &mocks.FakeRefreshTokenRepo{}, &mocks.FakeOAuthProviderRepo{}, &mocks.FakeUserCache{}, &mocks.FakeObjectStore{}).
			UploadWithFile(context.Background(), uuid.New(), "application/pdf", strings.NewReader("data"))
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})
}

func TestUserService_UploadURL(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	objectStore := &mocks.FakeObjectStore{
		CreateUploadLinkFn: func(_ context.Context, contentType string, key string) (string, error) {
			assert.Equal(t, "image/jpeg", contentType)
			assert.Equal(t, "users/"+userID.String()+"/avatar.jpg", key)
			return "https://upload.example.com/avatar", nil
		},
	}

	url, err := newUserService(&mocks.FakeUserRepo{}, &mocks.FakeRefreshTokenRepo{}, &mocks.FakeOAuthProviderRepo{}, &mocks.FakeUserCache{}, objectStore).
		UploadURL(context.Background(), userID, "image/jpeg")
	require.NoError(t, err)
	assert.Equal(t, "https://upload.example.com/avatar", url)
}

func TestUserService_ConfirmAvatarUpload(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	cacheDeleted := false

	repo := &mocks.FakeUserRepo{
		UpdateAvatarFn: func(_ context.Context, id entity.UserID, photo *entity.Photo) error {
			assert.Equal(t, userID, id.UUID())
			require.NotNil(t, photo)
			assert.Equal(t, "image/webp", photo.ContentType)
			assert.Equal(t, "users/"+userID.String()+"/avatar.webp", photo.StorageKey)
			return nil
		},
	}
	cache := &mocks.FakeUserCache{
		DeleteUserFn: func(_ context.Context, id uuid.UUID) error {
			cacheDeleted = true
			assert.Equal(t, userID, id)
			return nil
		},
	}

	err := newUserService(repo, &mocks.FakeRefreshTokenRepo{}, &mocks.FakeOAuthProviderRepo{}, cache, &mocks.FakeObjectStore{}).
		ConfirmAvatarUpload(context.Background(), userID, "image/webp")
	require.NoError(t, err)
	assert.True(t, cacheDeleted)
}

func TestUserService_DownloadAvatarFile(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	photo, err := entity.NewPhoto("image/png", "users/"+userID.String()+"/avatar.png")
	require.NoError(t, err)

	repo := &mocks.FakeUserRepo{
		GetAvatarPhotoFn: func(_ context.Context, id entity.UserID) (*entity.Photo, error) {
			assert.Equal(t, userID, id.UUID())
			return photo, nil
		},
	}
	objectStore := &mocks.FakeObjectStore{
		DownloadFileFn: func(_ context.Context, key string, downloadTo string) error {
			assert.Equal(t, photo.StorageKey, key)
			return os.WriteFile(downloadTo, []byte("avatar-data"), 0o600)
		},
	}

	body, contentType, err := newUserService(repo, &mocks.FakeRefreshTokenRepo{}, &mocks.FakeOAuthProviderRepo{}, &mocks.FakeUserCache{}, objectStore).
		DownloadAvatarFile(context.Background(), userID)
	require.NoError(t, err)
	require.NotNil(t, body)
	assert.Equal(t, "image/png", contentType)

	data, err := io.ReadAll(body)
	require.NoError(t, err)
	assert.Equal(t, "avatar-data", string(data))

	namedBody, ok := body.(interface{ Name() string })
	require.True(t, ok)
	path := namedBody.Name()
	require.FileExists(t, path)

	require.NoError(t, body.Close())
	_, err = os.Stat(path)
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestUserService_DownloadAvatarURL(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	photo, err := entity.NewPhoto("image/jpeg", "users/"+userID.String()+"/avatar.jpg")
	require.NoError(t, err)

	repo := &mocks.FakeUserRepo{
		GetAvatarPhotoFn: func(_ context.Context, id entity.UserID) (*entity.Photo, error) {
			assert.Equal(t, userID, id.UUID())
			return photo, nil
		},
	}
	objectStore := &mocks.FakeObjectStore{
		CreateDownloadLinkFn: func(_ context.Context, key string) (string, error) {
			assert.Equal(t, photo.StorageKey, key)
			return "https://download.example.com/avatar", nil
		},
	}

	url, err := newUserService(repo, &mocks.FakeRefreshTokenRepo{}, &mocks.FakeOAuthProviderRepo{}, &mocks.FakeUserCache{}, objectStore).
		DownloadAvatarURL(context.Background(), userID)
	require.NoError(t, err)
	assert.Equal(t, "https://download.example.com/avatar", url)
}

func TestUserService_DeleteUser(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	revokeCalled := false
	deleteCalled := false
	cacheDeleted := false

	repo := &mocks.FakeUserRepo{
		DeleteFn: func(_ context.Context, id entity.UserID) error {
			deleteCalled = true
			assert.Equal(t, userID, id.UUID())
			return nil
		},
	}
	refreshRepo := &mocks.FakeRefreshTokenRepo{
		RevokeAllForUserFn: func(_ context.Context, id uuid.UUID) error {
			revokeCalled = true
			assert.Equal(t, userID, id)
			return nil
		},
	}
	cache := &mocks.FakeUserCache{
		DeleteUserFn: func(_ context.Context, id uuid.UUID) error {
			cacheDeleted = true
			assert.Equal(t, userID, id)
			return nil
		},
	}

	err := newUserService(repo, refreshRepo, &mocks.FakeOAuthProviderRepo{}, cache, &mocks.FakeObjectStore{}).
		DeleteUser(context.Background(), userID)
	require.NoError(t, err)
	assert.True(t, revokeCalled)
	assert.True(t, deleteCalled)
	assert.True(t, cacheDeleted)
}
