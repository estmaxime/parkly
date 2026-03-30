package handlers

import (
	"context"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"go.uber.org/zap"
	"net/http"

	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type ParkingPhotoService interface {
	AddPhoto(ctx context.Context, ownerID, parkingID uuid.UUID, image []byte) (*aggregates.ParkingPhoto, error)
	UpdatePhoto(ctx context.Context, ownerID, parkingID, photoID uuid.UUID, isCover *bool, sortOrder *int) error
	DeletePhoto(ctx context.Context, ownerID, parkingID, photoID uuid.UUID) error
}

type ParkingPhotoHandler struct {
	service ParkingPhotoService
	l       *zap.Logger
}

func NewParkingPhotoHandler(service ParkingPhotoService, logger *zap.Logger) *ParkingPhotoHandler {
	return &ParkingPhotoHandler{
		service: service,
		l:       logger,
	}
}

func (h *ParkingPhotoHandler) AddParkingPhoto(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "AddParkingPhoto")

	var req request.AddParkingPhotoRequest
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}

	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}
	ownerID, err := parseUUIDParam(c, "owner_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid owner_id")
	}

	photo, err := h.service.AddPhoto(c.Request().Context(), ownerID, parkingID, req.Image)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo added", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photo.ID.String()))
	return c.JSON(http.StatusCreated, response.NewOkResponse("parking photo added", photo))
}

func (h *ParkingPhotoHandler) UpdateParkingPhoto(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateParkingPhoto")

	var req request.UpdateParkingPhotoRequest
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}

	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	photoID, err := parseUUIDParam(c, "photo_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid photo_id")
	}

	ownerID, err := parseUUIDParam(c, "owner_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid owner_id")
	}

	if err = h.service.UpdatePhoto(c.Request().Context(), ownerID, parkingID, photoID, req.IsCover, req.SortOrder); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo updated", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photoID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photo updated", nil))
}

func (h *ParkingPhotoHandler) DeleteParkingPhoto(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeleteParkingPhoto")

	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	photoID, err := parseUUIDParam(c, "photo_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid photo_id")
	}

	ownerID, err := parseUUIDParam(c, "owner_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid owner_id")
	}

	if err = h.service.DeletePhoto(c.Request().Context(), ownerID, parkingID, photoID); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo deleted", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photoID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photo deleted", nil))
}
