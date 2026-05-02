package application_test

import (
	"context"
	"errors"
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
	"go.uber.org/mock/gomock"
)

const strongPassword = "V3ry$trongPass123!"

type userDeps struct {
	repo        *mocks.MockUserRepository
	cache       *mocks.MockUserCache
	refreshRepo *mocks.MockRefreshTokenRepository
	oauthRepo   *mocks.MockOAuthProviderRepository
	objectStore *mocks.MockObjectStore
	svc         *application.UserService
}

func newUserDeps(t *testing.T) *userDeps {
	t.Helper()
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockUserRepository(ctrl)
	cache := mocks.NewMockUserCache(ctrl)
	refreshRepo := mocks.NewMockRefreshTokenRepository(ctrl)
	oauthRepo := mocks.NewMockOAuthProviderRepository(ctrl)
	objectStore := mocks.NewMockObjectStore(ctrl)
	return &userDeps{
		repo:        repo,
		cache:       cache,
		refreshRepo: refreshRepo,
		oauthRepo:   oauthRepo,
		objectStore: objectStore,
		svc: application.NewUserService(
			repo, refreshRepo, oauthRepo, cache, objectStore,
			"test-signing-key", time.Hour, 24*time.Hour,
		),
	}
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

var errUserCacheMiss = errors.New("cache miss")

// expectIssueAuthResult sets up the mock expectations for the token-issuing
// path that every successful auth flow runs through (Create + RevokeByUserDevice).
func expectIssueAuthResult(t *testing.T, d *userDeps, userID uuid.UUID, deviceID string) {
	t.Helper()
	d.refreshRepo.EXPECT().
		Create(gomock.Any(), userID, gomock.Any(), deviceID, gomock.Any()).
		Return(nil)
	d.refreshRepo.EXPECT().
		RevokeByUserDevice(gomock.Any(), userID, deviceID).
		Return(nil)
}

func TestUserService_Register(t *testing.T) {
	t.Parallel()

	t.Run("success creates user, caches it, and issues tokens", func(t *testing.T) {
		t.Parallel()

		d := newUserDeps(t)
		userID := uuid.New()
		createdUser := validUserEntity(t, entity.OwnerRole)
		createdUser.ID = entity.UserID(userID)

		gomock.InOrder(
			d.repo.EXPECT().
				Create(gomock.Any(), gomock.Cond(func(u *entity.User) bool {
					return u.Firstname == "John" && u.Email == "john@example.com" && u.Role == entity.OwnerRole
				})).
				Return(userID, nil),
			d.repo.EXPECT().GetByID(gomock.Any(), entity.UserID(userID)).Return(createdUser, nil),
			d.cache.EXPECT().SetUser(gomock.Any(), createdUser).Return(nil),
		)
		expectIssueAuthResult(t, d, userID, "device-1")

		result, err := d.svc.Register(context.Background(), "John", "Doe", strongPassword, "john@example.com", string(entity.OwnerRole), "device-1")
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, userID, result.UserID)
		assert.Equal(t, string(entity.OwnerRole), result.Role)
		assert.NotEmpty(t, result.TokenPair.AccessToken)
		assert.NotEmpty(t, result.TokenPair.RefreshToken)
	})

	t.Run("invalid email returns validation error and skips repo", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)

		_, err := d.svc.Register(context.Background(), "John", "Doe", strongPassword, "bad-email", string(entity.UserRoleRegular), "device-1")
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, "email validation failed", appErr.Message)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})

	t.Run("weak password returns validation error", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)

		_, err := d.svc.Register(context.Background(), "John", "Doe", "short", "john@example.com", string(entity.UserRoleRegular), "device-1")
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, "password validation failed", appErr.Message)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})

	t.Run("invalid role returns validation error", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)

		_, err := d.svc.Register(context.Background(), "John", "Doe", strongPassword, "john@example.com", "moderator", "device-1")
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})
}

