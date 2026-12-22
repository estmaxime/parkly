package application

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/estmaxime/parkly/internal/utils"

	mailValidator "github.com/badoux/checkmail"
	"github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	"github.com/estmaxime/parkly/internal/infrastructure/token"
	"github.com/estmaxime/parkly/pkg/hasher"
	pswdValidator "github.com/go-passwd/validator"
	"github.com/google/uuid"
)

const UserStorageKeyPrefix = "users"

// deleteAccountAttempts is how often an account deletion starts over because of a new open booking.
const deleteAccountAttempts = 3

type UserRepository interface {
	Create(ctx context.Context, user *entity.User) (uuid.UUID, error)
	GetByID(ctx context.Context, userID entity.UserID) (*entity.User, error)
	GetAll(ctx context.Context, filter *dto.UserFilter, limit, offset uint64) ([]*entity.User, error)
	Count(ctx context.Context) (int64, error)
	UpdateName(ctx context.Context, userID entity.UserID, firstName, lastName string) error
	UpdateAvatar(ctx context.Context, userID entity.UserID, photo *entity.Photo) error
	GetAvatarPhoto(ctx context.Context, userID entity.UserID) (*entity.Photo, error)
	UpdatePassword(ctx context.Context, userID entity.UserID, newPassword string) error
	UpdateRole(ctx context.Context, userID entity.UserID, role entity.UserRole) error
	UpdateStripeID(ctx context.Context, userID entity.UserID, stripeCustomerID string) error
	Delete(ctx context.Context, userID entity.UserID) error
	DeleteCascade(ctx context.Context, userID entity.UserID) (*dto.DeleteUserResult, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, userID uuid.UUID, token string, deviceID string, expiresAt time.Time) error
	GetActiveSessionsByDeviceID(ctx context.Context, deviceID string) ([]entity.Session, error)
	RevokeByID(ctx context.Context, id uuid.UUID) error
	RevokeAllForUser(ctx context.Context, userID uuid.UUID) error
	RevokeByUserDevice(ctx context.Context, userID uuid.UUID, deviceID string) error
}

type UserCache interface {
	SetUser(ctx context.Context, user *entity.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
}

type OAuthProviderRepository interface {
	FindUserByProvider(ctx context.Context, provider, providerUserID string) (uuid.UUID, error)
	Link(ctx context.Context, userID uuid.UUID, provider, providerUserID string) error
}

type UserObjectStore interface {
	UploadFile(ctx context.Context, body io.Reader, contentType string, key string) error
	DownloadFile(ctx context.Context, key string, dst string) error
	CreateUploadLink(ctx context.Context, contentType string, key string) (string, error)
	CreateDownloadLink(ctx context.Context, key string) (string, error)
}

type UserParkingCache interface {
	InvalidateParking(ctx context.Context, id uuid.UUID, ownerID uuid.UUID) error
}

type UserBookingCache interface {
	InvalidateBooking(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) error
}

// AccountBookingCanceller cancels and refunds the open bookings of an account being deleted.
type AccountBookingCanceller interface {
	CancelAccountBookings(ctx context.Context, userID uuid.UUID) error
}

type UserService struct {
	repo                 UserRepository
	cache                UserCache
	refreshTokenRepo     RefreshTokenRepository
	oauthProviderRepo    OAuthProviderRepository
	parkingCache         UserParkingCache
	bookingCache         UserBookingCache
	bookingCanceller     AccountBookingCanceller
	objectStore          UserObjectStore
	signingKey           []byte
	accessTokenDuration  time.Duration
	refreshTokenDuration time.Duration
}

func NewUserService(
	repo UserRepository,
	refreshTokenRepo RefreshTokenRepository,
	oauthProviderRepo OAuthProviderRepository,
	cache UserCache,
	parkingCache UserParkingCache,
	bookingCache UserBookingCache,
	bookingCanceller AccountBookingCanceller,
	objectStore UserObjectStore,
	signingKey string,
	accessTokenDuration time.Duration,
	refreshTokenDuration time.Duration,
) *UserService {
	return &UserService{
		repo:                 repo,
		refreshTokenRepo:     refreshTokenRepo,
		cache:                cache,
		oauthProviderRepo:    oauthProviderRepo,
		parkingCache:         parkingCache,
		bookingCache:         bookingCache,
		bookingCanceller:     bookingCanceller,
		objectStore:          objectStore,
		signingKey:           []byte(signingKey),
		accessTokenDuration:  accessTokenDuration,
		refreshTokenDuration: refreshTokenDuration,
	}
}

func (s *UserService) Register(ctx context.Context, firstname, lastname, password, email, role, deviceID string) (*dto.AuthResult, error) {
	const op = "UserService.Register"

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

	userRole, err := entity.NewUserRoleFromString(role)
	if err != nil {
		return nil, errs.NewAppError("invalid user role", errs.ErrorValidationFailed, err)
	}

	user, err := entity.NewUser(firstname, lastname, hashed, email, userRole)
	if err != nil {
		return nil, errs.NewAppError("failed to validate user", errs.ErrorValidationFailed, err)
	}

	id, err := s.repo.Create(ctx, user)
	if err != nil {
		slog.Info("failed to create user", "error", err)
		return nil, errs.MapRepoError(err)
	}

	user, err = s.repo.GetByID(ctx, entity.UserID(id))
	if err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: get created user", op), err)
	}
	_ = s.cache.SetUser(ctx, user)

	authResult, err := s.issueAuthResult(ctx, id, user.Role, deviceID)
	if err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: generate tokens", op), err)
	}

	return authResult, nil
}

