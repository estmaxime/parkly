package handler

import (
	"fmt"
	"github.com/PureTeamLead/parkly/internal/utils"
	"net/http"
	"strconv"
	"strings"

	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

func loggerWithUsecase(l *zap.Logger, useCase string) *zap.Logger {
	if l == nil {
		return nil
	}
	return l.With(zap.String("Use Case", useCase))
}

func badRequest(e echo.Context, l *zap.Logger, err error, msg string) error {
	if l != nil {
		l.Error("failed to parse request", zap.String("reason", msg), zap.Error(err))
	}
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

func parseOptionalFloat(value, name string) (*float64, error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return nil, nil
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return nil, fmt.Errorf("%s must be a number", name)
	}
	return &v, nil
}

func parseRequiredFloat(value, name string) (float64, error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return 0, fmt.Errorf("%s is required", name)
	}

	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number", name)
	}
	return v, nil
}

func normalizeUploadedImageContentType(rawContentType, ext string) string {
	contentType := strings.ToLower(strings.TrimSpace(rawContentType))
	if idx := strings.Index(contentType, ";"); idx >= 0 {
		contentType = strings.TrimSpace(contentType[:idx])
	}

	if contentType == "" || contentType == echo.MIMEOctetStream || contentType == "binary/octet-stream" {
		if mapped, ok := extToMIME[strings.ToLower(ext)]; ok {
			return mapped
		}
	}

	return contentType
}

func requireJWTOwner(c echo.Context, ownerID uuid.UUID) error {
	jwtUserID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return fmt.Errorf("missing authentication")
	}
	if jwtUserID != ownerID {
		return fmt.Errorf("authenticated user does not match owner id")
	}
	return nil
}
