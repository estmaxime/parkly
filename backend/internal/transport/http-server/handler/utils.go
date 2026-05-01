package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/PureTeamLead/parkly/pkg/validation"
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

func validationError(e echo.Context, l *zap.Logger, err error) error {
	var ve *validation.ValidationError
	if errors.As(err, &ve) {
		if l != nil {
			l.Warn("validation failed", zap.Any("fields", ve.Fields()))
		}
		return e.JSON(http.StatusBadRequest, response.NewValidationErrorResponse(ve.Fields()))
	}
	return badRequest(e, l, err, "validation failed")
}

// unauthorized emits a 401 response through the unified error pipeline.
// Use at call sites that previously did inline `c.JSON(401, ...)`.
func unauthorized(c echo.Context, l *zap.Logger) error {
	return handleError(c, errs.ErrUnauthenticated("missing authentication"), l)
}

// forbiddenNotOwner emits a 403 through the unified pipeline for
// ownership-mismatch cases. Kept distinct from unauthorized to preserve
// the 401 vs 403 semantic split.
func forbiddenNotOwner(c echo.Context, l *zap.Logger, msg string) error {
	return handleError(c, errs.ErrNotOwner(msg), l)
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
		return errs.ErrUnauthenticated("missing authentication")
	}
	if jwtUserID != ownerID {
		return errs.ErrNotOwner("authenticated user does not match owner id")
	}
	return nil
}
