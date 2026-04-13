package handler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/request"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type ParkingPhotoService interface {
	UploadPhotoWithFile(ctx context.Context, parkingID uuid.UUID, contentType string, body io.Reader) (*aggregate.ParkingPhoto, error)
	UploadPhotoURL(ctx context.Context, parkingID uuid.UUID, contentType string) (string, uuid.UUID, error)
	ConfirmPhotoUpload(ctx context.Context, parkingID, photoID uuid.UUID, contentType string) (*aggregate.ParkingPhoto, error)
	DownloadPhotoFile(ctx context.Context, photoID uuid.UUID) (io.ReadCloser, string, error)
	DownloadPhotoURL(ctx context.Context, photoID uuid.UUID) (string, error)
	UpdatePhoto(ctx context.Context, parkingID, photoID uuid.UUID, isCover *bool, sortOrder *int) error
	DeletePhoto(ctx context.Context, parkingID, photoID uuid.UUID) error
	ReorderPhotos(ctx context.Context, parkingID uuid.UUID, photoIDs []uuid.UUID) error
	BulkUploadPhotos(ctx context.Context, parkingID uuid.UUID, inputs []appdto.PhotoUploadInput) ([]*aggregate.ParkingPhoto, error)
}

type ParkingPhotoHandler struct {
	service ParkingPhotoService
	l       *zap.Logger
}

func NewParkingPhotoHandler(service ParkingPhotoService, logger *zap.Logger) *ParkingPhotoHandler {
	return &ParkingPhotoHandler{service: service, l: logger}
}

// AddParkingPhoto godoc
//
//	@Summary		Add parking photo
//	@Description	Uploads a parking photo directly as multipart form data.
//	@Tags			ParkingPhotos
//	@Accept			multipart/form-data
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			image		formData	file					true	"Parking photo file"
//	@Success		201			{object}	response.Response		"Parking photo added"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404			{object}	response.APIErrorResponse	"Parking not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{parking_id}/photos [post]
func (h *ParkingPhotoHandler) AddParkingPhoto(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "AddParkingPhoto")
	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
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

	contentType := file.Header.Get("Content-Type")
	contentType = normalizeUploadedImageContentType(contentType, filepath.Ext(file.Filename))
	if contentType == "" {
		return badRequest(c, logging, fmt.Errorf("missing content-type"), "image content type is required")
	}

	photo, err := h.service.UploadPhotoWithFile(c.Request().Context(), parkingID, contentType, src)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo added", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photo.ID.String()))
	return c.JSON(http.StatusCreated, response.NewOkResponse("parking photo added", response.ParkingPhotoFromEntity(photo)))
}

// CreateParkingPhotoUploadURL godoc
//
//	@Summary		Create parking photo upload URL
//	@Description	Creates a presigned upload URL for a parking photo.
//	@Tags			ParkingPhotos
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string								true	"Parking ID (UUID)"
//	@Param			request		body		request.CreateParkingPhotoUploadURL	true	"Parking photo upload URL payload"
//	@Success		200			{object}	response.Response					"Parking photo upload URL created"
//	@Failure		400			{object}	response.APIErrorResponse			"Bad request"
//	@Failure		404			{object}	response.APIErrorResponse			"Parking not found"
//	@Failure		500			{object}	response.APIErrorResponse			"Internal server error"
//	@Router			/parkings/{parking_id}/photos/upload-url [post]
func (h *ParkingPhotoHandler) CreateParkingPhotoUploadURL(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CreateParkingPhotoUploadURL")
	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	var req request.CreateParkingPhotoUploadURL
	if err = c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err = c.Validate(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}

	uploadURL, photoID, err := h.service.UploadPhotoURL(c.Request().Context(), parkingID, req.ContentType)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("parking photo upload url created", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photoID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photo upload url created", response.ParkingPhotoUploadURLResponse{PhotoID: photoID.String(), UploadURL: uploadURL}))
}

// ConfirmParkingPhotoUpload godoc
//
//	@Summary		Confirm parking photo upload
//	@Description	Confirms a previously uploaded parking photo and persists it.
//	@Tags			ParkingPhotos
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string								true	"Parking ID (UUID)"
//	@Param			request		body		request.ConfirmParkingPhotoUpload	true	"Parking photo confirmation payload"
//	@Success		200			{object}	response.Response					"Parking photo upload confirmed"
//	@Failure		400			{object}	response.APIErrorResponse			"Bad request"
//	@Failure		404			{object}	response.APIErrorResponse			"Parking or photo not found"
//	@Failure		500			{object}	response.APIErrorResponse			"Internal server error"
//	@Router			/parkings/{parking_id}/photos/confirm [post]
func (h *ParkingPhotoHandler) ConfirmParkingPhotoUpload(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "ConfirmParkingPhotoUpload")
	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}

	var req request.ConfirmParkingPhotoUpload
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

	photo, err := h.service.ConfirmPhotoUpload(c.Request().Context(), parkingID, photoID, req.ContentType)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo upload confirmed", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photoID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photo upload confirmed", response.ParkingPhotoFromEntity(photo)))
}

