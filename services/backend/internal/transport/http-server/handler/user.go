package handler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/internal/utils"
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
	AdminDeleteUser(ctx context.Context, id uuid.UUID, deleteListingsWithBookings bool) error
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

// RegisterUser godoc
//
//	@Summary		Register a user
//	@Description	Creates a new user account.
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		request.Register		true	"User registration payload"
//	@Success		201		{object}	response.Response		"Created"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		409		{object}	response.APIErrorResponse	"Email already exists"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/auth/register [post]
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

// LoginUser godoc
//
//	@Summary		Login
//	@Description	Authenticates a user and returns token pair payload.
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		request.Login			true	"User login payload"
//	@Success		200		{object}	response.Response		"Logged in"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401		{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		404		{object}	response.APIErrorResponse	"User not found"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/auth/login [post]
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

// RefreshToken godoc
//
//	@Summary		Refresh tokens
//	@Description	Rotates access and refresh tokens for the provided device.
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		request.RefreshTokens	true	"Refresh token payload"
//	@Success		200		{object}	response.Response		"Tokens refreshed"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401		{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/auth/refresh [post]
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

// Logout godoc
//
//	@Summary		Logout
//	@Description	Revokes the refresh token for the provided device.
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		request.Logout			true	"Logout payload"
//	@Success		200		{object}	response.Response		"Logged out"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/auth/logout [post]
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

// DeleteUserAccount godoc
//
//	@Summary		Delete user account
//	@Description	Deletes a user account by ID.
//	@Tags			Users
//	@Produce		json
//	@Security		parkly_access
//	@Param			id		path		string					true	"User ID (UUID)"
//	@Success		200		{object}	response.Response		"User deleted"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404		{object}	response.APIErrorResponse	"User not found"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/users/{id} [delete]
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

// AdminDeleteUser godoc
//
//	@Summary		Delete user (admin)
//	@Description	Deletes any user by ID. Optionally also soft-deletes all of the user's listings and the bookings attached to those listings.
//	@Tags			Users
//	@Produce		json
//	@Security		parkly_access
//	@Param			id								path		string					true	"User ID (UUID)"
//	@Param			delete_listings_with_bookings	query		boolean					false	"Also delete the user's listings and bookings on those listings"
//	@Success		200								{object}	response.Response		"User deleted"
//	@Failure		400								{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404								{object}	response.APIErrorResponse	"User not found"
//	@Failure		500								{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/admin/users/{id} [delete]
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

	if err := h.service.AdminDeleteUser(c.Request().Context(), id, req.DeleteListingsWithBookings); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("admin deleted user",
		zap.String("id", id.String()),
		zap.Bool("delete_listings_with_bookings", req.DeleteListingsWithBookings),
	)
	return c.JSON(http.StatusOK, response.NewOkResponse("user deleted", nil))
}

// CountUsers godoc
//
//	@Summary		Count users (admin)
//	@Description	Returns total users count.
//	@Tags			Users
//	@Produce		json
//	@Security		parkly_access
//	@Success		200		{object}	response.Response{attached=response.CountResponse}	"Users count fetched"
//	@Failure		401		{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403		{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/admin/users/count [get]
func (h *UserHandler) CountUsers(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CountUsers")

	count, err := h.service.CountUsers(c.Request().Context())
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("counted users", zap.Int64("count", count))
	return c.JSON(http.StatusOK, response.NewOkResponse("Users count fetched", response.CountResponse{Count: count}))
}

// GetAllUsers godoc
//
//	@Summary		List users (admin)
//	@Description	Returns paginated users list with optional filters.
//	@Tags			Users
//	@Produce		json
//	@Security		parkly_access
//	@Param			limit	query		integer			false	"Page size (gte=1)"
//	@Param			offset	query		integer			false	"Page offset"
//	@Param			search	query		string			false	"Search by name or email (max 255)"
//	@Param			role	query		string			false	"Filter by role (normal_user, parking_owner, admin)"
//	@Success		200		{object}	response.Response		"Users fetched"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403		{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/admin/users [get]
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

