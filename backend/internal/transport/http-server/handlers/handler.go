package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// TODO: add error struct

type ParkingPhotoService interface {
	AddPhoto(ctx context.Context, ownerID, parkingID uuid.UUID, image []byte) (*aggregates.ParkingPhoto, error)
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
	case errors.Is(err, errs.ErrorParkingPhotoNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, errs.ErrorParkingNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, errs.ErrorNotOwner):
		return http.StatusForbidden, err.Error()
	case errors.Is(err, errs.ErrorMaxPhotosReached):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, errs.ErrorPhotoNotBelonging):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, errs.ErrorPriceNotPositive):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, errs.ErrorMissingRequiredFields):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, errs.ErrorEntryCodeRequired):
		return http.StatusBadRequest, err.Error()
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}
