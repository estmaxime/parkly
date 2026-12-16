package application_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	repomocks "github.com/PureTeamLead/parkly/mocks/repository"
	"github.com/PureTeamLead/parkly/pkg/hasher"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

func newUserServiceWithMocks(
	repo *repomocks.MockUserRepository,
	refreshTokens *repomocks.MockRefreshTokenRepository,
	oauth *repomocks.MockOAuthProviderRepository,
	cache *repomocks.MockUserCache,
	parkingCache *repomocks.MockUserParkingCache,
	bookingCache *repomocks.MockUserBookingCache,
	objectStore *repomocks.MockUserObjectStore,
) *application.UserService {
	return application.NewUserService(
		repo,
		refreshTokens,
		oauth,
		cache,
		parkingCache,
		bookingCache,
		objectStore,
		"unit-test-signing-key",
		time.Hour,
		24*time.Hour,
	)
}

type UserApplicationSuite struct{}

func TestUserApplicationSuite(t *testing.T) {
	testCases := []applicationTestCase[UserApplicationSuite]{
		{name: "RegisterCreatesUserAndIssuesTokens", run: (*UserApplicationSuite).TestRegisterCreatesUserAndIssuesTokens},
		{name: "RegisterRejectsInvalidInput", run: (*UserApplicationSuite).TestRegisterRejectsInvalidInput},
		{name: "LoginIssuesTokensForPasswordUser", run: (*UserApplicationSuite).TestLoginIssuesTokensForPasswordUser},
		{name: "LoginRejectsPasswordBranches", run: (*UserApplicationSuite).TestLoginRejectsPasswordBranches},
		{name: "LoginOrCreateOAuthUserUsesLinkedProvider", run: (*UserApplicationSuite).TestLoginOrCreateOAuthUserUsesLinkedProvider},
		{name: "LoginOrCreateOAuthUserLinksExistingEmail", run: (*UserApplicationSuite).TestLoginOrCreateOAuthUserLinksExistingEmail},
		{name: "LoginOrCreateOAuthUserCreatesMissingUser", run: (*UserApplicationSuite).TestLoginOrCreateOAuthUserCreatesMissingUser},
		{name: "RefreshTokensRotatesSession", run: (*UserApplicationSuite).TestRefreshTokensRotatesSession},
		{name: "RefreshTokensRejectsUnknownSession", run: (*UserApplicationSuite).TestRefreshTokensRejectsUnknownSession},
		{name: "LogoutRevokesResolvedRefreshToken", run: (*UserApplicationSuite).TestLogoutRevokesResolvedRefreshToken},
		{name: "LogoutNoopsWhenRefreshTokenMissingOrUnknown", run: (*UserApplicationSuite).TestLogoutNoopsWhenRefreshTokenMissingOrUnknown},
		{name: "GetUserByIDUsesRepositoryOnCacheMiss", run: (*UserApplicationSuite).TestGetUserByIDUsesRepositoryOnCacheMiss},
		{name: "GetUsersAndCountUsers", run: (*UserApplicationSuite).TestGetUsersAndCountUsers},
		{name: "UpdateNameInvalidatesUserCache", run: (*UserApplicationSuite).TestUpdateNameInvalidatesUserCache},
		{name: "UpdateRoleValidatesAndInvalidatesUserCache", run: (*UserApplicationSuite).TestUpdateRoleValidatesAndInvalidatesUserCache},
		{name: "UpdatePasswordHashesAndInvalidatesUserCache", run: (*UserApplicationSuite).TestUpdatePasswordHashesAndInvalidatesUserCache},
		{name: "UploadWithFilePersistsAvatar", run: (*UserApplicationSuite).TestUploadWithFilePersistsAvatar},
		{name: "UploadURLCreatesPresignedAvatarLink", run: (*UserApplicationSuite).TestUploadURLCreatesPresignedAvatarLink},
		{name: "AvatarUploadsRejectUnsupportedContentTypes", run: (*UserApplicationSuite).TestAvatarUploadsRejectUnsupportedContentTypes},
		{name: "ConfirmAvatarUploadPersistsMetadata", run: (*UserApplicationSuite).TestConfirmAvatarUploadPersistsMetadata},
		{name: "DownloadAvatarURLMapsMissingAvatar", run: (*UserApplicationSuite).TestDownloadAvatarURLMapsMissingAvatar},
		{name: "DownloadAvatarURLReturnsPresignedURL", run: (*UserApplicationSuite).TestDownloadAvatarURLReturnsPresignedURL},
		{name: "DownloadAvatarFileDownloadsAndOpensTempFile", run: (*UserApplicationSuite).TestDownloadAvatarFileDownloadsAndOpensTempFile},
		{name: "DownloadAvatarFileMapsErrorBranches", run: (*UserApplicationSuite).TestDownloadAvatarFileMapsErrorBranches},
		{name: "DeleteUserInvalidatesRelatedCaches", run: (*UserApplicationSuite).TestDeleteUserInvalidatesRelatedCaches},
		{name: "AdminDeleteUserPassesCascadeOption", run: (*UserApplicationSuite).TestAdminDeleteUserPassesCascadeOption},
	}

	runApplicationTestSuite(t, &UserApplicationSuite{}, testCases)
}

