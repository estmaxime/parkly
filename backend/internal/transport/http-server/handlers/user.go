package handlers

import (
	"context"
	"errors"
	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"net/http"
)

type UserService interface {
	Register(ctx context.Context, firstname, lastname, password, email, role string) (uuid.UUID, error)
	Login(ctx context.Context, email, password string) (*application.TokenPair, error)
	LoginOrCreateOAuthUser(ctx context.Context, provider, providerUserID, email, firstname, lastname string) (*application.TokenPair, error)
	RefreshTokens(ctx context.Context, refreshToken string) (*application.TokenPair, error)
	Logout(ctx context.Context, refreshToken string) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
	GetUsers(ctx context.Context, filter *dto.UserFilter, limit, offset uint64) ([]*entities.User, error)
	UpdateName(ctx context.Context, id uuid.UUID, firstname, lastname string) error
}

type UserHandler struct {
	service      UserService
	l            *zap.Logger
	cookieConfig *CookieConfig
	jwtConfig    *JWTConfig
}

func NewUserHandler(
	service UserService,
	l *zap.Logger,
	cookieConfig *CookieConfig,
	jwtConfig *JWTConfig,
) *UserHandler {
	return &UserHandler{
		service:      service,
		l:            l,
		cookieConfig: cookieConfig,
		jwtConfig:    jwtConfig,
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

	role := r.Role
	if role == "" {
		role = string(entities.UserRoleRegular)
	}

	id, err := h.service.Register(c.Request().Context(), r.Firstname, r.Lastname, r.Password, r.Email, role)
	if err != nil {
		return h.handleAppError(c, logging, err, "registration failed")
	}

	logging.Info("registered user", zap.String("id", id.String()))
	return c.JSON(http.StatusCreated, response.NewRegisterUserResponse("user registered successfully", id.String()))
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

	tokens, err := h.service.Login(c.Request().Context(), r.Email, r.Password)
	if err != nil {
		return h.handleAppError(c, logging, err, "login failed")
	}

	setAuthCookies(c, tokens, h.jwtConfig.AccessTokenDuration, h.jwtConfig.RefreshTokenDuration, h.cookieConfig)

	logging.Info("user logged in", zap.String("email", r.Email))
	return c.JSON(http.StatusOK, response.NewMessageResponse("logged in successfully"))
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

	refreshToken, err := getRefreshTokenFromCookie(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "missing refresh token cookie"))
	}

	tokens, err := h.service.RefreshTokens(c.Request().Context(), refreshToken)
	if err != nil {
		return h.handleAppError(c, logging, err, "token refresh failed")
	}

	setAuthCookies(c, tokens, h.jwtConfig.AccessTokenDuration, h.jwtConfig.RefreshTokenDuration, h.cookieConfig)

	logging.Info("tokens refreshed")
	return c.JSON(http.StatusOK, response.NewMessageResponse("tokens refreshed successfully"))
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

	refreshToken, _ := getRefreshTokenFromCookie(c)
	if err := h.service.Logout(c.Request().Context(), refreshToken); err != nil {
		logging.Warn("failed to revoke refresh token on logout", zap.Error(err))
	}

	clearAuthCookies(c, h.cookieConfig)

	return c.JSON(http.StatusOK, response.NewMessageResponse("logged out successfully"))
}

func (h *UserHandler) DeleteUserAccount(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeleteAccount")

	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return badRequest(c, logging, err, "invalid user ID")
	}

	if err = h.service.DeleteUser(c.Request().Context(), id); err != nil {
		return h.handleAppError(c, logging, err, "deletion failed")
	}

	clearAuthCookies(c, h.cookieConfig)

	logging.Info("deleted user", zap.String("id", id.String()))
	return c.JSON(http.StatusOK, map[string]string{"message": "user deleted"})
}

func (h *UserHandler) GetAllUsers(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetAllUsers")

	users, err := h.service.GetUsers(c.Request().Context(), nil, 0, 0)
	if err != nil {
		return h.handleAppError(c, logging, err, "failed to fetch users")
	}

	return c.JSON(http.StatusOK, response.NewOkReponse("all users fetched", users))
}

func (h *UserHandler) GetUserByID(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetUserByID")

	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return badRequest(c, logging, err, "invalid user ID")
	}

	user, err := h.service.GetUserByID(c.Request().Context(), id)
	if err != nil {
		return h.handleAppError(c, logging, err, "failed to fetch user")
	}

	return c.JSON(http.StatusOK, response.NewOkReponse("user fetched", user))
}

func (h *UserHandler) UpdateName(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateName")

	var r request.UpdateName
	if err := c.Bind(&r); err != nil {
		return badRequest(c, logging, err, "error on binding update name request")
	}

	if err := h.service.UpdateName(c.Request().Context(), r.ID, r.Firstname, r.Lastname); err != nil {
		return h.handleAppError(c, logging, err, "name update failed")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "name updated"})
}

func (h *UserHandler) handleAppError(c echo.Context, l *zap.Logger, err error, msg string) error {
	var appErr *errs.AppError
	ok := errors.As(err, &appErr)
	if !ok {
		l.Error(msg, zap.Error(err))
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(err, "unknown error encountered"))
	}

	switch {
	case errors.Is(appErr.Err, errs.ErrorWrongPassword):
		return c.JSON(http.StatusUnauthorized, response.NewErrorResponse(appErr.Unwrap(), msg))
	case errors.Is(appErr.Err, errs.ErrorUserNotFound):
		return c.JSON(http.StatusNotFound, response.NewErrorResponse(appErr.Unwrap(), msg))
	case errors.Is(appErr.Err, errs.ErrorEmailAlreadyExists):
		return c.JSON(http.StatusConflict, response.NewErrorResponse(appErr.Unwrap(), msg))
	case errors.Is(appErr.Err, errs.ErrorValidationFailed):
		return c.JSON(http.StatusBadRequest, response.NewErrorResponse(appErr.Unwrap(), msg))
	default:
		l.Error(msg, zap.Error(err))
		return c.JSON(http.StatusInternalServerError, response.NewErrorResponse(err, "internal server error"))
	}
}
