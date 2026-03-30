package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/PureTeamLead/parkly/internal/infrastructure/token"
	"github.com/PureTeamLead/parkly/pkg/hasher"
	mailValidator "github.com/badoux/checkmail"
	pswdValidator "github.com/go-passwd/validator"
	"github.com/google/uuid"
)

type UserRepository interface {
	Create(ctx context.Context, user *entities.User) (uuid.UUID, error)
	GetByID(ctx context.Context, userID entities.UserID) (*entities.User, error)
	GetAll(ctx context.Context, filter *dto.UserFilter, limit, offset uint64) ([]*entities.User, error)
	UpdateName(ctx context.Context, userID entities.UserID, firstName, lastName string) error
	UpdateAvatar(ctx context.Context, userID entities.UserID, newAvatar []byte) error
	UpdatePassword(ctx context.Context, userID entities.UserID, newPassword string) error
	Delete(ctx context.Context, userID entities.UserID) error
	GetByEmail(ctx context.Context, email string) (*entities.User, error)
}

type UserCache interface {
	SetUser(ctx context.Context, user *entities.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, userID uuid.UUID, token string, deviceID string, expiresAt time.Time) error
	GetActiveSessionsByDeviceID(ctx context.Context, deviceID string) ([]entities.Session, error)
	RevokeByID(ctx context.Context, id uuid.UUID) error
	RevokeAllForUser(ctx context.Context, userID uuid.UUID) error
	RevokeByUserDevice(ctx context.Context, userID uuid.UUID, deviceID string) error
}

type OAuthProviderRepository interface {
	FindUserByProvider(ctx context.Context, provider, providerUserID string) (uuid.UUID, error)
	Link(ctx context.Context, userID uuid.UUID, provider, providerUserID string) error
}

type userService struct {
	repo                 UserRepository
	cache                UserCache
	refreshTokenRepo     RefreshTokenRepository
	oauthProviderRepo    OAuthProviderRepository
	signingKey           []byte
	accessTokenDuration  time.Duration
	refreshTokenDuration time.Duration
}

func NewUserService(
	repo UserRepository,
	refreshTokenRepo RefreshTokenRepository,
	oauthProviderRepo OAuthProviderRepository,
	cache UserCache,
	signingKey string,
	accessTokenDuration time.Duration,
	refreshTokenDuration time.Duration,
) *userService {
	return &userService{
		repo:                 repo,
		refreshTokenRepo:     refreshTokenRepo,
		cache:                cache,
		oauthProviderRepo:    oauthProviderRepo,
		signingKey:           []byte(signingKey),
		accessTokenDuration:  accessTokenDuration,
		refreshTokenDuration: refreshTokenDuration,
	}
}

func (s *userService) Register(ctx context.Context, firstname, lastname, password, email, role, deviceID string) (*dto.AuthResult, error) {
	const op = "userService.Register"

	if err := validateEmail(email); err != nil {
		return nil, errs.NewAppError("email validation failed", errs.ErrorValidationFailed, err)
	}

	if err := validatePassword(password); err != nil {
		return nil, errs.NewAppError("password validation failed", errs.ErrorValidationFailed, err)
	}

	hashed, err := hasher.HashStr(password)
	if err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: hash password", op), err)
	}

	userRole, err := entities.NewUserRoleFromString(role)
	if err != nil {
		return nil, errs.NewAppError("invalid user role", errs.ErrorValidationFailed, err)
	}

	user, err := entities.NewUser(firstname, lastname, hashed, email, userRole)
	if err != nil {
		return nil, errs.NewAppError("failed to validate user", errs.ErrorValidationFailed, err)
	}

	id, err := s.repo.Create(ctx, user)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	user, err = s.repo.GetByID(ctx, entities.UserID(id))
	if err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: get created user", op), err)
	}

	authResult, err := s.issueAuthResult(ctx, id, user.Role, deviceID)
	if err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: generate tokens", op), err)
	}

	return authResult, nil
}