func (s *UserApplicationSuite) TestRegisterCreatesUserAndIssuesTokens(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	refreshTokens := repomocks.NewMockRefreshTokenRepository(ctrl)
	cache := repomocks.NewMockUserCache(ctrl)
	service := newUserServiceWithMocks(repo, refreshTokens, nil, cache, nil, nil, nil)
	userID := uuid.New()
	deviceID := "device-1"

	repo.EXPECT().
		Create(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, user *entity.User) (uuid.UUID, error) {
			if user.Email != "driver@parkly.local" || user.Role != entity.UserRoleRegular {
				t.Fatalf("unexpected registered user: %+v", user)
			}
			return userID, nil
		})
	repo.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(testUser(userID, entity.UserRoleRegular), nil)
	cache.EXPECT().SetUser(ctx, gomock.Any()).Return(nil)
	refreshTokens.EXPECT().Create(ctx, userID, gomock.Any(), deviceID, gomock.Any()).Return(nil)
	refreshTokens.EXPECT().RevokeByUserDevice(ctx, userID, deviceID).Return(nil)

	result, err := service.Register(ctx, "Driver", "User", "Str0ng-Parkly-Password-2026", "driver@parkly.local", string(entity.UserRoleRegular), deviceID)
	if err != nil {
		t.Fatalf("Register returned error: %v", err)
	}
	if result.UserID != userID || result.TokenPair.AccessToken == "" || result.TokenPair.RefreshToken == "" {
		t.Fatalf("unexpected auth result: %+v", result)
	}
}

func (s *UserApplicationSuite) TestRegisterRejectsInvalidInput(t *testing.T) {
	service := newUserServiceWithMocks(nil, nil, nil, nil, nil, nil, nil)
	testCases := []struct {
		name     string
		email    string
		password string
		role     string
	}{
		{name: "invalid email", email: "bad", password: "Str0ng-Parkly-Password-2026", role: string(entity.UserRoleRegular)},
		{name: "weak password", email: "driver@parkly.local", password: "short", role: string(entity.UserRoleRegular)},
		{name: "invalid role", email: "driver@parkly.local", password: "Str0ng-Parkly-Password-2026", role: "bad"},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			_, err := service.Register(context.Background(), "Driver", "User", testCase.password, testCase.email, testCase.role, "device")
			if !errors.Is(err, errs.ErrorValidationFailed) {
				t.Fatalf("expected validation error, got %v", err)
			}
		})
	}
}