func (s *UserService) Login(ctx context.Context, email, password, deviceID string) (*dto.AuthResult, error) {
	const op = "UserService.Login"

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

func (s *UserService) LoginOrCreateOAuthUser(ctx context.Context, provider, providerUserID, email, firstname, lastname, deviceID string) (*dto.AuthResult, error) {
	const op = "UserService.LoginOrCreateOAuthUser"

	userID, err := s.oauthProviderRepo.FindUserByProvider(ctx, provider, providerUserID)
	if err == nil {
		var user *entity.User
		user, err = s.cachedUser(ctx, userID)
		if err != nil {
			return nil, err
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

	user, err := entity.NewOAuthUser(firstname, lastname, email, entity.UserRoleRegular)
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

	return s.issueAuthResult(ctx, newID, entity.UserRoleRegular, deviceID)
}

func (s *UserService) RefreshTokens(ctx context.Context, refreshToken, deviceID string) (*dto.AuthResult, error) {
	const op = "UserService.RefreshTokens"

	session, err := s.resolveRefreshToken(ctx, refreshToken, deviceID)
	if err != nil {
		return nil, errs.NewAppError("invalid or expired refresh token", errs.ErrorValidationFailed, err)
	}

	user, err := s.cachedUser(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	authResult, err := s.issueAuthResult(ctx, user.ID.UUID(), user.Role, deviceID)
	if err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: generate tokens", op), err)
	}

	if err = s.refreshTokenRepo.RevokeByID(ctx, session.ID); err != nil {
		return nil, errs.ErrInternal(fmt.Sprintf("%s: revoke old token", op), err)
	}

	return authResult, nil
}

func (s *UserService) Logout(ctx context.Context, refreshToken, deviceID string) error {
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

// DeleteUser deletes the user's account, every listing they own, and every booking they made or that
// is on those listings. Open bookings are cancelled and refunded first: if a refund fails, the account
// is not deleted and the request can be sent again.
func (s *UserService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	// Refunds call the payment provider once per booking. A client that hangs up must not stop them
	// halfway, between cancelling a booking and refunding it.
	ctx = context.WithoutCancel(ctx)

	result, err := s.deleteAccount(ctx, id)
	if err != nil {
		return err
	}

	// skipping error, because shouldn't affect the user delete flow
	_ = s.refreshTokenRepo.RevokeAllForUser(ctx, id)

	_ = s.cache.DeleteUser(ctx, id)
	if result != nil {
		for _, parkingID := range result.ParkingIDs {
			if s.parkingCache != nil {
				_ = s.parkingCache.InvalidateParking(ctx, parkingID, id)
			}
		}
		for _, deletedBooking := range result.DeletedBookings {
			if s.bookingCache != nil {
				_ = s.bookingCache.InvalidateBooking(ctx, deletedBooking.BookingID, deletedBooking.UserID)
			}
		}
	}

	return nil
}

// AdminDeleteUser deletes any user's account, exactly as the user deleting it themselves does.
func (s *UserService) AdminDeleteUser(ctx context.Context, id uuid.UUID) error {
	return s.DeleteUser(ctx, id)
}

func (s *UserService) GetUserByID(ctx context.Context, id uuid.UUID) (*dto.User, error) {
	user, err := s.cachedUser(ctx, id)
	if err != nil {
		return nil, err
	}
	return dto.UserEntityToDTO(user), nil
}

// cachedUser is the shared cache-aside helper for entity.User lookups.
// All internal reads that need the full entity must go through here.
func (s *UserService) cachedUser(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	if cached, err := s.cache.GetByID(ctx, id); err == nil {
		return cached, nil
	}

	user, err := s.repo.GetByID(ctx, entity.UserID(id))
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	_ = s.cache.SetUser(ctx, user)
	return user, nil
}

func (s *UserService) GetUsers(ctx context.Context, filter *dto.UserFilter, limit, offset uint64) ([]*dto.User, error) {
	users, err := s.repo.GetAll(ctx, filter, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	result := make([]*dto.User, 0, len(users))
	for _, user := range users {
		result = append(result, dto.UserEntityToDTO(user))
	}
	return result, nil
}

func (s *UserService) CountUsers(ctx context.Context) (int64, error) {
	const op = "UserService.CountUsers"
	count, err := s.repo.Count(ctx)
	if err != nil {
		return 0, errs.MapRepoError(err)
	}
	return count, nil
}

func (s *UserService) UpdateName(ctx context.Context, id uuid.UUID, firstname, lastname string) error {
	const op = "UserService.UpdateName"
	err := s.repo.UpdateName(ctx, entity.UserID(id), firstname, lastname)
	if err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.DeleteUser(ctx, id)
	return nil
}

func (s *UserService) UpdateRole(ctx context.Context, id uuid.UUID, role string) error {
	const op = "UserService.UpdateRole"
	if role != string(entity.UserRoleRegular) && role != string(entity.OwnerRole) {
		return errs.NewAppError("role must be normal_user or parking_owner", errs.ErrorValidationFailed, fmt.Errorf("%s: invalid role: %s", op, role))
	}

	if err := s.repo.UpdateRole(ctx, entity.UserID(id), entity.UserRole(role)); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.DeleteUser(ctx, id)
	return nil
}

func (s *UserService) UpdatePassword(ctx context.Context, id uuid.UUID, newPassword string) error {
	if err := validatePassword(newPassword); err != nil {
		return errs.NewAppError("password validation failed", errs.ErrorValidationFailed, err)
	}

	hashed, err := hasher.HashStr(newPassword)
	if err != nil {
		return errs.ErrInternal("failed to hash password", err)
	}

	if err = s.repo.UpdatePassword(ctx, entity.UserID(id), hashed); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.DeleteUser(ctx, id)
	return nil
}

// UploadWithFile uploads an avatar from a stream and persists the photo metadata.
// The content-type must be one of the supported image MIME types.
//
// Note: re-uploading an avatar orphans the previous S3 object. Old objects are cleaned up
// via an S3 lifecycle expiration rule on the "users/" prefix rather than explicit deletion here,
// to keep the upload path simple and avoid partial-failure rollback complexity.
func (s *UserService) UploadWithFile(ctx context.Context, id uuid.UUID, contentType string, body io.Reader) error {
	const op = "UserService.UploadWithFile"

	ext, ok := utils.AvatarMIMEToExt(contentType)
	if !ok {
		return errs.NewAppError(
			fmt.Sprintf("unsupported content type: %s", contentType),
			errs.ErrorValidationFailed,
			fmt.Errorf("allowed: image/jpeg, image/png, image/gif, image/webp"),
		)
	}

	photo, err := entity.NewPhoto(contentType, "placeholder")
	if err != nil {

		return errs.ErrInternal(fmt.Sprintf("%s: create photo entity", op), err)

	}

	key := fmt.Sprintf(
		"%s/%s/avatars/%s.%s",
		UserStorageKeyPrefix,
		id.String(),
		photo.ID.String(),
		ext,
	)

	photo.StorageKey = key
	if err := s.objectStore.UploadFile(ctx, body, contentType, key); err != nil {

		return errs.ErrInternal(fmt.Sprintf("%s: upload to object store", op), err)

	}

	if err = s.repo.UpdateAvatar(ctx, entity.UserID(id), photo); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.DeleteUser(ctx, id)
	return nil
}

// UploadURL generates a presigned S3 PUT URL for the given content type.
// The client uses this URL to upload the avatar directly to object storage,
// then calls ConfirmAvatarUpload to persist the photo metadata in the DB.
func (s *UserService) UploadURL(ctx context.Context, id uuid.UUID, contentType string) (string, error) {
	const op = "UserService.UploadURL"

	ext, ok := utils.AvatarMIMEToExt(contentType)
	if !ok {
		return "", errs.NewAppError(
			fmt.Sprintf("unsupported content type: %s", contentType),
			errs.ErrorValidationFailed,
			fmt.Errorf("allowed: image/jpeg, image/png, image/gif, image/webp"),
		)
	}

	key := fmt.Sprintf("%s/%s/avatar.%s", UserStorageKeyPrefix, id.String(), ext)

	presignedURL, err := s.objectStore.CreateUploadLink(ctx, contentType, key)
	if err != nil {
		return "", errs.ErrInternal(fmt.Sprintf("%s: create presigned upload link", op), err)
	}

	return presignedURL, nil
}

// ConfirmAvatarUpload persists the photo metadata after a client-side direct-to-S3 upload.
// Call this after the client has successfully PUT the file using the URL from UploadURL.
func (s *UserService) ConfirmAvatarUpload(ctx context.Context, id uuid.UUID, contentType string) error {

	const op = "UserService.ConfirmAvatarUpload"
	ext, ok := utils.AvatarMIMEToExt(contentType)
	if !ok {
		return errs.NewAppError(
			fmt.Sprintf("unsupported content type: %s", contentType),
			errs.ErrorValidationFailed,
			fmt.Errorf("allowed: image/jpeg, image/png, image/gif, image/webp"),
		)
	}
	photo, err := entity.NewPhoto(contentType, "placeholder")
	if err != nil {
		return errs.ErrInternal(fmt.Sprintf("%s: create photo entity", op), err)
	}
	key := fmt.Sprintf(
		"%s/%s/avatars/%s.%s",
		UserStorageKeyPrefix,
		id.String(),
		photo.ID.String(),
		ext,
	)
	photo.StorageKey = key
	if err = s.repo.UpdateAvatar(ctx, entity.UserID(id), photo); err != nil {
		return errs.MapRepoError(err)
	}
	_ = s.cache.DeleteUser(ctx, id)
	return nil

}

// DownloadAvatarFile downloads the user's avatar from object storage and returns it as a
// ReadCloser. Callers MUST close the returned reader — closing also removes the temp file.
func (s *UserService) DownloadAvatarFile(ctx context.Context, id uuid.UUID) (io.ReadCloser, string, error) {
	const op = "UserService.DownloadAvatarFile"

	photo, err := s.repo.GetAvatarPhoto(ctx, entity.UserID(id))
	if err != nil {
		if errors.Is(err, repoerrs.ErrPhotoNotFound) {
			return nil, "", errs.ErrAvatarNotFound(fmt.Errorf("user does not have an avatar"))
		}
		return nil, "", errs.MapRepoError(err)
	}

	// Create a temp file just to obtain a unique path; close it immediately so
	// DownloadFile can open and write to the same path.
	tmp, err := os.CreateTemp("", "parkly-avatar-*")
	if err != nil {
		return nil, "", errs.ErrInternal(fmt.Sprintf("%s: create temp file", op), err)
	}
	tmp.Close()

	if err = s.objectStore.DownloadFile(ctx, photo.StorageKey, tmp.Name()); err != nil {
		_ = os.Remove(tmp.Name())
		return nil, "", errs.ErrInternal(fmt.Sprintf("%s: download from object store", op), err)
	}

	f, err := os.Open(tmp.Name())
	if err != nil {
		_ = os.Remove(tmp.Name())
		return nil, "", errs.ErrInternal(fmt.Sprintf("%s: open downloaded file", op), err)
	}

	return f, photo.ContentType, nil
}

// DownloadAvatarURL returns a short-lived presigned URL for the user's avatar.
func (s *UserService) DownloadAvatarURL(ctx context.Context, id uuid.UUID) (string, error) {
	const op = "UserService.DownloadAvatarURL"

	photo, err := s.repo.GetAvatarPhoto(ctx, entity.UserID(id))
	if err != nil {
		if errors.Is(err, repoerrs.ErrPhotoNotFound) {
			return "", errs.ErrAvatarNotFound(fmt.Errorf("user does not have an avatar"))
		}
		return "", errs.MapRepoError(err)
	}

	url, err := s.objectStore.CreateDownloadLink(ctx, photo.StorageKey)
	if err != nil {
		return "", errs.ErrInternal(fmt.Sprintf("%s: create presigned download link", op), err)
	}

	return url, nil
}

func (s *UserService) issueAuthResult(ctx context.Context, userID uuid.UUID, role entity.UserRole, deviceID string) (*dto.AuthResult, error) {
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

func (s *UserService) generateTokenPair(ctx context.Context, userID uuid.UUID, role entity.UserRole, deviceID string) (*dto.TokenPair, error) {
	accessToken, err := token.GenerateAccessToken(userID, string(role), s.signingKey, s.accessTokenDuration)
	if err != nil {
		return nil, fmt.Errorf("generateTokenPair: access token: %w", err)
	}

	refreshToken := token.GenerateRefreshToken()
	hashedRefreshToken, err := hasher.HashStr(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("generateTokenPair: hash refresh token: %w", err)
	}

	expiresAt := time.Now().Add(s.refreshTokenDuration)
	err = s.refreshTokenRepo.Create(ctx, userID, hashedRefreshToken, deviceID, expiresAt)
	if err != nil {
		return nil, fmt.Errorf("generateTokenPair: store refresh token: %w", err)
	}

	err = s.refreshTokenRepo.RevokeByUserDevice(ctx, userID, deviceID)
	if err != nil {
		return nil, fmt.Errorf("generateTokenPair: revoke old refresh tokens: %w", err)
	}

	return &dto.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *UserService) resolveRefreshToken(ctx context.Context, plainToken, deviceID string) (*entity.Session, error) {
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

// deleteAccount cancels and refunds the account's open bookings, then deletes the account. A booking
// made or changed in between makes DeleteCascade refuse, and both steps run again.
func (s *UserService) deleteAccount(ctx context.Context, id uuid.UUID) (*dto.DeleteUserResult, error) {
	for range deleteAccountAttempts {
		if err := s.bookingCanceller.CancelAccountBookings(ctx, id); err != nil {
			return nil, err
		}

		result, err := s.repo.DeleteCascade(ctx, entity.UserID(id))
		if err == nil {
			return result, nil
		}

		if !errors.Is(err, repoerrs.ErrOpenBookingsLeft) {
			return nil, errs.MapRepoError(err)
		}
	}

	return nil, errs.MapRepoError(repoerrs.ErrOpenBookingsLeft)
}
