package handler

import (
	"context"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"go.uber.org/zap"
	"net/http"

	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// ParkingPhotoService ...
type ParkingPhotoService interface {
	AddPhoto(ctx context.Context, ownerID, parkingID uuid.UUID, image []byte) (*aggregate.ParkingPhoto, error)
	UpdatePhoto(ctx context.Context, ownerID, parkingID, photoID uuid.UUID, isCover *bool, sortOrder *int) error
	DeletePhoto(ctx context.Context, ownerID, parkingID, photoID uuid.UUID) error
}

// ParkingPhotoHandler ...
type ParkingPhotoHandler struct {
	service ParkingPhotoService
	l       *zap.Logger
}

// NewParkingPhotoHandler ...
func NewParkingPhotoHandler(service ParkingPhotoService, logger *zap.Logger) *ParkingPhotoHandler {
	return &ParkingPhotoHandler{
		service: service,
		l:       logger,
	}
}

// AddParkingPhoto godoc
//
//	@Summary		Add parking photo
//	@Description	Adds a photo to a parking listing.
//	@Tags			ParkingPhotos
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			request		body		request.AddParkingPhoto		true	"Add photo payload (includes owner_id)"
//	@Success		201			{object}	response.Response			"Created"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403			{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{parking_id}/photos [post]
func (h *ParkingPhotoHandler) AddParkingPhoto(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "AddParkingPhoto")

	var req request.AddParkingPhoto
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
	ownerID, err := uuid.Parse(req.OwnerID)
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

// UpdateParkingPhoto godoc
//
//	@Summary		Update parking photo
//	@Description	Updates cover flag or sort order for a parking photo.
//	@Tags			ParkingPhotos
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			request		body		request.UpdateParkingPhoto	true	"Update photo payload (includes owner_id and photo_id)"
//	@Success		200			{object}	response.Response			"Updated"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403			{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404			{object}	response.APIErrorResponse	"Not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{parking_id}/photos [patch]
func (h *ParkingPhotoHandler) UpdateParkingPhoto(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateParkingPhoto")

	var req request.UpdateParkingPhoto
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

	ownerID, err := uuid.Parse(req.OwnerID)
	if err != nil {
		return badRequest(c, logging, err, "invalid owner_id")
	}
	photoID, err := uuid.Parse(req.PhotoID)
	if err != nil {
		return badRequest(c, logging, err, "invalid photo_id")
	}

	if err = h.service.UpdatePhoto(c.Request().Context(), ownerID, parkingID, photoID, req.IsCover, req.SortOrder); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo updated", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photoID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photo updated", nil))
}

// DeleteParkingPhoto godoc
//
//	@Summary		Delete parking photo
//	@Description	Deletes a parking photo.
//	@Tags			ParkingPhotos
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			request		body		request.DeleteParkingPhoto	true	"Delete photo payload (includes owner_id and photo_id)"
//	@Success		200			{object}	response.Response			"Deleted"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403			{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404			{object}	response.APIErrorResponse	"Not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{parking_id}/photos [delete]
func (h *ParkingPhotoHandler) DeleteParkingPhoto(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeleteParkingPhoto")

	var req request.DeleteParkingPhoto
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

	ownerID, err := uuid.Parse(req.OwnerID)
	if err != nil {
		return badRequest(c, logging, err, "invalid owner_id")
	}
	photoID, err := uuid.Parse(req.PhotoID)
	if err != nil {
		return badRequest(c, logging, err, "invalid photo_id")
	}

	if err = h.service.DeletePhoto(c.Request().Context(), ownerID, parkingID, photoID); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo deleted", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photoID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photo deleted", nil))
}