func (s *UserApplicationSuite) TestLoginIssuesTokensForPasswordUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	refreshTokens := repomocks.NewMockRefreshTokenRepository(ctrl)
	service := newUserServiceWithMocks(repo, refreshTokens, nil, nil, nil, nil, nil)
	userID := uuid.New()
	deviceID := "device-1"
	hashed, err := hasher.HashStr("Str0ng-Parkly-Password-2026")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	user := testUser(userID, entity.UserRoleRegular)
	user.Password = hashed

	repo.EXPECT().GetByEmail(ctx, "driver@parkly.local").Return(user, nil)
	refreshTokens.EXPECT().Create(ctx, userID, gomock.Any(), deviceID, gomock.Any()).Return(nil)
	refreshTokens.EXPECT().RevokeByUserDevice(ctx, userID, deviceID).Return(nil)

	result, err := service.Login(ctx, "driver@parkly.local", "Str0ng-Parkly-Password-2026", deviceID)
	if err != nil {
		t.Fatalf("Login returned error: %v", err)
	}
	if result.UserID != userID || result.TokenPair.RefreshToken == "" {
		t.Fatalf("unexpected auth result: %+v", result)
	}
}

func (s *UserApplicationSuite) TestLoginRejectsPasswordBranches(t *testing.T) {
	testCases := []struct {
		name         string
		passwordHash string
		loginPass    string
		wantErr      error
	}{
		{name: "oauth account has no password", loginPass: "anything", wantErr: errs.ErrorWrongPassword},
		{name: "wrong password", passwordHash: "hashed", loginPass: "wrong", wantErr: errs.ErrorWrongPassword},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			ctx := context.Background()
			repo := repomocks.NewMockUserRepository(ctrl)
			service := newUserServiceWithMocks(repo, nil, nil, nil, nil, nil, nil)
			user := testUser(uuid.New(), entity.UserRoleRegular)
			if testCase.passwordHash == "hashed" {
				hash, err := hasher.HashStr("correct")
				if err != nil {
					t.Fatalf("hash password: %v", err)
				}
				user.Password = hash
			}

			repo.EXPECT().GetByEmail(ctx, "driver@parkly.local").Return(user, nil)

			_, err := service.Login(ctx, "driver@parkly.local", testCase.loginPass, "device")
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
		})
	}
}

func (s *UserApplicationSuite) TestLoginOrCreateOAuthUserUsesLinkedProvider(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	refreshTokens := repomocks.NewMockRefreshTokenRepository(ctrl)
	oauth := repomocks.NewMockOAuthProviderRepository(ctrl)
	cache := repomocks.NewMockUserCache(ctrl)
	service := newUserServiceWithMocks(repo, refreshTokens, oauth, cache, nil, nil, nil)
	userID := uuid.New()
	deviceID := "device-1"

	oauth.EXPECT().FindUserByProvider(ctx, "google", "provider-user").Return(userID, nil)
	cache.EXPECT().GetByID(ctx, userID).Return(testUser(userID, entity.UserRoleRegular), nil)
	refreshTokens.EXPECT().Create(ctx, userID, gomock.Any(), deviceID, gomock.Any()).Return(nil)
	refreshTokens.EXPECT().RevokeByUserDevice(ctx, userID, deviceID).Return(nil)

	result, err := service.LoginOrCreateOAuthUser(ctx, "google", "provider-user", "driver@parkly.local", "Driver", "User", deviceID)
	if err != nil {
		t.Fatalf("LoginOrCreateOAuthUser returned error: %v", err)
	}
	if result.UserID != userID {
		t.Fatalf("expected linked user %s, got %s", userID, result.UserID)
	}
}

func (s *UserApplicationSuite) TestLoginOrCreateOAuthUserLinksExistingEmail(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	refreshTokens := repomocks.NewMockRefreshTokenRepository(ctrl)
	oauth := repomocks.NewMockOAuthProviderRepository(ctrl)
	service := newUserServiceWithMocks(repo, refreshTokens, oauth, nil, nil, nil, nil)
	userID := uuid.New()
	deviceID := "device-1"
	existing := testUser(userID, entity.OwnerRole)

	oauth.EXPECT().FindUserByProvider(ctx, "google", "provider-user").Return(uuid.Nil, repoerrs.ErrUserNotFoundByOAuthProvider)
	repo.EXPECT().GetByEmail(ctx, existing.Email).Return(existing, nil)
	oauth.EXPECT().Link(ctx, userID, "google", "provider-user").Return(nil)
	refreshTokens.EXPECT().Create(ctx, userID, gomock.Any(), deviceID, gomock.Any()).Return(nil)
	refreshTokens.EXPECT().RevokeByUserDevice(ctx, userID, deviceID).Return(nil)

	result, err := service.LoginOrCreateOAuthUser(ctx, "google", "provider-user", existing.Email, "Driver", "User", deviceID)
	if err != nil {
		t.Fatalf("LoginOrCreateOAuthUser returned error: %v", err)
	}
	if result.UserID != userID || result.Role != string(entity.OwnerRole) {
		t.Fatalf("unexpected auth result: %+v", result)
	}
}

