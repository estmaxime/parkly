package handlers

import (
	"context"
	"errors"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/PureTeamLead/parkly/internal/infrastructure/token"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"net/http"
	"time"
)

// TODO: too much code repetition in handlers, need to remake with some kind of middleware for error handling and logging

type UserService interface {
	Login(ctx context.Context, email, password string) (*entities.User, error)
	Register(ctx context.Context, username, password, email string, isAdmin bool) (uuid.UUID, error)
	DeleteAccount(ctx context.Context, id uuid.UUID, password string) (uuid.UUID, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
	GetAll(ctx context.Context) ([]*entities.User, error)
	UpdateUser(ctx context.Context) error
}

type UserHandler struct {
	service     UserService
	l           *zap.Logger
	signingKey  string
	jwtDuration time.Duration
}

func NewUserHandler(service UserService, signingKey string, l *zap.Logger, jwtDuration time.Duration) *UserHandler {
	return &UserHandler{service: service, signingKey: signingKey, l: l, jwtDuration: jwtDuration}
}

func (h *UserHandler) Login(e echo.Context) error {
	logging := loggerWithUsecase(h.l, "Login")
	var r request.Login
	if err := e.Bind(&r); err != nil {
		logging.Error("fail on binding request", zap.Error(err))
		resp := response.NewErrorResponse(errs.ErrBadRequest, "Failed accepting request")
		return e.JSON(http.StatusBadRequest, resp)
	}

	user, err := h.service.Login(r.ID, r.Username, r.Password)
	if err != nil {
		switch err {
		case errs.ErrWrongPassword:
			logging.Error("wrong password", zap.Error(err))
			return e.JSON(http.StatusUnauthorized, response.NewErrorResponse(errs.ErrWrongPassword, "Wrong password"))
		case errs.ErrWrongEmail:
			logging.Error("wrong email", zap.Error(err))
			return e.JSON(http.StatusUnauthorized, response.NewErrorResponse(errs.ErrWrongEmail, "Wrong email"))
		default:
			logging.Error("failed on service operation", zap.Error(err))
			resp := response.NewErrorResponse(err, "User login failed")
			return e.JSON(http.StatusInternalServerError, resp)
		}
	}

	logging.Info("Logged in user", zap.Any("id", r.ID), zap.String("email", user.Email))

	// JWT token
	if err = h.assignJWT(e, logging, r); err != nil {
		return err
	}

	return e.JSON(http.StatusOK, response.NewOkReponse("Successfully logged in, id", r.ID))
}

func (h *UserHandler) Register(e echo.Context) error {
	logging := loggerWithUsecase(h.l, "Register")

	var r request.Register
	if err := e.Bind(&r); err != nil {
		logging.Error("fail on binding request", zap.Error(err))
		resp := response.NewErrorResponse(errs.ErrBadRequest, "Failed accepting request")
		return e.JSON(http.StatusBadRequest, resp)
	}

	id, err := h.service.Register(e.Request().Context(), r.Username, r.Password, r.Email, r.IsAdmin)
	if err != nil {
		logging.Error("failed on service operation", zap.Error(err))
		resp := response.NewErrorResponse(errs.ErrCreatingUser, "User register process failed")
		return e.JSON(http.StatusUnauthorized, resp)
	}

	logging.Info("Registered user", zap.Any("id", id))
	return e.JSON(http.StatusOK, response.NewOkReponse("Successfully registered with id", id))
}

func (h *UserHandler) DeleteAccount(e echo.Context) error {
	logging := loggerWithUsecase(h.l, "Delete Account")

	var r request.DeleteUser
	if err := e.Bind(&r); err != nil {
		logging.Error("fail on binding request", zap.Error(err))
		resp := response.NewErrorResponse(errs.ErrBadRequest, "Failed accepting request")
		return e.JSON(http.StatusBadRequest, resp)
	}

	id, err := h.service.DeleteAccount(e.Request().Context(), r.ID, r.Password)
	if err != nil {
		if errors.Is(err, errs.ErrWrongPassword) {
			logging.Error("wrong password", zap.Any("id", id), zap.String("password typed", r.Password))
			resp := response.NewErrorResponse(err, "Wrong password")
			return e.JSON(http.StatusBadRequest, resp)
		}

		logging.Error("failed on service operation", zap.Error(err))
		resp := response.NewErrorResponse(errs.ErrDeletingUser, "Deletion of user account process failed")
		return e.JSON(http.StatusUnauthorized, resp)
	}

	logging.Info("Deleted user account", zap.Any("id", id))
	return e.JSON(http.StatusOK, response.NewOkReponse("Successfully deleted user's account, id:", id))
}

func (h *UserHandler) UserUpdate(e echo.Context) error {
	logging := h.l.With(zap.String("Use Case", "Update User"))

	var req request.UpdateUserInfo
	if err := e.Bind(&req); err != nil {
		logging.Error("fail on binding request", zap.Error(err))
		resp := response.NewErrorResponse(errs.ErrBadRequest, "Failed accepting request")
		return e.JSON(http.StatusBadRequest, resp)
	}

	user, err := h.service.UpdateInfo(req.ID, req.Username, req.OldPassword, req.NewPassword, req.Email, req.IsAdmin)
	if err != nil {
		switch err {
		case errs.ErrNoUserFound:
			logging.Error("No user found", zap.Any("id", req.ID))
			resp := response.NewErrorResponse(err, "No user found with provided ID")
			return e.JSON(http.StatusBadRequest, resp)
		case errs.ErrWrongPassword:
			logging.Error("Wrong password", zap.Any("id", req.ID), zap.String("typed password", req.OldPassword), zap.String("real password", user.Password))
			resp := response.NewErrorResponse(err, "Wrong password")
			return e.JSON(http.StatusUnauthorized, resp)
		default:
			logging.Error("server-side error", zap.Error(err))
			resp := response.NewErrorResponse(errs.ErrDB, "Server error")
			return e.JSON(http.StatusInternalServerError, resp)
		}
	}

	logging.Info("Operation success", zap.Any("updated user", user))
	return e.JSON(http.StatusOK, response.NewOkReponse("user info updated", user))
}

func (h *UserHandler) GetAllUsers(e echo.Context) error {
	logging := h.l.With(zap.String("Use Case", "Get All Users"))

	users, err := h.service.GetAll(e.Request().Context())
	if err != nil {
		logging.Error("DB fail", zap.Error(err))
		return e.JSON(http.StatusInternalServerError, response.NewErrorResponse(errs.ErrDB, "Failed to fetch all users"))
	}

	logging.Info("Operation success", zap.Any("users", users))
	return e.JSON(http.StatusOK, response.NewOkReponse("all users fetched", users))
}

func (h *UserHandler) assignJWT(e echo.Context, logging *zap.Logger, r request.Login) error {
	newToken, err := token.GenerateJWT(r.ID, h.signingKey, h.jwtDuration)
	if err != nil {
		logging.Error("generate JWT token", zap.Error(err))
		resp := response.NewErrorResponse(err, "Failed generating authentication token")
		return e.JSON(http.StatusInternalServerError, resp)
	}
	logging.Info("Generated token", zap.String("token", newToken))

	authCookie := &http.Cookie{
		Name:     "JWT token", // TODO: make this a constant
		HttpOnly: true,
		Value:    newToken,
	}

	e.SetCookie(authCookie)
	logging.Info("Generated cookie and set")
	return nil
}

func (h *UserHandler) handleError(e echo.Context, err error) error {
	status, message := mapError(err)
	return e.JSON(status, response.NewErrorResponse(err, message))
}
