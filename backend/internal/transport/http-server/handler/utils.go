package handler

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

var allowedImageExtensions = map[string]struct{}{
	".jpg":  {},
	".jpeg": {},
	".png":  {},
}

var allowedImageMIMETypes = map[string]struct{}{
	"image/jpeg": {},
	"image/png":  {},
}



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
	return e.JSON(http.StatusBadRequest, response.NewErrorResponse(nil, msg))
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

func readAndValidateImageUpload(fh *multipart.FileHeader) ([]byte, error) {
	if fh == nil {
		return nil, fmt.Errorf("image file is required")
	}

	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(fh.Filename)))
	if _, ok := allowedImageExtensions[ext]; !ok {
		return nil, fmt.Errorf("unsupported image format; allowed: .jpg, .jpeg, .png")
	}

	file, err := fh.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open image file: %w", err)
	}
	defer file.Close()

	imageBytes, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read image file: %w", err)
	}
	if len(imageBytes) == 0 {
		return nil, fmt.Errorf("image file must not be empty")
	}

	detectedContentType := http.DetectContentType(imageBytes)
	if _, ok := allowedImageMIMETypes[detectedContentType]; !ok {
		return nil, fmt.Errorf("unsupported image content type %q; allowed: image/jpeg, image/png", detectedContentType)
	}

	return imageBytes, nil
}