func (s *UserApplicationSuite) TestLoginOrCreateOAuthUserCreatesMissingUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	refreshTokens := repomocks.NewMockRefreshTokenRepository(ctrl)
	oauth := repomocks.NewMockOAuthProviderRepository(ctrl)
	service := newUserServiceWithMocks(repo, refreshTokens, oauth, nil, nil, nil, nil)
	userID := uuid.New()
	deviceID := "device-1"

	oauth.EXPECT().FindUserByProvider(ctx, "google", "provider-user").Return(uuid.Nil, repoerrs.ErrUserNotFoundByOAuthProvider)
	repo.EXPECT().GetByEmail(ctx, "driver@parkly.local").Return(nil, repoerrs.ErrUserNotFound)
	repo.EXPECT().Create(ctx, gomock.Any()).Return(userID, nil)
	oauth.EXPECT().Link(ctx, userID, "google", "provider-user").Return(nil)
	refreshTokens.EXPECT().Create(ctx, userID, gomock.Any(), deviceID, gomock.Any()).Return(nil)
	refreshTokens.EXPECT().RevokeByUserDevice(ctx, userID, deviceID).Return(nil)

	result, err := service.LoginOrCreateOAuthUser(ctx, "google", "provider-user", "driver@parkly.local", "Driver", "User", deviceID)
	if err != nil {
		t.Fatalf("LoginOrCreateOAuthUser returned error: %v", err)
	}
	if result.UserID != userID {
		t.Fatalf("expected new user %s, got %s", userID, result.UserID)
	}
}

func (s *UserApplicationSuite) TestRefreshTokensRotatesSession(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	refreshTokens := repomocks.NewMockRefreshTokenRepository(ctrl)
	cache := repomocks.NewMockUserCache(ctrl)
	service := newUserServiceWithMocks(repo, refreshTokens, nil, cache, nil, nil, nil)
	userID := uuid.New()
	sessionID := uuid.New()
	deviceID := "device-1"
	plainRefresh := "refresh-token"
	hashedRefresh, err := hasher.HashStr(plainRefresh)
	if err != nil {
		t.Fatalf("hash refresh: %v", err)
	}

	refreshTokens.EXPECT().GetActiveSessionsByDeviceID(ctx, deviceID).Return([]entity.Session{
		{ID: sessionID, UserID: userID, DeviceID: deviceID, TokenHash: hashedRefresh},
	}, nil)
	cache.EXPECT().GetByID(ctx, userID).Return(testUser(userID, entity.UserRoleRegular), nil)
	refreshTokens.EXPECT().Create(ctx, userID, gomock.Any(), deviceID, gomock.Any()).Return(nil)
	refreshTokens.EXPECT().RevokeByUserDevice(ctx, userID, deviceID).Return(nil)
	refreshTokens.EXPECT().RevokeByID(ctx, sessionID).Return(nil)

	result, err := service.RefreshTokens(ctx, plainRefresh, deviceID)
	if err != nil {
		t.Fatalf("RefreshTokens returned error: %v", err)
	}
	if result.UserID != userID {
		t.Fatalf("expected user %s, got %s", userID, result.UserID)
	}
}

