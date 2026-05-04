package handler

import (
	"context"
	"net/http"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

var _ NotificationService = (*application.NotificationService)(nil)

type NotificationService interface {
	RegisterPushToken(ctx context.Context, userID uuid.UUID, deviceID, token, provider, platform, appVersion string) error
	DeletePushToken(ctx context.Context, userID uuid.UUID, deviceID, token, provider string) error
}

type NotificationHandler struct {
	service NotificationService
	l       *zap.Logger
}

func NewNotificationHandler(service NotificationService, l *zap.Logger) *NotificationHandler {
	return &NotificationHandler{
		service: service,
		l:       l,
	}
}

func (h *NotificationHandler) RegisterPushToken(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "RegisterPushToken")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	var req request.RegisterPushToken
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid push token registration request")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}

	if err := h.service.RegisterPushToken(
		c.Request().Context(),
		userID,
		req.DeviceID,
		req.Token,
		req.Provider,
		req.Platform,
		req.AppVersion,
	); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("push token registered", zap.String("user_id", userID.String()), zap.String("provider", req.Provider))
	return c.JSON(http.StatusOK, response.NewOkResponse("push token registered", nil))
}

func (h *NotificationHandler) DeletePushToken(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeletePushToken")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	var req request.DeletePushToken
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid push token delete request")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}

	if err := h.service.DeletePushToken(c.Request().Context(), userID, req.DeviceID, req.Token, req.Provider); err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("push token disabled", zap.String("user_id", userID.String()), zap.String("provider", req.Provider))
	return c.JSON(http.StatusOK, response.NewOkResponse("push token deleted", nil))
}
