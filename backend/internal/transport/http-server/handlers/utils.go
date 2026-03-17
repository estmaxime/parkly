package handlers

import (
	"fmt"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"net/http"
	"strings"
)

func loggerWithUsecase(l *zap.Logger, useCase string) *zap.Logger {
	if l == nil {
		return nil
	}
	return l.With(zap.String("Use Case", useCase))
}

func badRequest(e echo.Context, l *zap.Logger, err error, msg string) error {
	l.Error("failed to parse request", zap.String("reason", msg), zap.Error(err))
	return e.JSON(http.StatusBadRequest, response.NewErrorResponse(err, msg))
}

func parseUUIDParam(e echo.Context, key string) (uuid.UUID, error) {
	param := e.Param(key)
	raw := strings.TrimSpace(param)
	if raw == "" {
		return uuid.Nil, fmt.Errorf("%s is required", key)
	}

	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s must be a valid UUID", key)
	}
	return id, nil
}