func (s *UserApplicationSuite) TestRefreshTokensRejectsUnknownSession(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	refreshTokens := repomocks.NewMockRefreshTokenRepository(ctrl)
	service := newUserServiceWithMocks(nil, refreshTokens, nil, nil, nil, nil, nil)
	deviceID := "device-1"

	refreshTokens.EXPECT().GetActiveSessionsByDeviceID(ctx, deviceID).Return(nil, nil)

	_, err := service.RefreshTokens(ctx, "missing-refresh", deviceID)
	if !errors.Is(err, errs.ErrorValidationFailed) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func (s *UserApplicationSuite) TestLogoutRevokesResolvedRefreshToken(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	refreshTokens := repomocks.NewMockRefreshTokenRepository(ctrl)
	service := newUserServiceWithMocks(nil, refreshTokens, nil, nil, nil, nil, nil)
	userID := uuid.New()
	sessionID := uuid.New()
	deviceID := "device-1"
	plainRefresh := "refresh-token"
	hashedRefresh, err := hasher.HashStr(plainRefresh)
	if err != nil {
		t.Fatalf("hash refresh: %v", err)
	}

	refreshTokens.EXPECT().GetActiveSessionsByDeviceID(ctx, deviceID).Return([]entity.Session{
		{ID: sessionID, UserID: userID, DeviceID: deviceID, TokenHash: hashedRefresh},
	}, nil)
	refreshTokens.EXPECT().RevokeByID(ctx, sessionID).Return(nil)

	if err := service.Logout(ctx, plainRefresh, deviceID); err != nil {
		t.Fatalf("Logout returned error: %v", err)
	}
}

func (s *UserApplicationSuite) TestLogoutNoopsWhenRefreshTokenMissingOrUnknown(t *testing.T) {
	testCases := []struct {
		name         string
		refresh      string
		deviceID     string
		expectLookup bool
	}{
		{name: "missing refresh token", deviceID: "device-1"},
		{name: "missing device id", refresh: "refresh-token"},
		{name: "unknown refresh token", refresh: "refresh-token", deviceID: "device-1", expectLookup: true},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			ctx := context.Background()
			refreshTokens := repomocks.NewMockRefreshTokenRepository(ctrl)
			service := newUserServiceWithMocks(nil, refreshTokens, nil, nil, nil, nil, nil)
			if testCase.expectLookup {
				refreshTokens.EXPECT().GetActiveSessionsByDeviceID(ctx, testCase.deviceID).Return(nil, nil)
			}

			if err := service.Logout(ctx, testCase.refresh, testCase.deviceID); err != nil {
				t.Fatalf("Logout returned error: %v", err)
			}
		})
	}
}

