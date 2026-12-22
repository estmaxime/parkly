package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"time"

	"github.com/estmaxime/parkly/services/shared/auth"

	pswdValidator "github.com/go-passwd/validator"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
	"github.com/estmaxime/parkly/services/user/internal/hasher"
	repoerrs "github.com/estmaxime/parkly/services/user/internal/repository/errs"
	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/service/errs"
)

const (
	// ProviderGoogle is the oauth_providers.provider of Google accounts.
	ProviderGoogle = "google"

	adminFirstName = "Parkly"
	adminLastName  = "Admin"

	minPasswordLength = 8
	// maxPasswordBytes is bcrypt's input limit.
	maxPasswordBytes = 72

	msgWrongCredentials = "The email or password is wrong."
)

var (
	errNothingToUpdate     = errors.New("no field to update")
	errBlankName           = errors.New("blank name")
	errPasswordTooShort    = errors.New("password too short")
	errPasswordTooLong     = errors.New("password longer than 72 bytes")
	errPasswordTooCommon   = errors.New("password too common")
	errInvalidEmail        = errors.New("invalid email address")
	errNotSelfAssignable   = errors.New("role is not self-assignable")
	errGoogleClaimsMissing = errors.New("google id token has no subject or email")
	errGoogleEmailUnproven = errors.New("google has not verified the email address")
)

// Register creates an account with email and password and signs it in on the device.
func (s *UserService) Register(ctx context.Context, in dto.Registration) (*dto.AuthResult, error) {
	const op = "UserService.Register"

	role := in.Role
	if role == "" {
		role = entity.UserRoleRegular.String()
	}

	if err := validateEmail(in.Email); err != nil {
		return nil, err
	}

	if err := validatePassword(in.Password); err != nil {
		return nil, err
	}

	userRole, err := selfAssignableRole(role)
	if err != nil {
		return nil, err
	}

	hashed, err := hasher.HashStr(in.Password)
	if err != nil {
		return nil, errs.ErrInternal(op+": hash password", err)
	}

	user, err := entity.NewUser(in.Firstname, in.Lastname, hashed, in.Email, userRole)
	if err != nil {
		return nil, errs.ErrValidationFailed("The account details are incomplete.", err)
	}

	if err := s.users.Create(ctx, user); err != nil {
		return nil, errs.MapRepoError(err)
	}

	s.counters.registered(ctx, methodPassword)
	s.cacheUser(ctx, user)

	return s.startSession(ctx, user, in.DeviceID)
}

// Login signs a user in with email and password on the device.
func (s *UserService) Login(ctx context.Context, email, password, deviceID string) (*dto.AuthResult, error) {
	result, err := s.login(ctx, email, password, deviceID)
	s.counters.signedIn(ctx, methodPassword, err)

	return result, err
}

func (s *UserService) login(ctx context.Context, email, password, deviceID string) (*dto.AuthResult, error) {
	user, err := s.users.GetByEmail(ctx, email)
	if errors.Is(err, repoerrs.ErrUserNotFound) {
		return nil, errs.ErrWrongPassword(msgWrongCredentials)
	}

	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if user.Password == "" {
		return nil, errs.ErrWrongPassword("This account signs in with Google.")
	}

	if !hasher.CheckStr(password, user.Password) {
		return nil, errs.ErrWrongPassword(msgWrongCredentials)
	}

	return s.startSession(ctx, user, deviceID)
}

// LoginWithGoogle signs a user in with a Google ID token on the device. The
// first sign-in links the Google account to the account with the same email,
// or creates one.
func (s *UserService) LoginWithGoogle(ctx context.Context, idToken, deviceID string) (*dto.AuthResult, error) {
	result, err := s.loginWithGoogle(ctx, idToken, deviceID)
	s.counters.signedIn(ctx, ProviderGoogle, err)

	return result, err
}

func (s *UserService) loginWithGoogle(ctx context.Context, idToken, deviceID string) (*dto.AuthResult, error) {
	identity, err := s.google.Verify(ctx, idToken)
	if err != nil {
		return nil, errs.ErrUnauthenticated("Google rejected the ID token.", err)
	}

	if identity.Subject == "" || identity.Email == "" {
		return nil, errs.ErrUnauthenticated("The Google ID token has no account or email.", errGoogleClaimsMissing)
	}

	if !identity.EmailVerified {
		return nil, errs.ErrValidationFailed("Google hasn't verified this email address.", errGoogleEmailUnproven)
	}

	user, err := s.googleUser(ctx, identity)
	if err != nil {
		return nil, err
	}

	return s.startSession(ctx, user, deviceID)
}

// RefreshTokens exchanges a refresh token for a new token pair. The old
// refresh token stops working, so a token can be used once.
func (s *UserService) RefreshTokens(ctx context.Context, refreshToken, deviceID string) (*dto.AuthResult, error) {
	session, err := s.sessions.FindActive(ctx, hashRefreshToken(refreshToken), deviceID)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	user, err := s.cachedUser(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, errs.ErrorUserNotFound) {
			return nil, errs.ErrInvalidRefreshToken(err)
		}

		return nil, err
	}

	result, next, err := s.newTokens(user, deviceID)
	if err != nil {
		return nil, err
	}

	if err := s.sessions.Rotate(ctx, session.ID, next); err != nil {
		return nil, errs.MapRepoError(err)
	}

	return result, nil
}