// GetParkingPhotoDownloadURL godoc
//
//	@Summary		Get parking photo download URL
//	@Description	Returns a signed download URL for the specified parking photo.
//	@Tags			ParkingPhotos
//	@Produce		json
//	@Security		parkly_access
//	@Param			photo_id	path		string					true	"Photo ID (UUID)"
//	@Success		200			{object}	response.Response		"Parking photo download URL created"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404			{object}	response.APIErrorResponse	"Photo not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parking-photos/{photo_id}/url [get]
func (h *ParkingPhotoHandler) GetParkingPhotoDownloadURL(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetParkingPhotoDownloadURL")
	photoID, err := parseUUIDParam(c, "photo_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid photo_id")
	}

	downloadURL, err := h.service.DownloadPhotoURL(c.Request().Context(), photoID)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo download url created", zap.String("photo_id", photoID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photo download url created", response.ParkingPhotoDownloadURLResponse{PhotoID: photoID.String(), DownloadURL: downloadURL}))
}

// UpdateParkingPhoto godoc
//
//	@Summary		Update parking photo
//	@Description	Updates parking photo metadata such as cover flag or sort order.
//	@Tags			ParkingPhotos
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string						true	"Parking ID (UUID)"
//	@Param			request		body		request.UpdateParkingPhoto	true	"Parking photo update payload"
//	@Success		200			{object}	response.Response			"Parking photo updated"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404			{object}	response.APIErrorResponse	"Parking or photo not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{parking_id}/photos [patch]
func (h *ParkingPhotoHandler) UpdateParkingPhoto(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateParkingPhoto")
	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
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

	if err = h.service.UpdatePhoto(c.Request().Context(), parkingID, photoID, req.IsCover, req.SortOrder); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo updated", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photoID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photo updated", nil))
}

// DeleteParkingPhoto godoc
//
//	@Summary		Delete parking photo
//	@Description	Deletes a parking photo from the specified parking listing.
//	@Tags			ParkingPhotos
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string						true	"Parking ID (UUID)"
//	@Param			request		body		request.DeleteParkingPhoto	true	"Parking photo delete payload"
//	@Success		200			{object}	response.Response			"Parking photo deleted"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404			{object}	response.APIErrorResponse	"Parking or photo not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{parking_id}/photos [delete]
func (h *ParkingPhotoHandler) DeleteParkingPhoto(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeleteParkingPhoto")
	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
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

	if err = h.service.DeletePhoto(c.Request().Context(), parkingID, photoID); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo deleted", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photoID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photo deleted", nil))
}

// GetParkingPhotoFile godoc
//
//	@Summary		Download parking photo file
//	@Description	Streams the stored parking photo file.
//	@Tags			ParkingPhotos
//	@Produce		octet-stream
//	@Security		parkly_access
//	@Param			photo_id	path		string					true	"Photo ID (UUID)"
//	@Success		200			{file}		file					"Parking photo file stream"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404			{object}	response.APIErrorResponse	"Photo not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parking-photos/{photo_id}/file [get]
func (h *ParkingPhotoHandler) GetParkingPhotoFile(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetParkingPhotoFile")
	photoID, err := parseUUIDParam(c, "photo_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid photo_id")
	}

	body, contentType, err := h.service.DownloadPhotoFile(c.Request().Context(), photoID)
	if err != nil {
		return handleError(c, err, logging)
	}
	defer body.Close()

	logging.Info("streaming parking photo file", zap.String("photo_id", photoID.String()))
	return c.Stream(http.StatusOK, contentType, body)
}

// ReorderParkingPhotos godoc
//
//	@Summary		Reorder parking photos
//	@Description	Updates the display order of parking photos for a listing.
//	@Tags			ParkingPhotos
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string								true	"Parking ID (UUID)"
//	@Param			request		body		request.ReorderParkingPhotos		true	"Parking photo reorder payload"
//	@Success		200			{object}	response.Response					"Parking photos reordered"
//	@Failure		400			{object}	response.APIErrorResponse			"Bad request"
//	@Failure		404			{object}	response.APIErrorResponse			"Parking or photo not found"
//	@Failure		500			{object}	response.APIErrorResponse			"Internal server error"
//	@Router			/parkings/{parking_id}/photos/order [put]
func (h *ParkingPhotoHandler) ReorderParkingPhotos(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "ReorderParkingPhotos")
	parkingID, err := parseUUIDParam(c, "parking_id")
	if err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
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

	if err = h.service.ReorderPhotos(c.Request().Context(), parkingID, photoIDs); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photos reordered", zap.String("parking_id", parkingID.String()), zap.Int("count", len(photoIDs)))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photos reordered", nil))
}