func (s *UserApplicationSuite) TestGetUserByIDUsesRepositoryOnCacheMiss(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	cache := repomocks.NewMockUserCache(ctrl)
	service := newUserServiceWithMocks(repo, nil, nil, cache, nil, nil, nil)
	userID := uuid.New()
	user := testUser(userID, entity.OwnerRole)

	cache.EXPECT().GetByID(ctx, userID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(user, nil)
	cache.EXPECT().SetUser(ctx, user).Return(nil)

	result, err := service.GetUserByID(ctx, userID)
	if err != nil {
		t.Fatalf("GetUserByID returned error: %v", err)
	}
	if result.ID != userID {
		t.Fatalf("expected user %s, got %s", userID, result.ID)
	}
}

func (s *UserApplicationSuite) TestGetUsersAndCountUsers(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	service := newUserServiceWithMocks(repo, nil, nil, nil, nil, nil, nil)
	userID := uuid.New()
	filter := &dto.UserFilter{SearchQuery: stringPtr("driver@parkly.local")}

	repo.EXPECT().GetAll(ctx, filter, uint64(20), uint64(0)).Return([]*entity.User{testUser(userID, entity.OwnerRole)}, nil)
	repo.EXPECT().Count(ctx).Return(int64(1), nil)

	users, err := service.GetUsers(ctx, filter, 20, 0)
	if err != nil {
		t.Fatalf("GetUsers returned error: %v", err)
	}
	if len(users) != 1 || users[0].ID != userID {
		t.Fatalf("unexpected users: %+v", users)
	}
	count, err := service.CountUsers(ctx)
	if err != nil {
		t.Fatalf("CountUsers returned error: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected user count 1, got %d", count)
	}
}

func (s *UserApplicationSuite) TestUpdateNameInvalidatesUserCache(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	cache := repomocks.NewMockUserCache(ctrl)
	service := newUserServiceWithMocks(repo, nil, nil, cache, nil, nil, nil)
	userID := uuid.New()

	repo.EXPECT().UpdateName(ctx, entity.UserID(userID), "Ava", "Stone").Return(nil)
	cache.EXPECT().DeleteUser(ctx, userID).Return(nil)

	if err := service.UpdateName(ctx, userID, "Ava", "Stone"); err != nil {
		t.Fatalf("UpdateName returned error: %v", err)
	}
}

func (s *UserApplicationSuite) TestUpdateRoleValidatesAndInvalidatesUserCache(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	cache := repomocks.NewMockUserCache(ctrl)
	service := newUserServiceWithMocks(repo, nil, nil, cache, nil, nil, nil)
	userID := uuid.New()

	repo.EXPECT().UpdateRole(ctx, entity.UserID(userID), entity.OwnerRole).Return(nil)
	cache.EXPECT().DeleteUser(ctx, userID).Return(nil)

	if err := service.UpdateRole(ctx, userID, string(entity.OwnerRole)); err != nil {
		t.Fatalf("UpdateRole returned error: %v", err)
	}

	if err := service.UpdateRole(ctx, userID, "bad"); !errors.Is(err, errs.ErrorValidationFailed) {
		t.Fatalf("expected validation error for bad role, got %v", err)
	}
}

func (s *UserApplicationSuite) TestUpdatePasswordHashesAndInvalidatesUserCache(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	cache := repomocks.NewMockUserCache(ctrl)
	service := newUserServiceWithMocks(repo, nil, nil, cache, nil, nil, nil)
	userID := uuid.New()

	repo.EXPECT().
		UpdatePassword(ctx, entity.UserID(userID), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ entity.UserID, hashed string) error {
			if !hasher.CheckStr("Str0ng-Parkly-Password-2026", hashed) {
				t.Fatal("expected hashed password to match original password")
			}
			return nil
		})
	cache.EXPECT().DeleteUser(ctx, userID).Return(nil)

	if err := service.UpdatePassword(ctx, userID, "Str0ng-Parkly-Password-2026"); err != nil {
		t.Fatalf("UpdatePassword returned error: %v", err)
	}
}

func (s *UserApplicationSuite) TestUploadWithFilePersistsAvatar(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	cache := repomocks.NewMockUserCache(ctrl)
	objectStore := repomocks.NewMockUserObjectStore(ctrl)
	service := newUserServiceWithMocks(repo, nil, nil, cache, nil, nil, objectStore)
	userID := uuid.New()

	objectStore.EXPECT().UploadFile(ctx, gomock.Any(), "image/jpeg", gomock.Any()).Return(nil)
	repo.EXPECT().
		UpdateAvatar(ctx, entity.UserID(userID), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ entity.UserID, photo *entity.Photo) error {
			if photo.ContentType != "image/jpeg" || photo.StorageKey == "" {
				t.Fatalf("unexpected avatar photo: %+v", photo)
			}
			return nil
		})
	cache.EXPECT().DeleteUser(ctx, userID).Return(nil)

	if err := service.UploadWithFile(ctx, userID, "image/jpeg", bytes.NewBufferString("jpg")); err != nil {
		t.Fatalf("UploadWithFile returned error: %v", err)
	}
}

func (s *UserApplicationSuite) TestUploadURLCreatesPresignedAvatarLink(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	objectStore := repomocks.NewMockUserObjectStore(ctrl)
	service := newUserServiceWithMocks(nil, nil, nil, nil, nil, nil, objectStore)
	userID := uuid.New()

	objectStore.EXPECT().CreateUploadLink(ctx, "image/png", gomock.Any()).Return("https://upload.parkly.test", nil)

	url, err := service.UploadURL(ctx, userID, "image/png")
	if err != nil {
		t.Fatalf("UploadURL returned error: %v", err)
	}
	if url == "" {
		t.Fatal("expected upload url")
	}
}