func TestUserService_Login(t *testing.T) {
	t.Parallel()

	t.Run("success issues token pair for matching password", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		user := validUserEntity(t, entity.UserRoleRegular)
		userID := user.ID.UUID()

		d.repo.EXPECT().GetByEmail(gomock.Any(), "john@example.com").Return(user, nil)
		expectIssueAuthResult(t, d, userID, "device-2")

		result, err := d.svc.Login(context.Background(), "john@example.com", strongPassword, "device-2")
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, userID, result.UserID)
		assert.Equal(t, string(entity.UserRoleRegular), result.Role)
	})

	t.Run("wrong password returns wrong-password error and does not issue tokens", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		user := validUserEntity(t, entity.UserRoleRegular)

		d.repo.EXPECT().GetByEmail(gomock.Any(), gomock.Any()).Return(user, nil)
		// no refreshRepo expectations -> if Create were called, test would fail

		_, err := d.svc.Login(context.Background(), "john@example.com", "wrong-password", "device-2")
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorWrongPassword)
	})

	t.Run("oauth-only account login is rejected with wrong-password error", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		user := validOAuthUserEntity(t, entity.UserRoleRegular) // empty password

		d.repo.EXPECT().GetByEmail(gomock.Any(), gomock.Any()).Return(user, nil)

		_, err := d.svc.Login(context.Background(), "john@example.com", strongPassword, "device-2")
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorWrongPassword)
	})

	t.Run("user not found is mapped to AppError", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)

		d.repo.EXPECT().GetByEmail(gomock.Any(), gomock.Any()).Return(nil, repoerrs.ErrUserNotFound)

		_, err := d.svc.Login(context.Background(), "john@example.com", strongPassword, "device-2")
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorUserNotFound)
	})
}

func TestUserService_LoginOrCreateOAuthUser(t *testing.T) {
	t.Parallel()

	t.Run("links existing email account and issues tokens", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		user := validUserEntity(t, entity.UserRoleRegular)
		userID := user.ID.UUID()

		gomock.InOrder(
			d.oauthRepo.EXPECT().
				FindUserByProvider(gomock.Any(), "google", "google-user-1").
				Return(uuid.Nil, repoerrs.ErrUserNotFoundByOAuthProvider),
			d.repo.EXPECT().GetByEmail(gomock.Any(), "john@example.com").Return(user, nil),
			d.oauthRepo.EXPECT().Link(gomock.Any(), userID, "google", "google-user-1").Return(nil),
		)
		expectIssueAuthResult(t, d, userID, "device-3")

		result, err := d.svc.LoginOrCreateOAuthUser(
			context.Background(), "google", "google-user-1", "john@example.com", "John", "Doe", "device-3",
		)
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, userID, result.UserID)
	})
}

func TestUserService_RefreshTokens(t *testing.T) {
	t.Parallel()

	t.Run("success rotates refresh token and revokes old session", func(t *testing.T) {
		t.Parallel()

		d := newUserDeps(t)
		user := validUserEntity(t, entity.OwnerRole)
		userID := user.ID.UUID()
		sessionID := uuid.New()
		plainToken := "existing-refresh-token"
		tokenHash := mustHashPassword(t, plainToken)

		gomock.InOrder(
			d.refreshRepo.EXPECT().
				GetActiveSessionsByDeviceID(gomock.Any(), "device-4").
				Return([]entity.Session{{ID: sessionID, UserID: userID, DeviceID: "device-4", TokenHash: tokenHash}}, nil),
			d.cache.EXPECT().GetByID(gomock.Any(), userID).Return(user, nil),
			d.refreshRepo.EXPECT().Create(gomock.Any(), userID, gomock.Any(), "device-4", gomock.Any()).Return(nil),
			d.refreshRepo.EXPECT().RevokeByUserDevice(gomock.Any(), userID, "device-4").Return(nil),
			d.refreshRepo.EXPECT().RevokeByID(gomock.Any(), sessionID).Return(nil),
		)

		result, err := d.svc.RefreshTokens(context.Background(), plainToken, "device-4")
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, userID, result.UserID)
		assert.Equal(t, string(entity.OwnerRole), result.Role)
	})

	t.Run("unknown refresh token returns validation error", func(t *testing.T) {
		t.Parallel()

		d := newUserDeps(t)
		d.refreshRepo.EXPECT().
			GetActiveSessionsByDeviceID(gomock.Any(), "device-4").
			Return([]entity.Session{}, nil)

		_, err := d.svc.RefreshTokens(context.Background(), "missing-token", "device-4")
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, "invalid or expired refresh token", appErr.Message)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})
}

