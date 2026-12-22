package handler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	appdto "github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/entity"
	"github.com/estmaxime/parkly/internal/transport/http-server/dto/request"
	"github.com/estmaxime/parkly/internal/transport/http-server/dto/response"
	"github.com/estmaxime/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type UserService interface {
	Register(ctx context.Context, firstname, lastname, password, email, role, deviceID string) (*appdto.AuthResult, error)
	Login(ctx context.Context, email, password, deviceID string) (*appdto.AuthResult, error)
	LoginOrCreateOAuthUser(ctx context.Context, provider, providerUserID, email, firstname, lastname, deviceID string) (*appdto.AuthResult, error)
	RefreshTokens(ctx context.Context, refreshToken, deviceID string) (*appdto.AuthResult, error)
	Logout(ctx context.Context, refreshToken, deviceID string) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
	AdminDeleteUser(ctx context.Context, id uuid.UUID) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*appdto.User, error)
	GetUsers(ctx context.Context, filter *appdto.UserFilter, limit, offset uint64) ([]*appdto.User, error)
	CountUsers(ctx context.Context) (int64, error)
	UpdateName(ctx context.Context, id uuid.UUID, firstname, lastname string) error
	UploadWithFile(ctx context.Context, id uuid.UUID, contentType string, body io.Reader) error
	UploadURL(ctx context.Context, id uuid.UUID, contentType string) (string, error)
	ConfirmAvatarUpload(ctx context.Context, id uuid.UUID, contentType string) error
	DownloadAvatarURL(ctx context.Context, id uuid.UUID) (string, error)
	DownloadAvatarFile(ctx context.Context, id uuid.UUID) (io.ReadCloser, string, error)
	UpdateRole(ctx context.Context, id uuid.UUID, role string) error
}

type UserHandler struct {
	service UserService
	l       *zap.Logger
}

func NewUserHandler(
	service UserService,
	l *zap.Logger,
) *UserHandler {
	return &UserHandler{
		service: service,
		l:       l,
	}
}

// RegisterUser creates a new user account.
func (h *UserHandler) RegisterUser(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "Register")

	var r request.Register
	if err := c.Bind(&r); err != nil {
		return badRequest(c, logging, err, "error on binding register request")
	}
	if err := c.Validate(&r); err != nil {
		return validationError(c, logging, err)
	}

	role := r.Role
	if len(role) < 6 || (role != string(entity.UserRoleRegular) && role != string(entity.AdminRole)) && role != string(entity.OwnerRole) {
		role = string(entity.UserRoleRegular)
	}
	logging.Debug("User role set to", zap.String("role", role))

	authResult, err := h.service.Register(c.Request().Context(), r.Firstname, r.Lastname, r.Password, r.Email, role, r.DeviceID)
	if err != nil {
		return handleError(c, err, logging)
	}

	loginResp := response.LoginResponse{
		AccessToken:  authResult.TokenPair.AccessToken,
		RefreshToken: authResult.TokenPair.RefreshToken,
		UserID:       authResult.UserID.String(),
		Role:         authResult.Role,
	}

	logging.Info("registered and logged in user", zap.String("user_id", loginResp.UserID))
	return c.JSON(http.StatusCreated, response.NewOkResponse("user registered successfully", loginResp))
}

// LoginUser authenticates a user and returns token pair payload.
func (h *UserHandler) LoginUser(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "Login")

	var r request.Login
	if err := c.Bind(&r); err != nil {
		return badRequest(c, logging, err, "error on binding login request")
	}
	if err := c.Validate(&r); err != nil {
		return validationError(c, logging, err)
	}

	authResult, err := h.service.Login(c.Request().Context(), r.Email, r.Password, r.DeviceID)
	if err != nil {
		return handleError(c, err, logging)
	}

	loginResp := response.LoginResponse{
		AccessToken:  authResult.TokenPair.AccessToken,
		RefreshToken: authResult.TokenPair.RefreshToken,
		UserID:       authResult.UserID.String(),
		Role:         authResult.Role,
	}

	logging.Info("user logged in", zap.String("email", r.Email))
	return c.JSON(http.StatusOK, response.NewOkResponse("logged in successfully", loginResp))
}

// RefreshToken rotates access and refresh tokens for the provided device.
func (h *UserHandler) RefreshToken(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "RefreshToken")

	var r request.RefreshTokens
	if err := c.Bind(&r); err != nil {
		return badRequest(c, logging, err, "error on binding refresh token request")
	}
	if err := c.Validate(&r); err != nil {
		return validationError(c, logging, err)
	}

	authResult, err := h.service.RefreshTokens(c.Request().Context(), r.RefreshToken, r.DeviceID)
	if err != nil {
		return handleError(c, err, logging)
	}

	loginResp := response.LoginResponse{
		AccessToken:  authResult.TokenPair.AccessToken,
		RefreshToken: authResult.TokenPair.RefreshToken,
		UserID:       authResult.UserID.String(),
		Role:         authResult.Role,
	}

	logging.Info("tokens refreshed", zap.String("user_id", loginResp.UserID))
	return c.JSON(http.StatusOK, response.NewOkResponse("tokens refreshed successfully", loginResp))
}