func (s *UserApplicationSuite) TestAvatarUploadsRejectUnsupportedContentTypes(t *testing.T) {
	service := newUserServiceWithMocks(nil, nil, nil, nil, nil, nil, nil)
	userID := uuid.New()
	testCases := []struct {
		name string
		run  func() error
	}{
		{name: "upload file", run: func() error {
			return service.UploadWithFile(context.Background(), userID, "image/tiff", bytes.NewBufferString("tiff"))
		}},
		{name: "upload url", run: func() error {
			_, err := service.UploadURL(context.Background(), userID, "image/tiff")
			return err
		}},
		{name: "confirm", run: func() error { return service.ConfirmAvatarUpload(context.Background(), userID, "image/tiff") }},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.run()
			if !errors.Is(err, errs.ErrorValidationFailed) {
				t.Fatalf("expected validation error, got %v", err)
			}
		})
	}
}

func (s *UserApplicationSuite) TestConfirmAvatarUploadPersistsMetadata(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	cache := repomocks.NewMockUserCache(ctrl)
	service := newUserServiceWithMocks(repo, nil, nil, cache, nil, nil, nil)
	userID := uuid.New()

	repo.EXPECT().UpdateAvatar(ctx, entity.UserID(userID), gomock.Any()).Return(nil)
	cache.EXPECT().DeleteUser(ctx, userID).Return(nil)

	if err := service.ConfirmAvatarUpload(ctx, userID, "image/webp"); err != nil {
		t.Fatalf("ConfirmAvatarUpload returned error: %v", err)
	}
}

func (s *UserApplicationSuite) TestDownloadAvatarURLMapsMissingAvatar(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	service := newUserServiceWithMocks(repo, nil, nil, nil, nil, nil, nil)
	userID := uuid.New()

	repo.EXPECT().GetAvatarPhoto(ctx, entity.UserID(userID)).Return(nil, repoerrs.ErrPhotoNotFound)

	_, err := service.DownloadAvatarURL(ctx, userID)
	if !errors.Is(err, errs.ErrorAvatarNotFound) {
		t.Fatalf("expected avatar-not-found error, got %v", err)
	}
}

func (s *UserApplicationSuite) TestDownloadAvatarURLReturnsPresignedURL(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	objectStore := repomocks.NewMockUserObjectStore(ctrl)
	service := newUserServiceWithMocks(repo, nil, nil, nil, nil, nil, objectStore)
	userID := uuid.New()
	photo := &entity.Photo{ID: uuid.New(), ContentType: "image/jpeg", StorageKey: "users/avatar.jpg"}

	repo.EXPECT().GetAvatarPhoto(ctx, entity.UserID(userID)).Return(photo, nil)
	objectStore.EXPECT().CreateDownloadLink(ctx, photo.StorageKey).Return("https://download.parkly.test", nil)

	url, err := service.DownloadAvatarURL(ctx, userID)
	if err != nil {
		t.Fatalf("DownloadAvatarURL returned error: %v", err)
	}
	if url == "" {
		t.Fatal("expected avatar download url")
	}
}

func (s *UserApplicationSuite) TestDownloadAvatarFileDownloadsAndOpensTempFile(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	objectStore := repomocks.NewMockUserObjectStore(ctrl)
	service := newUserServiceWithMocks(repo, nil, nil, nil, nil, nil, objectStore)
	userID := uuid.New()
	photo := &entity.Photo{ID: uuid.New(), ContentType: "image/jpeg", StorageKey: "users/avatar.jpg"}

	repo.EXPECT().GetAvatarPhoto(ctx, entity.UserID(userID)).Return(photo, nil)
	objectStore.EXPECT().
		DownloadFile(ctx, photo.StorageKey, gomock.Any()).
		DoAndReturn(func(_ context.Context, _ string, downloadTo string) error {
			return os.WriteFile(downloadTo, []byte("avatar"), 0o600)
		})

	body, contentType, err := service.DownloadAvatarFile(ctx, userID)
	if err != nil {
		t.Fatalf("DownloadAvatarFile returned error: %v", err)
	}
	defer body.Close()
	if contentType != photo.ContentType {
		t.Fatalf("expected content type %s, got %s", photo.ContentType, contentType)
	}
}