func TestUserService_Logout(t *testing.T) {
	t.Parallel()

	t.Run("revokes the matching session", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		plainToken := "logout-token"
		tokenHash := mustHashPassword(t, plainToken)
		sessionID := uuid.New()

		d.refreshRepo.EXPECT().
			GetActiveSessionsByDeviceID(gomock.Any(), "device-5").
			Return([]entity.Session{{ID: sessionID, UserID: uuid.New(), DeviceID: "device-5", TokenHash: tokenHash}}, nil)
		d.refreshRepo.EXPECT().RevokeByID(gomock.Any(), sessionID).Return(nil)

		err := d.svc.Logout(context.Background(), plainToken, "device-5")
		require.NoError(t, err)
	})

	t.Run("empty inputs are no-ops", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		// no expectations on refreshRepo
		require.NoError(t, d.svc.Logout(context.Background(), "", ""))
	})

	t.Run("unmatched token is silently ignored", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		d.refreshRepo.EXPECT().
			GetActiveSessionsByDeviceID(gomock.Any(), "device-5").
			Return([]entity.Session{}, nil)

		require.NoError(t, d.svc.Logout(context.Background(), "missing", "device-5"))
	})
}

func TestUserService_GetUserByID(t *testing.T) {
	t.Parallel()

	t.Run("cache hit returns user without repo call", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		user := validUserEntity(t, entity.UserRoleRegular)
		id := user.ID.UUID()

		d.cache.EXPECT().GetByID(gomock.Any(), id).Return(user, nil)

		result, err := d.svc.GetUserByID(context.Background(), id)
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, id, result.ID)
		assert.Equal(t, user.Email, result.Email)
	})

	t.Run("cache miss falls back to repo and caches result", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		user := validUserEntity(t, entity.UserRoleRegular)
		id := user.ID.UUID()

		gomock.InOrder(
			d.cache.EXPECT().GetByID(gomock.Any(), id).Return(nil, errUserCacheMiss),
			d.repo.EXPECT().GetByID(gomock.Any(), entity.UserID(id)).Return(user, nil),
			d.cache.EXPECT().SetUser(gomock.Any(), user).Return(nil),
		)

		result, err := d.svc.GetUserByID(context.Background(), id)
		require.NoError(t, err)
		assert.Equal(t, id, result.ID)
	})
}

func TestUserService_GetUsers(t *testing.T) {
	t.Parallel()

	d := newUserDeps(t)
	user := validUserEntity(t, entity.OwnerRole)
	filter := &appdto.UserFilter{}

	d.repo.EXPECT().
		GetAll(gomock.Any(), filter, uint64(20), uint64(5)).
		Return([]*entity.User{user}, nil)

	result, err := d.svc.GetUsers(context.Background(), filter, 20, 5)
	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, user.ID.UUID(), result[0].ID)
	assert.Equal(t, string(entity.OwnerRole), result[0].Role)
}

func TestUserService_CountUsers(t *testing.T) {
	t.Parallel()

	d := newUserDeps(t)
	d.repo.EXPECT().Count(gomock.Any()).Return(int64(7), nil)

	got, err := d.svc.CountUsers(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(7), got)
}