// Logout revokes the refresh token for the provided device.
func (h *UserHandler) Logout(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "Logout")

	var r request.Logout
	if err := c.Bind(&r); err != nil {
		return badRequest(c, logging, err, "error on binding logout request")
	}
	if err := c.Validate(&r); err != nil {
		return validationError(c, logging, err)
	}

	if err := h.service.Logout(c.Request().Context(), r.RefreshToken, r.DeviceID); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("user logged out", zap.String("device_id", r.DeviceID))
	return c.JSON(http.StatusOK, response.NewOkResponse("logged out successfully", nil))
}

// DeleteUserAccount deletes the caller's account, their listings, and every booking they made or that is on
// those listings. Bookings that are not over yet are cancelled and refunded first.
func (h *UserHandler) DeleteUserAccount(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeleteAccount")

	var req request.UserIDParam
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid user ID")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	id, _ := uuid.Parse(req.ID)

	userID, exists := utils.GetUserID(c.Request().Context())
	if !exists {
		return unauthorized(c, logging)
	}
	if userID != id {
		return forbiddenNotOwner(c, logging, "authenticated user does not match user id")
	}

	if err := h.service.DeleteUser(c.Request().Context(), id); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("deleted user", zap.String("id", id.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("user deleted", nil))
}

// AdminDeleteUser deletes any user by ID, with their listings and every booking they made or that is on those
// listings. Bookings that are not over yet are cancelled and refunded first.
func (h *UserHandler) AdminDeleteUser(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "AdminDeleteUser")

	var req request.AdminDeleteUser
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid user delete request")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	id, _ := uuid.Parse(req.ID)

	if err := h.service.AdminDeleteUser(c.Request().Context(), id); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("admin deleted user", zap.String("id", id.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("user deleted", nil))
}

// CountUsers returns total users count.
func (h *UserHandler) CountUsers(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CountUsers")

	count, err := h.service.CountUsers(c.Request().Context())
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("counted users", zap.Int64("count", count))
	return c.JSON(http.StatusOK, response.NewOkResponse("Users count fetched", response.CountResponse{Count: count}))
}

// GetAllUsers returns paginated users list with optional filters.
func (h *UserHandler) GetAllUsers(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetAllUsers")

	var r request.GetAllUsers
	if err := c.Bind(&r); err != nil {
		return badRequest(c, logging, err, "error on binding get all users request")
	}

	if err := c.Validate(&r); err != nil {
		return validationError(c, logging, err)
	}

	users, err := h.service.GetUsers(
		c.Request().Context(),
		&appdto.UserFilter{SearchQuery: r.Search, Role: r.Role},
		r.Limit,
		r.Offset,
	)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("fetched users", zap.Int("count", len(users)))
	return c.JSON(http.StatusOK, response.NewOkResponse("all users fetched", response.UsersFromApplication(users)))
}

// GetUserByID returns a user profile by ID. email and stripe_customer_id are returned only to that user or an
// admin.
func (h *UserHandler) GetUserByID(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetUserByID")

	var req request.UserIDParam
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid user ID")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	id, _ := uuid.Parse(req.ID)

	user, err := h.service.GetUserByID(c.Request().Context(), id)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("fetched user", zap.String("id", id.String()))

	if canSeePrivateProfile(c, id) {
		return c.JSON(http.StatusOK, response.NewOkResponse("user fetched", response.UserFromApplication(user)))
	}

	return c.JSON(http.StatusOK, response.NewOkResponse("user fetched", response.PublicUserFromApplication(user)))
}

// UpdateName updates first and last name for user ID in path.
func (h *UserHandler) UpdateName(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateName")

	var r request.UpdateName
	if err := c.Bind(&r); err != nil {
		return badRequest(c, logging, err, "error on binding update name request")
	}
	if err := c.Validate(&r); err != nil {
		return validationError(c, logging, err)
	}
	id, _ := uuid.Parse(r.ID)
	if err := requireJWTUser(c, id); err != nil {
		return handleError(c, err, logging)
	}

	if err := h.service.UpdateName(c.Request().Context(), id, r.Firstname, r.Lastname); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("updated user name", zap.String("id", id.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("name updated", nil))
}

// UpdateAvatar uploads avatar image as multipart form file and stores it for the user.
func (h *UserHandler) UpdateAvatar(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateAvatar")

	var ureq request.UpdateAvatar
	if err := c.Bind(&ureq); err != nil {
		return badRequest(c, logging, err, "invalid user ID")
	}
	if err := c.Validate(&ureq); err != nil {
		return validationError(c, logging, err)
	}
	id, _ := uuid.Parse(ureq.ID)
	if err := requireJWTUser(c, id); err != nil {
		return handleError(c, err, logging)
	}

	imageHeader, err := c.FormFile("image")
	if err != nil {
		return badRequest(c, logging, err, "image file is required")
	}

	ext := strings.ToLower(filepath.Ext(imageHeader.Filename))
	if _, ok := allowedAvatarExtensions[ext]; !ok {
		return badRequest(c, logging, fmt.Errorf("unsupported avatar file extension: %s", ext), "unsupported image format; allowed: .jpg, .jpeg, .png, .webp")
	}

	imageFile, err := imageHeader.Open()
	if err != nil {
		return badRequest(c, logging, err, "failed to open image file")
	}
	defer imageFile.Close()

	if imageHeader.Size == 0 {
		return badRequest(c, logging, fmt.Errorf("empty file"), "image file is empty")
	}

	contentType := imageHeader.Header.Get("Content-Type")
	if contentType == "" {
		contentType = extToMIME[ext]
	}

	if err = h.service.UploadWithFile(c.Request().Context(), id, contentType, imageFile); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("updated user avatar", zap.String("id", id.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("avatar updated", nil))
}

// CreateAvatarUploadURL generates a presigned S3 PUT URL. Client uploads directly to S3, then calls
// /avatar/confirm.
func (h *UserHandler) CreateAvatarUploadURL(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CreateAvatarUploadURL")

	var req request.CreateAvatarUploadURL
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	id, _ := uuid.Parse(req.ID)
	if err := requireJWTUser(c, id); err != nil {
		return handleError(c, err, logging)
	}

	uploadURL, err := h.service.UploadURL(c.Request().Context(), id, req.ContentType)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("avatar upload url created", zap.String("user_id", id.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("avatar upload url created", response.AvatarUploadURLResponse{UploadURL: uploadURL}))
}

// ConfirmAvatarUpload persists avatar metadata after the client has PUT the file to the presigned S3 URL.
func (h *UserHandler) ConfirmAvatarUpload(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "ConfirmAvatarUpload")

	var req request.ConfirmAvatarUpload
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	id, _ := uuid.Parse(req.ID)
	if err := requireJWTUser(c, id); err != nil {
		return handleError(c, err, logging)
	}

	if err := h.service.ConfirmAvatarUpload(c.Request().Context(), id, req.ContentType); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("avatar upload confirmed", zap.String("user_id", id.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("avatar upload confirmed", nil))
}

// GetAvatarDownloadURL returns a presigned S3 GET URL for the user's current avatar.
func (h *UserHandler) GetAvatarDownloadURL(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetAvatarDownloadURL")

	var req request.UserIDParam
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid user ID")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	id, _ := uuid.Parse(req.ID)

	downloadURL, err := h.service.DownloadAvatarURL(c.Request().Context(), id)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("avatar download url created", zap.String("user_id", id.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("avatar download url created", response.AvatarDownloadURLResponse{DownloadURL: downloadURL}))
}

// UpdateUserRole updates the role of the user with the given ID. Allowed values: normal_user, parking_owner.
func (h *UserHandler) UpdateUserRole(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateUserRole")

	var req request.UpdateUserRole
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	id, _ := uuid.Parse(req.ID)
	if err := requireJWTUser(c, id); err != nil {
		return handleError(c, err, logging)
	}

	if err := h.service.UpdateRole(c.Request().Context(), id, req.Role); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("updated user role", zap.String("id", id.String()), zap.String("role", req.Role))
	return c.JSON(http.StatusOK, response.NewOkResponse("user role updated", nil))
}

// GetAvatarFile streams the user's avatar image binary directly (no redirect). Useful when a presigned URL is
// not desired.
func (h *UserHandler) GetAvatarFile(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetAvatarFile")

	var req request.UserIDParam
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid user ID")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	id, _ := uuid.Parse(req.ID)
	if err := requireJWTUser(c, id); err != nil {
		return handleError(c, err, logging)
	}

	body, contentType, err := h.service.DownloadAvatarFile(c.Request().Context(), id)
	if err != nil {
		return handleError(c, err, logging)
	}
	defer body.Close()

	logging.Info("streaming avatar file", zap.String("user_id", id.String()))
	return c.Stream(http.StatusOK, contentType, body)
}

func requireJWTUser(c echo.Context, userID uuid.UUID) error {
	jwtUserID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return errs.ErrUnauthenticated("missing authentication")
	}
	if jwtUserID != userID {
		return errs.ErrNotOwner("authenticated user does not match user id")
	}
	return nil
}

// canSeePrivateProfile reports whether the caller may see the private fields
// (email, stripe_customer_id) of userID's profile: only that user or an admin.
func canSeePrivateProfile(c echo.Context, userID uuid.UUID) bool {
	ctx := c.Request().Context()
	if callerID, ok := utils.GetUserID(ctx); ok && callerID == userID {
		return true
	}

	role, _ := utils.GetUserRole(ctx)

	return role == string(entity.AdminRole)
}

var allowedAvatarExtensions = map[string]struct{}{
	".jpg":  {},
	".jpeg": {},
	".png":  {},
	".webp": {},
}

var extToMIME = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".webp": "image/webp",
}
