package handlers

import (
	"context"
	"net/http"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// TODO: user update avatar file endpoint

type UserService interface {
	Register(ctx context.Context, firstname, lastname, password, email, role, deviceID string) (*appdto.AuthResult, error)
	Login(ctx context.Context, email, password, deviceID string) (*appdto.AuthResult, error)
	LoginOrCreateOAuthUser(ctx context.Context, provider, providerUserID, email, firstname, lastname, deviceID string) (*appdto.AuthResult, error)
	RefreshTokens(ctx context.Context, refreshToken, deviceID string) (*appdto.AuthResult, error)
	Logout(ctx context.Context, refreshToken, deviceID string) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	GetUsers(ctx context.Context, filter *appdto.UserFilter, limit, offset uint64) ([]*entity.User, error)
	UpdateName(ctx context.Context, id uuid.UUID, firstname, lastname string) error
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
//	@Produce		json
//	@Param			request	body		request.Register				true	"User registration payload"
//	@Success		201		{object}	response.RegisterUserResponse	"Created"
//	@Failure		400		{object}	response.APIErrorResponse		"Bad request"
//	@Failure		409		{object}	response.APIErrorResponse		"Email already exists"
//	@Failure		500		{object}	response.APIErrorResponse		"Internal server error"
//	@Router			/register [post]
func (h *UserHandler) RegisterUser(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "Register")

	var r request.Register
	if err := c.Bind(&r); err != nil {
		return badRequest(c, logging, err, "error on binding register request")
	}
	if err := c.Validate(&r); err != nil {
		return badRequest(c, logging, err, "invalid register request")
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
//	@Description	Authenticates a user and sets auth cookies.
//	@Tags			Auth
//	@Produce		json
//	@Param			request	body		request.Login				true	"User login payload"
//	@Success		200		{object}	response.MessageResponse	"Logged in"
//	@Failure		400		{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401		{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		404		{object}	response.APIErrorResponse	"User not found"
//	@Failure		500		{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/login [post]
func (h *UserHandler) LoginUser(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "Login")

	var r request.Login
	if err := c.Bind(&r); err != nil {
		return badRequest(c, logging, err, "error on binding login request")
	}
	if err := c.Validate(&r); err != nil {
		return badRequest(c, logging, err, "invalid login request")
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
//	@Description	Rotates access and refresh cookies using the refresh cookie.
//	@Tags			Auth
//	@Produce		json
//	@Param			Cookie	header		string						true	"Cookie header with parkly_refresh token"
//	@Success		200	{object}	response.MessageResponse	"Tokens refreshed"
//	@Failure		401	{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/refresh [post]
func (h *UserHandler) RefreshToken(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "RefreshToken")

	var r request.RefreshTokens
	if err := c.Bind(&r); err != nil {
		return badRequest(c, logging, err, "error on binding refresh token request")
	}
	if err := c.Validate(&r); err != nil {
		return badRequest(c, logging, err, "invalid refresh token request")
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
//	@Description	Clears auth cookies and revokes refresh token if present.
//	@Tags			Auth
//	@Produce		json
//	@Success		200	{object}	response.MessageResponse	"Logged out"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/logout [post]
func (h *UserHandler) Logout(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "Logout")

	var r request.Logout
	if err := c.Bind(&r); err != nil {
		return badRequest(c, logging, err, "error on binding logout request")
	}
	if err := c.Validate(&r); err != nil {
		return badRequest(c, logging, err, "invalid logout request")
	}

	if err := h.service.Logout(c.Request().Context(), r.RefreshToken, r.DeviceID); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("user logged out", zap.String("device_id", r.DeviceID))
	return c.JSON(http.StatusOK, response.NewOkResponse("logged out successfully", nil))
}

func (h *UserHandler) DeleteUserAccount(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeleteAccount")

	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return badRequest(c, logging, err, "invalid user ID")
	}

	if err = h.service.DeleteUser(c.Request().Context(), id); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("deleted user", zap.String("id", id.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("user deleted", nil))
}

func (h *UserHandler) GetAllUsers(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetAllUsers")

	var r request.GetAllUsers
	if err := c.Bind(&r); err != nil {
		return badRequest(c, logging, err, "error on binding get all users request")
	}

	if err := c.Validate(&r); err != nil {
		return badRequest(c, logging, err, "invalid get all users request")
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
	return c.JSON(http.StatusOK, response.NewOkResponse("all users fetched", users))
}

func (h *UserHandler) GetUserByID(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetUserByID")

	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return badRequest(c, logging, err, "invalid user ID")
	}

	user, err := h.service.GetUserByID(c.Request().Context(), id)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("fetched user", zap.String("id", id.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("user fetched", user))
}

func (h *UserHandler) UpdateName(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateName")

	var r request.UpdateName
	if err := c.Bind(&r); err != nil {
		return badRequest(c, logging, err, "error on binding update name request")
	}
	if err := c.Validate(&r); err != nil {
		return badRequest(c, logging, err, "invalid update name request")
	}

	if err := h.service.UpdateName(c.Request().Context(), r.ID, r.Firstname, r.Lastname); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("updated user name", zap.String("id", r.ID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("name updated", nil))
}