func (s *userService) Login(ctx context.Context, email, password, deviceID string) (*dto.AuthResult, error) {
	const op = "userService.Login"

	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if user.Password == "" {
		return nil, errs.ErrWrongPassword("this account uses OAuth login, password login not available")
	}

	if !hasher.CheckStr(password, user.Password) {
		return nil, errs.ErrWrongPassword("provided password does not match")
	}

	authResult, err := s.issueAuthResult(ctx, user.ID.UUID(), user.Role, deviceID)
	if err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: generate tokens", op), err)
	}

	return authResult, nil
}

func (s *userService) LoginOrCreateOAuthUser(ctx context.Context, provider, providerUserID, email, firstname, lastname, deviceID string) (*dto.AuthResult, error) {
	const op = "userService.LoginOrCreateOAuthUser"

	userID, err := s.oauthProviderRepo.FindUserByProvider(ctx, provider, providerUserID)
	if err == nil {
		var user *entities.User
		user, err = s.repo.GetByID(ctx, entities.UserID(userID))
		if err != nil {
			return nil, errs.MapRepoError(err)
		}
		return s.issueAuthResult(ctx, userID, user.Role, deviceID)
	}
	if !errors.Is(err, repoerrs.ErrUserNotFoundByOAuthProvider) {
		return nil, errs.EnsureAppError(fmt.Sprintf("%s: find user by provider", op), err)
	}

	existingUser, err := s.repo.GetByEmail(ctx, email)
	if err == nil {
		if linkErr := s.oauthProviderRepo.Link(ctx, existingUser.ID.UUID(), provider, providerUserID); linkErr != nil {
			return nil, errs.ErrInternal(fmt.Sprintf("%s: link oauth provider", op), linkErr)
		}
		return s.issueAuthResult(ctx, existingUser.ID.UUID(), existingUser.Role, deviceID)
	}
	if !errors.Is(err, repoerrs.ErrUserNotFound) {
		return nil, errs.MapRepoError(err)
	}

	user, err := entities.NewOAuthUser(firstname, lastname, email, entities.UserRoleRegular)
	if err != nil {
		return nil, errs.NewAppError("failed to create OAuth user", errs.ErrorValidationFailed, err)
	}

	newID, err := s.repo.Create(ctx, user)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if linkErr := s.oauthProviderRepo.Link(ctx, newID, provider, providerUserID); linkErr != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: link oauth provider", op), linkErr)
	}

	return s.issueAuthResult(ctx, newID, entities.UserRoleRegular, deviceID)
}

func (s *userService) RefreshTokens(ctx context.Context, refreshToken, deviceID string) (*dto.AuthResult, error) {
	const op = "userService.RefreshTokens"

	session, err := s.resolveRefreshToken(ctx, refreshToken, deviceID)
	if err != nil {
		return nil, errs.NewAppError("invalid or expired refresh token", errs.ErrorValidationFailed, err)
	}

	if err = s.refreshTokenRepo.RevokeByID(ctx, session.ID); err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: revoke old token", op), err)
	}

	user, err := s.repo.GetByID(ctx, entities.UserID(session.UserID))
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	authResult, err := s.issueAuthResult(ctx, user.ID.UUID(), user.Role, deviceID)
	if err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: generate tokens", op), err)
	}

	return authResult, nil
}

func (s *userService) Logout(ctx context.Context, refreshToken, deviceID string) error {
	if refreshToken == "" || deviceID == "" {
		return nil
	}

	tokenRecord, err := s.resolveRefreshToken(ctx, refreshToken, deviceID)
	if err != nil {
		return nil
	}

	if err = s.refreshTokenRepo.RevokeByID(ctx, tokenRecord.ID); err != nil {
		return errs.EnsureAppError("logout failed", err)
	}
	return nil
}

func (s *userService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	_ = s.refreshTokenRepo.RevokeAllForUser(ctx, id)
	if err := s.repo.Delete(ctx, entities.UserID(id)); err != nil {
		return errs.MapRepoError(err)
	}
	if s.cache != nil {
		_ = s.cache.DeleteUser(ctx, id)
	}

	return nil
}

func (s *userService) GetUserByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	if s.cache != nil {
		if cached, err := s.cache.GetByID(ctx, id); err == nil {
			return cached, nil
		}
	}

	user, err := s.repo.GetByID(ctx, entities.UserID(id))
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	if s.cache != nil {
		_ = s.cache.SetUser(ctx, user)
	}
	return user, nil
}

