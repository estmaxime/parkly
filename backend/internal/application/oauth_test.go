package application_test

import (
	"context"
	"errors"
	"testing"

	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestOAuthUserService_LoginOrCreateOAuthUser_ExistingProviderUser(t *testing.T) {
	t.Parallel()

	d := newUserDeps(t)
	user := validOAuthUserEntity(t, entity.OwnerRole)
	userID := user.ID.UUID()

	gomock.InOrder(
		d.oauthRepo.EXPECT().
			FindUserByProvider(gomock.Any(), "google", "google-user-42").
			Return(userID, nil),
		d.cache.EXPECT().GetByID(gomock.Any(), userID).Return(user, nil),
	)
	expectIssueAuthResult(t, d, userID, "device-oauth-1")

	result, err := d.svc.LoginOrCreateOAuthUser(
		context.Background(), "google", "google-user-42", "john@example.com", "John", "Doe", "device-oauth-1",
	)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, userID, result.UserID)
	assert.Equal(t, string(entity.OwnerRole), result.Role)
}

func TestOAuthUserService_LoginOrCreateOAuthUser_CreatesNewUser(t *testing.T) {
	t.Parallel()

	d := newUserDeps(t)
	newUserID := uuid.New()

	gomock.InOrder(
		d.oauthRepo.EXPECT().
			FindUserByProvider(gomock.Any(), "google", "google-user-new").
			Return(uuid.Nil, repoerrs.ErrUserNotFoundByOAuthProvider),
		d.repo.EXPECT().GetByEmail(gomock.Any(), "new.user@example.com").Return(nil, repoerrs.ErrUserNotFound),
		d.repo.EXPECT().
			Create(gomock.Any(), gomock.Cond(func(u *entity.User) bool {
				return u.Firstname == "New" &&
					u.Lastname == "User" &&
					u.Email == "new.user@example.com" &&
					u.Password == "" &&
					u.Role == entity.UserRoleRegular
			})).
			Return(newUserID, nil),
		d.oauthRepo.EXPECT().Link(gomock.Any(), newUserID, "google", "google-user-new").Return(nil),
	)
	expectIssueAuthResult(t, d, newUserID, "device-oauth-2")

	result, err := d.svc.LoginOrCreateOAuthUser(
		context.Background(), "google", "google-user-new", "new.user@example.com", "New", "User", "device-oauth-2",
	)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, newUserID, result.UserID)
	assert.Equal(t, string(entity.UserRoleRegular), result.Role)
}

func TestOAuthUserService_LoginOrCreateOAuthUser_InvalidOAuthProfile(t *testing.T) {
	t.Parallel()

	d := newUserDeps(t)

	d.oauthRepo.EXPECT().
		FindUserByProvider(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(uuid.Nil, repoerrs.ErrUserNotFoundByOAuthProvider)
	d.repo.EXPECT().
		GetByEmail(gomock.Any(), gomock.Any()).
		Return(nil, repoerrs.ErrUserNotFound)

	_, err := d.svc.LoginOrCreateOAuthUser(
		context.Background(), "google", "google-user-bad", "bad@example.com", "", "User", "device-oauth-3",
	)
	require.Error(t, err)

	var appErr *apperrs.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, "failed to create OAuth user", appErr.Message)
	assert.ErrorIs(t, appErr.Err, apperrs.ErrorValidationFailed)
}

func TestOAuthUserService_LoginOrCreateOAuthUser_LinkFailure(t *testing.T) {
	t.Parallel()

	d := newUserDeps(t)
	user := validUserEntity(t, entity.UserRoleRegular)

	d.oauthRepo.EXPECT().
		FindUserByProvider(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(uuid.Nil, repoerrs.ErrUserNotFoundByOAuthProvider)
	d.repo.EXPECT().GetByEmail(gomock.Any(), gomock.Any()).Return(user, nil)
	d.oauthRepo.EXPECT().
		Link(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(errors.New("link failed"))

	_, err := d.svc.LoginOrCreateOAuthUser(
		context.Background(), "google", "google-user-link", "john@example.com", "John", "Doe", "device-oauth-4",
	)
	require.Error(t, err)

	var appErr *apperrs.AppError
	require.ErrorAs(t, err, &appErr)
	assert.ErrorIs(t, appErr.Err, apperrs.ErrorInternal)
}

func TestOAuthUserService_LoginOrCreateOAuthUser_FindProviderFailure(t *testing.T) {
	t.Parallel()

	d := newUserDeps(t)
	d.oauthRepo.EXPECT().
		FindUserByProvider(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(uuid.Nil, errors.New("oauth lookup failed"))

	_, err := d.svc.LoginOrCreateOAuthUser(
		context.Background(), "google", "google-user-fail", "john@example.com", "John", "Doe", "device-oauth-5",
	)
	require.Error(t, err)

	var appErr *apperrs.AppError
	require.ErrorAs(t, err, &appErr)
	assert.ErrorIs(t, appErr.Err, apperrs.ErrorInternal)
}
