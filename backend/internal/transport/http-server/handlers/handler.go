package handlers

import (
	"context"
	"errors"
	"fmt"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"net/http"
	"strings"
)

// TODO: remake here

type ParkingPhotoService interface {
	AddPhoto(ctx context.Context, ownerID, parkingID uuid.UUID, image []byte) (*entities.ParkingPhoto, error)
	UpdatePhoto(ctx context.Context, ownerID, parkingID, photoID uuid.UUID, isCover *bool, sortOrder *int) error
	DeletePhoto(ctx context.Context, ownerID, parkingID, photoID uuid.UUID) error
}

type Handler struct {
	parkingService      ParkingService
	parkingPhotoService ParkingPhotoService
	logger              *zap.Logger
}

func NewHandler(
	parkingService ParkingService,
	parkingPhotoService ParkingPhotoService,
	logger *zap.Logger,
) *Handler {
	return &Handler{
		parkingService:      parkingService,
		parkingPhotoService: parkingPhotoService,
		logger:              logger,
	}
}

func (h *Handler) handleError(c echo.Context, err error) error {
	status, message := mapError(err)
	if status >= http.StatusInternalServerError && h.logger != nil {
		h.logger.Error("http handler error", zap.Error(err))
	}
	return c.JSON(status, map[string]string{"error": message})
}

func mapError(err error) (int, string) {
	switch {
	case errors.Is(err, errs.ErrParkingPhotoNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, errs.ErrParkingNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, errs.ErrNotOwner):
		return http.StatusForbidden, err.Error()
	case errors.Is(err, errs.ErrMaxPhotosReached):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, errs.ErrPhotoNotBelonging):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, errs.ErrPriceNotPositive):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, errs.ErrMissingRequiredFields):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, errs.ErrEntryCodeRequired):
		return http.StatusBadRequest, err.Error()
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}

func loggerWithUsecase(l *zap.Logger, useCase string) *zap.Logger {
	if l == nil {
		return nil
	}
	return l.With(zap.String("Use Case", useCase))
}

func badRequest(c echo.Context, msg string) error {
	return c.JSON(http.StatusBadRequest, map[string]string{"error": msg})
}

func parseUUIDParam(c echo.Context, key string) (uuid.UUID, error) {
	return parseUUIDField(key, c.Param(key))
}

func parseUUIDField(name, value string) (uuid.UUID, error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return uuid.Nil, fmt.Errorf("%s is required", name)
	}

	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s must be a valid UUID", name)
	}
	return id, nil
}