func (s *userService) GetUsers(ctx context.Context, filter *dto.UserFilter, limit, offset uint64) ([]*entities.User, error) {
	users, err := s.repo.GetAll(ctx, filter, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	return users, nil
}

func (s *userService) UpdateName(ctx context.Context, id uuid.UUID, firstname, lastname string) error {
	user, err := s.repo.GetByID(ctx, entities.UserID(id))
	if err != nil {
		return errs.MapRepoError(err)
	}

	if err = user.UpdateFirstname(firstname); err != nil {
		return errs.NewAppError("invalid firstname", errs.ErrorValidationFailed, err)
	}

	if err = user.UpdateLastname(lastname); err != nil {
		return errs.NewAppError("invalid lastname", errs.ErrorValidationFailed, err)
	}

	if s.cache != nil {
		_ = s.cache.DeleteUser(ctx, id)
	}
	return nil
}

func (s *userService) UpdateAvatar(ctx context.Context, id uuid.UUID, newAvatar []byte) error {
	user, err := s.repo.GetByID(ctx, entities.UserID(id))
	if err != nil {
		return errs.MapRepoError(err)
	}

	user.UpdateAvatar(newAvatar)

	if err = s.repo.UpdateAvatar(ctx, entities.UserID(id), newAvatar); err != nil {
		return errs.MapRepoError(err)
	}

	if s.cache != nil {
		_ = s.cache.DeleteUser(ctx, id)
	}
	return nil
}

func (s *userService) issueAuthResult(ctx context.Context, userID uuid.UUID, role entities.UserRole, deviceID string) (*dto.AuthResult, error) {
	tokens, err := s.generateTokenPair(ctx, userID, role, deviceID)
	if err != nil {
		return nil, err
	}

	return &dto.AuthResult{
		TokenPair: *tokens,
		UserID:    userID,
		Role:      string(role),
	}, nil
}

func (s *userService) generateTokenPair(ctx context.Context, userID uuid.UUID, role entities.UserRole, deviceID string) (*dto.TokenPair, error) {
	accessToken, err := token.GenerateAccessToken(userID, string(role), s.signingKey, s.accessTokenDuration)
	if err != nil {
		return nil, fmt.Errorf("generateTokenPair: access token: %w", err)
	}

	if err = s.refreshTokenRepo.RevokeByUserDevice(ctx, userID, deviceID); err != nil {
		return nil, fmt.Errorf("generateTokenPair: revoke old device token: %w", err)
	}

	refreshToken := token.GenerateRefreshToken()
	hashedRefreshToken, err := hasher.HashStr(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("generateTokenPair: hash refresh token: %w", err)
	}

	expiresAt := time.Now().Add(s.refreshTokenDuration)
	if err = s.refreshTokenRepo.Create(ctx, userID, hashedRefreshToken, deviceID, expiresAt); err != nil {
		return nil, fmt.Errorf("generateTokenPair: store refresh token: %w", err)
	}

	return &dto.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *userService) resolveRefreshToken(ctx context.Context, plainToken, deviceID string) (*entities.Session, error) {
	records, err := s.refreshTokenRepo.GetActiveSessionsByDeviceID(ctx, deviceID)
	if err != nil {
		return nil, errs.EnsureAppError("failed to load active sessions", err)
	}

	for i := range records {
		if hasher.CheckStr(plainToken, records[i].TokenHash) {
			return &records[i], nil
		}
	}

	return nil, errs.ErrInvalidRefreshToken(fmt.Errorf("session token not found"))
}

func validateEmail(email string) error {
	if err := mailValidator.ValidateFormat(email); err != nil {
		return errs.ErrInvalidEmail(err)
	}
	return nil
}

func validatePassword(password string) error {
	passwordValidator := pswdValidator.New(
		pswdValidator.MinLength(8, errs.ErrorLowPasswordLength),
		pswdValidator.CommonPassword(errs.ErrorCommonPassword),
	)
	return passwordValidator.Validate(password)
}
