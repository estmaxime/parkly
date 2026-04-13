package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/application/mocks"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOAuthUserService_LoginOrCreateOAuthUser_ExistingProviderUser(t *testing.T) {
	t.Parallel()

	user := validOAuthUserEntity(t, entity.OwnerRole)
	cacheHit := false
	refreshTokenCreated := false

	oauthRepo := &mocks.FakeOAuthProviderRepo{
		FindUserByProviderFn: func(_ context.Context, provider, providerUserID string) (uuid.UUID, error) {
			assert.Equal(t, "google", provider)
			assert.Equal(t, "google-user-42", providerUserID)
			return user.ID.UUID(), nil
		},
	}
	cache := &mocks.FakeUserCache{
		GetByIDFn: func(_ context.Context, id uuid.UUID) (*entity.User, error) {
			cacheHit = true
			assert.Equal(t, user.ID.UUID(), id)
			return user, nil
		},
	}
	refreshRepo := &mocks.FakeRefreshTokenRepo{
		CreateFn: func(_ context.Context, id uuid.UUID, tokenHash, deviceID string, expiresAt time.Time) error {
			refreshTokenCreated = true
			assert.Equal(t, user.ID.UUID(), id)
			assert.NotEmpty(t, tokenHash)
			assert.Equal(t, "device-oauth-1", deviceID)
			assert.True(t, expiresAt.After(time.Now()))
			return nil
		},
	}

	result, err := newUserService(&mocks.FakeUserRepo{}, refreshRepo, oauthRepo, cache, &mocks.FakeObjectStore{}).
		LoginOrCreateOAuthUser(context.Background(), "google", "google-user-42", "john@example.com", "John", "Doe", "device-oauth-1")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, cacheHit)
	assert.True(t, refreshTokenCreated)
	assert.Equal(t, user.ID.UUID(), result.UserID)
	assert.Equal(t, string(entity.OwnerRole), result.Role)
}

func TestOAuthUserService_LoginOrCreateOAuthUser_CreatesNewUser(t *testing.T) {
	t.Parallel()

	newUserID := uuid.New()
	linkCalled := false
	refreshTokenCreated := false

	repo := &mocks.FakeUserRepo{
		GetByEmailFn: func(_ context.Context, email string) (*entity.User, error) {
			assert.Equal(t, "new.user@example.com", email)
			return nil, repoerrs.ErrUserNotFound
		},
		CreateFn: func(_ context.Context, user *entity.User) (uuid.UUID, error) {
			assert.Equal(t, "New", user.Firstname)
			assert.Equal(t, "User", user.Lastname)
			assert.Equal(t, "new.user@example.com", user.Email)
			assert.Equal(t, "", user.Password)
			assert.Equal(t, entity.UserRoleRegular, user.Role)
			return newUserID, nil
		},
	}
	oauthRepo := &mocks.FakeOAuthProviderRepo{
		FindUserByProviderFn: func(_ context.Context, provider, providerUserID string) (uuid.UUID, error) {
			assert.Equal(t, "google", provider)
			assert.Equal(t, "google-user-new", providerUserID)
			return uuid.Nil, repoerrs.ErrUserNotFoundByOAuthProvider
		},
		LinkFn: func(_ context.Context, userID uuid.UUID, provider, providerUserID string) error {
			linkCalled = true
			assert.Equal(t, newUserID, userID)
			assert.Equal(t, "google", provider)
			assert.Equal(t, "google-user-new", providerUserID)
			return nil
		},
	}
	refreshRepo := &mocks.FakeRefreshTokenRepo{
		CreateFn: func(_ context.Context, id uuid.UUID, tokenHash, deviceID string, expiresAt time.Time) error {
			refreshTokenCreated = true
			assert.Equal(t, newUserID, id)
			assert.NotEmpty(t, tokenHash)
			assert.Equal(t, "device-oauth-2", deviceID)
			assert.True(t, expiresAt.After(time.Now()))
			return nil
		},
	}

	result, err := newUserService(repo, refreshRepo, oauthRepo, &mocks.FakeUserCache{}, &mocks.FakeObjectStore{}).
		LoginOrCreateOAuthUser(context.Background(), "google", "google-user-new", "new.user@example.com", "New", "User", "device-oauth-2")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, linkCalled)
	assert.True(t, refreshTokenCreated)
	assert.Equal(t, newUserID, result.UserID)
	assert.Equal(t, string(entity.UserRoleRegular), result.Role)
}