func TestUserService_UpdateName(t *testing.T) {
	t.Parallel()

	d := newUserDeps(t)
	userID := uuid.New()

	d.repo.EXPECT().
		UpdateName(gomock.Any(), entity.UserID(userID), "Jane", "Smith").
		Return(nil)
	d.cache.EXPECT().DeleteUser(gomock.Any(), userID).Return(nil)

	err := d.svc.UpdateName(context.Background(), userID, "Jane", "Smith")
	require.NoError(t, err)
}

func TestUserService_UpdateRole(t *testing.T) {
	t.Parallel()

	t.Run("success updates role and invalidates cache", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		userID := uuid.New()

		d.repo.EXPECT().
			UpdateRole(gomock.Any(), entity.UserID(userID), entity.OwnerRole).
			Return(nil)
		d.cache.EXPECT().DeleteUser(gomock.Any(), userID).Return(nil)

		err := d.svc.UpdateRole(context.Background(), userID, string(entity.OwnerRole))
		require.NoError(t, err)
	})

	t.Run("invalid role returns validation error and does not touch repo", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)

		err := d.svc.UpdateRole(context.Background(), uuid.New(), "admin")
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, "role must be normal_user or parking_owner", appErr.Message)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})
}

func TestUserService_UpdatePassword(t *testing.T) {
	t.Parallel()

	t.Run("success hashes and stores new password", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		userID := uuid.New()

		d.repo.EXPECT().
			UpdatePassword(gomock.Any(), entity.UserID(userID), gomock.Cond(func(hashed string) bool {
				return hashed != strongPassword && hashed != ""
			})).
			Return(nil)
		d.cache.EXPECT().DeleteUser(gomock.Any(), userID).Return(nil)

		err := d.svc.UpdatePassword(context.Background(), userID, strongPassword)
		require.NoError(t, err)
	})

	t.Run("weak password returns validation error and does not touch repo", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)

		err := d.svc.UpdatePassword(context.Background(), uuid.New(), "short")
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})
}

func TestUserService_UploadWithFile(t *testing.T) {
	t.Parallel()

	t.Run("success uploads avatar updates repo and invalidates cache", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		userID := uuid.New()
		expectedKey := "users/" + userID.String() + "/avatar.png"

		d.objectStore.EXPECT().
			UploadFile(gomock.Any(), gomock.Any(), "image/png", expectedKey).
			DoAndReturn(func(_ context.Context, body io.Reader, _ string, _ string) error {
				bytes, err := io.ReadAll(body)
				require.NoError(t, err)
				assert.Equal(t, "avatar-bytes", string(bytes))
				return nil
			})
		d.repo.EXPECT().
			UpdateAvatar(gomock.Any(), entity.UserID(userID), gomock.Cond(func(p *entity.Photo) bool {
				return p.ContentType == "image/png" && p.StorageKey == expectedKey
			})).
			Return(nil)
		d.cache.EXPECT().DeleteUser(gomock.Any(), userID).Return(nil)

		err := d.svc.UploadWithFile(context.Background(), userID, "image/png", strings.NewReader("avatar-bytes"))
		require.NoError(t, err)
	})

	t.Run("unsupported content type returns validation error and does not touch storage", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)

		err := d.svc.UploadWithFile(context.Background(), uuid.New(), "application/pdf", strings.NewReader("data"))
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
	})

	t.Run("object store error is wrapped as internal", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		userID := uuid.New()

		d.objectStore.EXPECT().
			UploadFile(gomock.Any(), gomock.Any(), "image/png", gomock.Any()).
			Return(errors.New("s3 down"))

		err := d.svc.UploadWithFile(context.Background(), userID, "image/png", strings.NewReader("data"))
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInternal)
	})
}

func TestUserService_UploadURL(t *testing.T) {
	t.Parallel()
	d := newUserDeps(t)
	userID := uuid.New()
	expectedKey := "users/" + userID.String() + "/avatar.jpg"

	d.objectStore.EXPECT().
		CreateUploadLink(gomock.Any(), "image/jpeg", expectedKey).
		Return("https://upload.example.com/avatar", nil)

	url, err := d.svc.UploadURL(context.Background(), userID, "image/jpeg")
	require.NoError(t, err)
	assert.Equal(t, "https://upload.example.com/avatar", url)
}