func (s *UserApplicationSuite) TestDownloadAvatarFileMapsErrorBranches(t *testing.T) {
	testCases := []struct {
		name     string
		repoErr  error
		storeErr error
		wantErr  error
	}{
		{name: "missing avatar", repoErr: repoerrs.ErrPhotoNotFound, wantErr: errs.ErrorAvatarNotFound},
		{name: "object store failure", storeErr: errors.New("download failed"), wantErr: errs.ErrorInternal},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			ctx := context.Background()
			repo := repomocks.NewMockUserRepository(ctrl)
			objectStore := repomocks.NewMockUserObjectStore(ctrl)
			service := newUserServiceWithMocks(repo, nil, nil, nil, nil, nil, objectStore)
			userID := uuid.New()
			photo := &entity.Photo{ID: uuid.New(), ContentType: "image/jpeg", StorageKey: "users/avatar.jpg"}

			if testCase.repoErr != nil {
				repo.EXPECT().GetAvatarPhoto(ctx, entity.UserID(userID)).Return(nil, testCase.repoErr)
			} else {
				repo.EXPECT().GetAvatarPhoto(ctx, entity.UserID(userID)).Return(photo, nil)
				objectStore.EXPECT().DownloadFile(ctx, photo.StorageKey, gomock.Any()).Return(testCase.storeErr)
			}

			body, _, err := service.DownloadAvatarFile(ctx, userID)
			if body != nil {
				_ = body.Close()
			}
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
		})
	}
}

func (s *UserApplicationSuite) TestDeleteUserInvalidatesRelatedCaches(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	refreshTokens := repomocks.NewMockRefreshTokenRepository(ctrl)
	cache := repomocks.NewMockUserCache(ctrl)
	parkingCache := repomocks.NewMockUserParkingCache(ctrl)
	bookingCache := repomocks.NewMockUserBookingCache(ctrl)
	service := newUserServiceWithMocks(repo, refreshTokens, nil, cache, parkingCache, bookingCache, nil)
	userID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()

	refreshTokens.EXPECT().RevokeAllForUser(ctx, userID).Return(nil)
	repo.EXPECT().
		DeleteCascade(ctx, entity.UserID(userID), false).
		Return(&dto.DeleteUserResult{
			ParkingIDs: []uuid.UUID{parkingID},
			DeletedBookings: []dto.DeletedBookingRef{
				{BookingID: bookingID, UserID: userID},
			},
		}, nil)
	cache.EXPECT().DeleteUser(ctx, userID).Return(nil)
	parkingCache.EXPECT().InvalidateParking(ctx, parkingID, userID).Return(nil)
	bookingCache.EXPECT().InvalidateBooking(ctx, bookingID, userID).Return(nil)

	if err := service.DeleteUser(ctx, userID); err != nil {
		t.Fatalf("DeleteUser returned error: %v", err)
	}
}

func (s *UserApplicationSuite) TestAdminDeleteUserPassesCascadeOption(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockUserRepository(ctrl)
	refreshTokens := repomocks.NewMockRefreshTokenRepository(ctrl)
	cache := repomocks.NewMockUserCache(ctrl)
	service := newUserServiceWithMocks(repo, refreshTokens, nil, cache, nil, nil, nil)
	userID := uuid.New()

	refreshTokens.EXPECT().RevokeAllForUser(ctx, userID).Return(nil)
	repo.EXPECT().DeleteCascade(ctx, entity.UserID(userID), true).Return(&dto.DeleteUserResult{}, nil)
	cache.EXPECT().DeleteUser(ctx, userID).Return(nil)

	if err := service.AdminDeleteUser(ctx, userID, true); err != nil {
		t.Fatalf("AdminDeleteUser returned error: %v", err)
	}
}