// GetUserByID godoc
//
//	@Summary		Get user by ID
//	@Description	Returns a user profile by ID. email and stripe_customer_id are returned only to that user or an admin.
//	@Tags			Users
//	@Produce		json
//	@Security		parkly_access
//	@Param			id		path		string					true	"User ID (UUID)"
//	@Success		200		{object}	response.Response{attached=response.User}	"User fetched"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404		{object}	response.APIErrorResponse	"User not found"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/users/{id} [get]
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

// UpdateName godoc
//
//	@Summary		Update user name
//	@Description	Updates first and last name for user ID in path.
//	@Tags			Users
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			id		path		string					true	"User ID (UUID)"
//	@Param			request	body		request.UpdateName		true	"Update name payload"
//	@Success		200		{object}	response.Response		"Name updated"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403		{object}	response.APIErrorResponse	"Forbidden: id is not the signed-in user"
//	@Failure		404		{object}	response.APIErrorResponse	"User not found"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/users/{id}/name [patch]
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

// UpdateAvatar godoc
//
//	@Summary		Update user avatar
//	@Description	Uploads avatar image as multipart form file and stores it for the user.
//	@Tags			Users
//	@Accept			multipart/form-data
//	@Produce		json
//	@Security		parkly_access
//	@Param			id		path		string					true	"User ID (UUID)"
//	@Param			image	formData	file					true	"Avatar image (.jpg, .jpeg, .png, .webp)"
//	@Success		200		{object}	response.Response		"Avatar updated"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404		{object}	response.APIErrorResponse	"User not found"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/users/{id}/avatar [patch]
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

// CreateAvatarUploadURL godoc
//
//	@Summary		Create avatar presigned upload URL
//	@Description	Generates a presigned S3 PUT URL. Client uploads directly to S3, then calls /avatar/confirm.
//	@Tags			Users
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			id		path		string							true	"User ID (UUID)"
//	@Param			request	body		request.CreateAvatarUploadURL	true	"Content-type of the image to upload"
//	@Success		200		{object}	response.Response				"Upload URL created"
//	@Failure		400		{object}	response.APIErrorResponse		"Bad request"
//	@Failure		403		{object}	response.APIErrorResponse		"Forbidden"
//	@Failure		500		{object}	response.APIErrorResponse		"Internal server error"
//	@Router			/users/{id}/avatar/upload-url [post]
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

// ConfirmAvatarUpload godoc
//
//	@Summary		Confirm avatar upload
//	@Description	Persists avatar metadata after the client has PUT the file to the presigned S3 URL.
//	@Tags			Users
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			id		path		string						true	"User ID (UUID)"
//	@Param			request	body		request.ConfirmAvatarUpload	true	"Content-type of the uploaded image"
//	@Success		200		{object}	response.Response			"Avatar upload confirmed"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403		{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/users/{id}/avatar/confirm [post]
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

// GetAvatarDownloadURL godoc
//
//	@Summary		Get avatar presigned download URL
//	@Description	Returns a presigned S3 GET URL for the user's current avatar.
//	@Tags			Users
//	@Produce		json
//	@Security		parkly_access
//	@Param			id	path		string					true	"User ID (UUID)"
//	@Success		200	{object}	response.Response		"Download URL returned"
//	@Failure		403	{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404	{object}	response.APIErrorResponse	"Avatar not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/users/{id}/avatar/url [get]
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

// UpdateUserRole godoc
//
//	@Summary		Update user role
//	@Description	Updates the role of the user with the given ID. Allowed values: normal_user, parking_owner.
//	@Tags			Users
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			id		path		string					true	"User ID (UUID)"
//	@Param			request	body		request.UpdateUserRole	true	"New role"
//	@Success		200		{object}	response.Response		"Role updated"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403		{object}	response.APIErrorResponse	"Forbidden: id is not the signed-in user"
//	@Failure		404		{object}	response.APIErrorResponse	"User not found"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/users/{id}/role [patch]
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

// GetAvatarFile godoc
//
//	@Summary		Stream avatar file
//	@Description	Streams the user's avatar image binary directly (no redirect). Useful when a presigned URL is not desired.
//	@Tags			Users
//	@Produce		octet-stream
//	@Security		parkly_access
//	@Param			id	path		string					true	"User ID (UUID)"
//	@Success		200	{file}		binary					"Image binary"
//	@Failure		403	{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404	{object}	response.APIErrorResponse	"Avatar not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/users/{id}/avatar/file [get]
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