// Logout revokes the refresh token. Access tokens already issued stay valid
// until they expire.
func (s *UserService) Logout(ctx context.Context, refreshToken, deviceID string) error {
	session, err := s.sessions.FindActive(ctx, hashRefreshToken(refreshToken), deviceID)
	if err != nil {
		return errs.MapRepoError(err)
	}

	if err := s.sessions.Revoke(ctx, session.ID); err != nil {
		return errs.MapRepoError(err)
	}

	return nil
}

// EnsureAdmin creates the admin account with email and password unless an
// account with that email exists. It runs at startup.
func (s *UserService) EnsureAdmin(ctx context.Context, email, password string) error {
	const op = "UserService.EnsureAdmin"

	_, err := s.users.GetByEmail(ctx, email)
	if err == nil {
		return nil
	}

	if !errors.Is(err, repoerrs.ErrUserNotFound) {
		return fmt.Errorf("%s: look up admin: %w", op, err)
	}

	if err = validatePassword(password); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	hashed, err := hasher.HashStr(password)
	if err != nil {
		return fmt.Errorf("%s: hash password: %w", op, err)
	}

	admin, err := entity.NewUser(adminFirstName, adminLastName, hashed, email, entity.AdminRole)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	err = s.users.Create(ctx, admin)
	if err != nil && !errors.Is(err, repoerrs.ErrEmailAlreadyExists) { // another replica created it first
		return fmt.Errorf("%s: create admin: %w", op, err)
	}

	return nil
}

// googleUser returns the account linked to the Google identity, linking or
// creating one on the first sign-in.
func (s *UserService) googleUser(ctx context.Context, identity *dto.GoogleIdentity) (*entity.User, error) {
	userID, err := s.oauthProviders.FindUserID(ctx, ProviderGoogle, identity.Subject)
	if err == nil {
		return s.cachedUser(ctx, userID)
	}

	if !errors.Is(err, repoerrs.ErrOAuthLinkNotFound) {
		return nil, errs.MapRepoError(err)
	}

	user, err := s.users.GetByEmail(ctx, identity.Email)
	if err != nil && !errors.Is(err, repoerrs.ErrUserNotFound) {
		return nil, errs.MapRepoError(err)
	}

	if err != nil {
		user, err = entity.NewOAuthUser(identity.GivenName, identity.FamilyName, identity.Email, entity.UserRoleRegular)
		if err != nil {
			return nil, errs.ErrValidationFailed("The Google account has no first or last name.", err)
		}

		if err := s.users.Create(ctx, user); err != nil {
			return nil, errs.MapRepoError(err)
		}

		s.counters.registered(ctx, ProviderGoogle)
	}

	if err := s.oauthProviders.Link(ctx, user.ID.UUID(), ProviderGoogle, identity.Subject); err != nil {
		return nil, errs.MapRepoError(err)
	}

	return user, nil
}

// startSession issues a token pair for the user's device, replacing the
// device's previous session.
func (s *UserService) startSession(ctx context.Context, user *entity.User, deviceID string) (*dto.AuthResult, error) {
	result, session, err := s.newTokens(user, deviceID)
	if err != nil {
		return nil, err
	}

	if err := s.sessions.Create(ctx, session); err != nil {
		return nil, errs.MapRepoError(err)
	}

	return result, nil
}

// newTokens signs an access token for the user and draws a refresh token,
// returning the session to store for it.
func (s *UserService) newTokens(user *entity.User, deviceID string) (*dto.AuthResult, *entity.Session, error) {
	accessToken, err := s.tokens.Sign(user.ID.UUID(), auth.Role(user.Role))
	if err != nil {
		return nil, nil, errs.ErrInternal("UserService.newTokens: sign access token", err)
	}

	refreshToken := rand.Text()
	session := entity.NewSession(user.ID.UUID(), deviceID, hashRefreshToken(refreshToken), time.Now().Add(s.refreshTTL))

	return &dto.AuthResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		UserID:       user.ID.UUID(),
		Role:         user.Role.String(),
	}, session, nil
}

// hashRefreshToken returns the hash a refresh token is stored and looked up
// by. The token has 128 random bits, so a fast hash is enough.
func hashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

// selfAssignableRole parses a role a user may pick for themselves.
func selfAssignableRole(role string) (entity.UserRole, error) {
	switch userRole := entity.UserRole(role); userRole {
	case entity.UserRoleRegular, entity.OwnerRole:
		return userRole, nil
	default:
		return "", errs.ErrValidationFailed("The role must be normal_user or parking_owner.", errNotSelfAssignable)
	}
}

func validateEmail(email string) error {
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return errs.ErrValidationFailed("The email address is not valid.", errInvalidEmail)
	}

	return nil
}

func validatePassword(password string) error {
	if len(password) > maxPasswordBytes {
		return errs.ErrValidationFailed("The password must be at most 72 bytes long.", errPasswordTooLong)
	}

	err := pswdValidator.New(
		pswdValidator.MinLength(minPasswordLength, errPasswordTooShort),
		pswdValidator.CommonPassword(errPasswordTooCommon),
	).Validate(password)

	switch {
	case errors.Is(err, errPasswordTooShort):
		return errs.ErrValidationFailed("The password must be at least 8 characters long.", err)
	case errors.Is(err, errPasswordTooCommon):
		return errs.ErrValidationFailed("The password is too common. Choose another one.", err)
	case err != nil:
		return errs.ErrValidationFailed("The password is not allowed.", err)
	default:
		return nil
	}
}