func TestUserService_ConfirmAvatarUpload(t *testing.T) {
	t.Parallel()
	d := newUserDeps(t)
	userID := uuid.New()
	expectedKey := "users/" + userID.String() + "/avatar.webp"

	d.repo.EXPECT().
		UpdateAvatar(gomock.Any(), entity.UserID(userID), gomock.Cond(func(p *entity.Photo) bool {
			return p.ContentType == "image/webp" && p.StorageKey == expectedKey
		})).
		Return(nil)
	d.cache.EXPECT().DeleteUser(gomock.Any(), userID).Return(nil)

	err := d.svc.ConfirmAvatarUpload(context.Background(), userID, "image/webp")
	require.NoError(t, err)
}

func TestUserService_DownloadAvatarFile(t *testing.T) {
	t.Parallel()

	t.Run("downloads avatar to a temp file that is removed on Close", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		userID := uuid.New()
		photo, err := entity.NewPhoto("image/png", "users/"+userID.String()+"/avatar.png")
		require.NoError(t, err)

		d.repo.EXPECT().GetAvatarPhoto(gomock.Any(), entity.UserID(userID)).Return(photo, nil)
		d.objectStore.EXPECT().
			DownloadFile(gomock.Any(), photo.StorageKey, gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, downloadTo string) error {
				return os.WriteFile(downloadTo, []byte("avatar-data"), 0o600)
			})

		body, contentType, err := d.svc.DownloadAvatarFile(context.Background(), userID)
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
	})

	t.Run("missing avatar returns AvatarNotFound", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		userID := uuid.New()

		d.repo.EXPECT().
			GetAvatarPhoto(gomock.Any(), entity.UserID(userID)).
			Return(nil, repoerrs.ErrPhotoNotFound)

		_, _, err := d.svc.DownloadAvatarFile(context.Background(), userID)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorAvatarNotFound)
	})
}

func TestUserService_DownloadAvatarURL(t *testing.T) {
	t.Parallel()

	t.Run("returns presigned URL for existing avatar", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		userID := uuid.New()
		photo, err := entity.NewPhoto("image/jpeg", "users/"+userID.String()+"/avatar.jpg")
		require.NoError(t, err)

		d.repo.EXPECT().GetAvatarPhoto(gomock.Any(), entity.UserID(userID)).Return(photo, nil)
		d.objectStore.EXPECT().
			CreateDownloadLink(gomock.Any(), photo.StorageKey).
			Return("https://download.example.com/avatar", nil)

		url, err := d.svc.DownloadAvatarURL(context.Background(), userID)
		require.NoError(t, err)
		assert.Equal(t, "https://download.example.com/avatar", url)
	})

	t.Run("missing avatar returns AvatarNotFound", func(t *testing.T) {
		t.Parallel()
		d := newUserDeps(t)
		userID := uuid.New()

		d.repo.EXPECT().GetAvatarPhoto(gomock.Any(), entity.UserID(userID)).Return(nil, repoerrs.ErrPhotoNotFound)

		_, err := d.svc.DownloadAvatarURL(context.Background(), userID)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorAvatarNotFound)
	})
}

func TestUserService_DeleteUser(t *testing.T) {
	t.Parallel()

	d := newUserDeps(t)
	userID := uuid.New()

	gomock.InOrder(
		d.refreshRepo.EXPECT().RevokeAllForUser(gomock.Any(), userID).Return(nil),
		d.repo.EXPECT().Delete(gomock.Any(), entity.UserID(userID)).Return(nil),
		d.cache.EXPECT().DeleteUser(gomock.Any(), userID).Return(nil),
	)

	err := d.svc.DeleteUser(context.Background(), userID)
	require.NoError(t, err)
}
