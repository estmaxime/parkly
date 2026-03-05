package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"parkly-backend/internal/domain/entities"
	apperrs "parkly-backend/internal/infrastructure/errs"
	repoerrors "parkly-backend/internal/repositories/errors"
	svc "parkly-backend/internal/services"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type ParkingService interface {
	ExploreList(ctx context.Context, f svc.ExploreFilter) ([]svc.ExploreItem, error)
	GetPublicDetails(ctx context.Context, id uuid.UUID) (*svc.ParkingDetails, error)
	CreateListing(ctx context.Context, ownerID uuid.UUID, in svc.CreateListingInput) (*entities.Parking, error)
	ListMySpots(ctx context.Context, ownerID uuid.UUID) ([]*entities.Parking, error)
	GetMySpot(ctx context.Context, ownerID, parkingID uuid.UUID) (*svc.ParkingDetails, error)
	UpdateSpotDetails(ctx context.Context, ownerID, parkingID uuid.UUID, in svc.UpdateDetailsInput) error
	UpdateLocation(ctx context.Context, ownerID, parkingID uuid.UUID, in svc.UpdateLocationInput) error
	UpdatePricing(ctx context.Context, ownerID, parkingID uuid.UUID, in svc.UpdatePricingInput) error
	UpdateRules(ctx context.Context, ownerID, parkingID uuid.UUID, in svc.UpdateRulesInput) error
	PublishListing(ctx context.Context, ownerID, parkingID uuid.UUID) error
}

type ParkingPhotoService interface {
	AddPhoto(ctx context.Context, ownerID, parkingID uuid.UUID, image []byte) (*entities.ParkingPhoto, error)
	UpdatePhoto(ctx context.Context, ownerID, parkingID, photoID uuid.UUID, isCover *bool, sortOrder *int) error
	DeletePhoto(ctx context.Context, ownerID, parkingID, photoID uuid.UUID) error
}

type Handler struct {
	parkingService      ParkingService
	parkingPhotoService ParkingPhotoService
	logger              *zap.Logger
	signingKey          string
}

func NewHandler(
	parkingService ParkingService,
	parkingPhotoService ParkingPhotoService,
	logger *zap.Logger,
	signingKey string,
) *Handler {
	return &Handler{
		parkingService:      parkingService,
		parkingPhotoService: parkingPhotoService,
		logger:              logger,
		signingKey:          signingKey,
	}
}

func (h *Handler) GetSigningKey() string {
	return h.signingKey
}

func (h *Handler) handleError(c echo.Context, err error) error {
	status, message := mapError(err)
	if status >= http.StatusInternalServerError && h.logger != nil {
		h.logger.Error("http handler error", zap.Error(err))
	}
	return c.JSON(status, map[string]string{"error": message})
}

func mapError(err error) (int, string) {
	var parkingNotFound *repoerrors.ParkingNotFoundError
	var photoNotFound *repoerrors.ParkingPhotoNotFoundError

	switch {
	case errors.As(err, &parkingNotFound):
		return http.StatusNotFound, err.Error()
	case errors.As(err, &photoNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, apperrs.ErrPhotoNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, apperrs.ErrNotOwner):
		return http.StatusForbidden, err.Error()
	case errors.Is(err, apperrs.ErrMaxPhotosReached):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, apperrs.ErrPhotoNotBelonging):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, apperrs.ErrPriceNotPositive):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, apperrs.ErrMissingRequiredFields):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, apperrs.ErrEntryCodeRequired):
		return http.StatusBadRequest, err.Error()
	default:
		return http.StatusInternalServerError, "internal server error"
	}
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
