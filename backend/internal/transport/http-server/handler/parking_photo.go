package handler

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// ParkingPhotoService defines the application-layer contract for photo management.
type ParkingPhotoService interface {
	AddPhoto(ctx context.Context, ownerID, parkingID uuid.UUID, image []byte) (*aggregate.ParkingPhoto, error)
	UpdatePhoto(ctx context.Context, ownerID, parkingID, photoID uuid.UUID, isCover *bool, sortOrder *int) error
	DeletePhoto(ctx context.Context, ownerID, parkingID, photoID uuid.UUID) error
	ReorderPhotos(ctx context.Context, ownerID, parkingID uuid.UUID, photoIDs []uuid.UUID) error
}

// ParkingPhotoHandler handles HTTP requests for parking photo management.
type ParkingPhotoHandler struct {
	service ParkingPhotoService
	l       *zap.Logger
}

// NewParkingPhotoHandler constructs a ParkingPhotoHandler.
func NewParkingPhotoHandler(service ParkingPhotoService, logger *zap.Logger) *ParkingPhotoHandler {
	return &ParkingPhotoHandler{
		service: service,
		l:       logger,
	}
}

// AddParkingPhoto godoc
//
//	@Summary		Add parking photo
//	@Description	Uploads a new photo for a parking listing. Accepts multipart/form-data with a single "image" file part. The first photo automatically becomes the cover. Maximum 5 photos per listing.
//	@Tags			Parking Photos
//	@Accept			multipart/form-data
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string	true	"Parking ID (UUID)"
//	@Param			image		formData	file	true	"Image file"
//	@Success		201	{object}	response.Response			"Photo created"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401	{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403	{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{parking_id}/photos [post]
func (h *ParkingPhotoHandler) AddParkingPhoto(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "AddParkingPhoto")

	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	ownerID, ok := jwtOwnerID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "missing authentication"))
	}

	file, err := c.FormFile("image")
	if err != nil {
		return badRequest(c, logging, err, "image file is required")
	}

	src, err := file.Open()
	if err != nil {
		return badRequest(c, logging, err, "failed to open image file")
	}
	defer src.Close()

	imageBytes, err := io.ReadAll(src)
	if err != nil {
		return badRequest(c, logging, err, "failed to read image file")
	}
	if len(imageBytes) == 0 {
		return badRequest(c, logging, fmt.Errorf("empty file"), "image file must not be empty")
	}

	photo, err := h.service.AddPhoto(c.Request().Context(), ownerID, parkingID, imageBytes)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo added", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photo.ID.String()))
	return c.JSON(http.StatusCreated, response.NewOkResponse("parking photo added", response.ParkingPhotoFromEntity(photo)))
}

// UpdateParkingPhoto godoc
//
//	@Summary		Update parking photo metadata
//	@Description	Updates is_cover and/or sort_order for a photo. Does not replace the image bytes. Setting is_cover=true clears the previous cover.
//	@Tags			Parking Photos
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string						true	"Parking ID (UUID)"
//	@Param			request		body		request.UpdateParkingPhoto	true	"Update payload"
//	@Success		200	{object}	response.Response			"Updated"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401	{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403	{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404	{object}	response.APIErrorResponse	"Not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{parking_id}/photos [patch]
func (h *ParkingPhotoHandler) UpdateParkingPhoto(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateParkingPhoto")

	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	ownerID, ok := jwtOwnerID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "missing authentication"))
	}

	var req request.UpdateParkingPhoto
	if err = c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err = c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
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
//	@Description	Deletes a photo. If the deleted photo was the cover, the cover is reassigned to the first remaining photo.
//	@Tags			Parking Photos
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string						true	"Parking ID (UUID)"
//	@Param			request		body		request.DeleteParkingPhoto	true	"Delete payload"
//	@Success		200	{object}	response.Response			"Deleted"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401	{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403	{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404	{object}	response.APIErrorResponse	"Not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{parking_id}/photos [delete]
func (h *ParkingPhotoHandler) DeleteParkingPhoto(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeleteParkingPhoto")

	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	ownerID, ok := jwtOwnerID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "missing authentication"))
	}

	var req request.DeleteParkingPhoto
	if err = c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err = c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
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

// ReorderParkingPhotos godoc
//
//	@Summary		Reorder parking photos
//	@Description	Atomically sets the display order and cover photo for all photos of a parking listing. The photo_ids array must contain every photo ID for the parking in the desired order. Position 0 becomes the cover.
//	@Tags			Parking Photos
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string							true	"Parking ID (UUID)"
//	@Param			request		body		request.ReorderParkingPhotos	true	"Ordered list of all photo IDs"
//	@Success		200	{object}	response.Response			"Reordered"
//	@Failure		400	{object}	response.APIErrorResponse	"Bad request"
//	@Failure		401	{object}	response.APIErrorResponse	"Unauthorized"
//	@Failure		403	{object}	response.APIErrorResponse	"Forbidden"
//	@Failure		404	{object}	response.APIErrorResponse	"Not found"
//	@Failure		500	{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{parking_id}/photos/order [put]
func (h *ParkingPhotoHandler) ReorderParkingPhotos(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "ReorderParkingPhotos")

	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	ownerID, ok := jwtOwnerID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, response.NewErrorResponse(nil, "missing authentication"))
	}

	var req request.ReorderParkingPhotos
	if err = c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err = c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}

	photoIDs := make([]uuid.UUID, 0, len(req.PhotoIDs))
	for _, raw := range req.PhotoIDs {
		id, parseErr := uuid.Parse(raw)
		if parseErr != nil {
			return badRequest(c, logging, parseErr, "invalid photo_id: "+raw)
		}
		photoIDs = append(photoIDs, id)
	}

	if err = h.service.ReorderPhotos(c.Request().Context(), ownerID, parkingID, photoIDs); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photos reordered", zap.String("parking_id", parkingID.String()), zap.Int("count", len(photoIDs)))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photos reordered", nil))
}

// jwtOwnerID extracts the authenticated user UUID from the JWT context.
func jwtOwnerID(c echo.Context) (uuid.UUID, bool) {
	return utils.GetUserID(c.Request().Context())
}

// requireJWTOwner returns an error if the authenticated user (from JWT context)
// does not match ownerID. Used by the parking creation handler.
func requireJWTOwner(c echo.Context, ownerID uuid.UUID) error {
	jwtUserID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return fmt.Errorf("missing authentication")
	}
	if jwtUserID != ownerID {
		return fmt.Errorf("authenticated user does not match owner_id")
	}
	return nil
}