func TestOAuthUserService_LoginOrCreateOAuthUser_InvalidOAuthProfile(t *testing.T) {
	t.Parallel()

	oauthRepo := &mocks.FakeOAuthProviderRepo{
		FindUserByProviderFn: func(_ context.Context, _, _ string) (uuid.UUID, error) {
			return uuid.Nil, repoerrs.ErrUserNotFoundByOAuthProvider
		},
	}
	repo := &mocks.FakeUserRepo{
		GetByEmailFn: func(_ context.Context, _ string) (*entity.User, error) {
			return nil, repoerrs.ErrUserNotFound
		},
	}

	_, err := newUserService(repo, &mocks.FakeRefreshTokenRepo{}, oauthRepo, &mocks.FakeUserCache{}, &mocks.FakeObjectStore{}).
		LoginOrCreateOAuthUser(context.Background(), "google", "google-user-bad", "bad@example.com", "", "User", "device-oauth-3")
	require.Error(t, err)

	var appErr *apperrs.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, "failed to create OAuth user", appErr.Message)
	assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
}

func TestOAuthUserService_LoginOrCreateOAuthUser_LinkFailure(t *testing.T) {
	t.Parallel()

	user := validUserEntity(t, entity.UserRoleRegular)
	repo := &mocks.FakeUserRepo{
		GetByEmailFn: func(_ context.Context, _ string) (*entity.User, error) {
			return user, nil
		},
	}
	oauthRepo := &mocks.FakeOAuthProviderRepo{
		FindUserByProviderFn: func(_ context.Context, _, _ string) (uuid.UUID, error) {
			return uuid.Nil, repoerrs.ErrUserNotFoundByOAuthProvider
		},
		LinkFn: func(_ context.Context, _ uuid.UUID, _, _ string) error {
			return errors.New("link failed")
		},
	}

	_, err := newUserService(repo, &mocks.FakeRefreshTokenRepo{}, oauthRepo, &mocks.FakeUserCache{}, &mocks.FakeObjectStore{}).
		LoginOrCreateOAuthUser(context.Background(), "google", "google-user-link", "john@example.com", "John", "Doe", "device-oauth-4")
	require.Error(t, err)

	var appErr *apperrs.AppError
	require.ErrorAs(t, err, &appErr)
	assert.ErrorIs(t, appErr.Err, apperrs.ErrorInternal)
}

func TestOAuthUserService_LoginOrCreateOAuthUser_FindProviderFailure(t *testing.T) {
	t.Parallel()

	oauthRepo := &mocks.FakeOAuthProviderRepo{
		FindUserByProviderFn: func(_ context.Context, _, _ string) (uuid.UUID, error) {
			return uuid.Nil, errors.New("oauth lookup failed")
		},
	}

	_, err := newUserService(&mocks.FakeUserRepo{}, &mocks.FakeRefreshTokenRepo{}, oauthRepo, &mocks.FakeUserCache{}, &mocks.FakeObjectStore{}).
		LoginOrCreateOAuthUser(context.Background(), "google", "google-user-fail", "john@example.com", "John", "Doe", "device-oauth-5")
	require.Error(t, err)

	var appErr *apperrs.AppError
	require.ErrorAs(t, err, &appErr)
	assert.ErrorIs(t, appErr.Err, apperrs.ErrorInternal)
}
