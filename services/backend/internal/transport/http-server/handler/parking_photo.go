package handler

import (
	"context"
	"fmt"
	"io"
	"net/http"

	appdto "github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/transport/http-server/dto/request"
	"github.com/estmaxime/parkly/internal/transport/http-server/dto/response"
	"github.com/estmaxime/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type ParkingPhotoService interface {
	UploadPhotoWithFile(
		ctx context.Context,
		userID, parkingID uuid.UUID,
		role, contentType string,
		body io.Reader,
	) (*aggregate.ParkingPhoto, error)
	UploadPhotoURL(ctx context.Context, userID, parkingID uuid.UUID, role, contentType string) (string, uuid.UUID, error)
	ConfirmPhotoUpload(
		ctx context.Context,
		userID, parkingID, photoID uuid.UUID,
		role, contentType string,
	) (*aggregate.ParkingPhoto, error)
	DownloadPhotoFile(ctx context.Context, photoID uuid.UUID) (io.ReadCloser, string, error)
	DownloadPhotoURL(ctx context.Context, photoID uuid.UUID) (string, error)
	UpdatePhoto(ctx context.Context, userID, parkingID, photoID uuid.UUID, role string, isCover *bool, sortOrder *int) error
	DeletePhoto(ctx context.Context, userID, parkingID, photoID uuid.UUID, role string) error
	ReorderPhotos(ctx context.Context, userID, parkingID uuid.UUID, role string, photoIDs []uuid.UUID) error
	BulkUploadPhotos(
		ctx context.Context,
		userID, parkingID uuid.UUID,
		role string,
		inputs []appdto.PhotoUploadInput,
	) ([]*aggregate.ParkingPhoto, error)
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
//	@Summary		Upload parking photo (multipart)
//	@Description	Uploads an image as multipart/form-data and attaches it to the parking listing.
//	@Tags			Parking Photos
//	@Accept			multipart/form-data
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			image		formData	file					true	"Image file (jpg, jpeg, png, webp)"
//	@Success		201			{object}	response.Response		"Photo added"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403			{object}	response.APIErrorResponse	"Not the listing's owner or an admin"
//	@Failure		404			{object}	response.APIErrorResponse	"Parking not found"
//	@Failure		409			{object}	response.APIErrorResponse	"Photo already exists"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{parking_id}/photos [post]
func (h *ParkingPhotoHandler) AddParkingPhoto(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "AddParkingPhoto")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	role, _ := utils.GetUserRole(c.Request().Context())

	var p request.AddParkingPhoto
	if err := c.Bind(&p); err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}
	if err := c.Validate(&p); err != nil {
		return validationError(c, logging, err)
	}
	parkingID, _ := uuid.Parse(p.ParkingID)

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
	if contentType == "" {
		return badRequest(c, logging, fmt.Errorf("missing content-type"), "image content type is required")
	}

	photo, err := h.service.UploadPhotoWithFile(c.Request().Context(), userID, parkingID, role, contentType, src)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo added", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photo.ID.String()))
	return c.JSON(http.StatusCreated, response.NewOkResponse("parking photo added", response.ParkingPhotoFromEntity(photo)))
}

// CreateParkingPhotoUploadURL godoc
//
//	@Summary		Create parking photo presigned upload URL
//	@Description	Returns a presigned S3 PUT URL and the photo ID. Client uploads directly to S3 then calls /confirm.
//	@Tags			Parking Photos
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string									true	"Parking ID (UUID)"
//	@Param			request		body		request.CreateParkingPhotoUploadURL		true	"Content-type of the image"
//	@Success		200			{object}	response.Response						"Upload URL and photo ID returned"
//	@Failure		400			{object}	response.APIErrorResponse				"Bad request"
//	@Failure		403			{object}	response.APIErrorResponse				"Not the listing's owner or an admin"
//	@Failure		404			{object}	response.APIErrorResponse				"Parking not found"
//	@Failure		500			{object}	response.APIErrorResponse				"Internal server error"
//	@Router			/parkings/{parking_id}/photos/upload-url [post]
func (h *ParkingPhotoHandler) CreateParkingPhotoUploadURL(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "CreateParkingPhotoUploadURL")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	role, _ := utils.GetUserRole(c.Request().Context())

	var req request.CreateParkingPhotoUploadURL
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	parkingID, _ := uuid.Parse(req.ParkingID)

	uploadURL, photoID, err := h.service.UploadPhotoURL(c.Request().Context(), userID, parkingID, role, req.ContentType)
	if err != nil {
		return handleError(c, err, logging)
	}

	logging.Info("parking photo upload url created", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photoID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photo upload url created", response.ParkingPhotoUploadURLResponse{PhotoID: photoID.String(), UploadURL: uploadURL}))
}

// ConfirmParkingPhotoUpload godoc
//
//	@Summary		Confirm parking photo upload
//	@Description	Persists photo metadata after the client has PUT the file to the presigned URL.
//	@Tags			Parking Photos
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string								true	"Parking ID (UUID)"
//	@Param			request		body		request.ConfirmParkingPhotoUpload	true	"Photo ID and content-type"
//	@Success		200			{object}	response.Response					"Photo confirmed"
//	@Failure		400			{object}	response.APIErrorResponse			"Bad request"
//	@Failure		403			{object}	response.APIErrorResponse			"Not the listing's owner or an admin"
//	@Failure		404			{object}	response.APIErrorResponse			"Parking or photo not found"
//	@Failure		500			{object}	response.APIErrorResponse			"Internal server error"
//	@Router			/parkings/{parking_id}/photos/confirm [post]
func (h *ParkingPhotoHandler) ConfirmParkingPhotoUpload(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "ConfirmParkingPhotoUpload")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	role, _ := utils.GetUserRole(c.Request().Context())

	var req request.ConfirmParkingPhotoUpload
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	parkingID, _ := uuid.Parse(req.ParkingID)
	photoID, _ := uuid.Parse(req.PhotoID)

	photo, err := h.service.ConfirmPhotoUpload(c.Request().Context(), userID, parkingID, photoID, role, req.ContentType)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo upload confirmed", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photoID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photo upload confirmed", response.ParkingPhotoFromEntity(photo)))
}

// GetParkingPhotoDownloadURL godoc
//
//	@Summary		Get parking photo presigned download URL
//	@Description	Returns a presigned S3 GET URL for the specified parking photo.
//	@Tags			Parking Photos
//	@Produce		json
//	@Security		parkly_access
//	@Param			photo_id	path		string					true	"Photo ID (UUID)"
//	@Success		200			{object}	response.Response		"Download URL returned"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404			{object}	response.APIErrorResponse	"Photo not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parking-photos/{photo_id}/url [get]
func (h *ParkingPhotoHandler) GetParkingPhotoDownloadURL(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetParkingPhotoDownloadURL")

	var pp request.PhotoParam
	if err := c.Bind(&pp); err != nil {
		return badRequest(c, logging, err, "invalid photo_id")
	}
	if err := c.Validate(&pp); err != nil {
		return validationError(c, logging, err)
	}
	photoID, _ := uuid.Parse(pp.PhotoID)

	downloadURL, err := h.service.DownloadPhotoURL(c.Request().Context(), photoID)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo download url created", zap.String("photo_id", pp.PhotoID))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photo download url created", response.ParkingPhotoDownloadURLResponse{PhotoID: pp.PhotoID, DownloadURL: downloadURL}))
}

// UpdateParkingPhoto godoc
//
//	@Summary		Update parking photo metadata
//	@Description	Sets the cover flag or sort order for a parking photo.
//	@Tags			Parking Photos
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string						true	"Parking ID (UUID)"
//	@Param			request		body		request.UpdateParkingPhoto	true	"Photo ID and fields to update"
//	@Success		200			{object}	response.Response			"Photo updated"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403			{object}	response.APIErrorResponse	"Not the listing's owner or an admin"
//	@Failure		404			{object}	response.APIErrorResponse	"Parking or photo not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{parking_id}/photos [patch]
func (h *ParkingPhotoHandler) UpdateParkingPhoto(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "UpdateParkingPhoto")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	role, _ := utils.GetUserRole(c.Request().Context())

	var req request.UpdateParkingPhoto
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	parkingID, _ := uuid.Parse(req.ParkingID)
	photoID, _ := uuid.Parse(req.PhotoID)

	err := h.service.UpdatePhoto(c.Request().Context(), userID, parkingID, photoID, role, req.IsCover, req.SortOrder)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo updated", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photoID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photo updated", nil))
}

// DeleteParkingPhoto godoc
//
//	@Summary		Delete parking photo
//	@Description	Removes a photo from the parking listing.
//	@Tags			Parking Photos
//	@Accept			json
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string						true	"Parking ID (UUID)"
//	@Param			request		body		request.DeleteParkingPhoto	true	"Photo ID to delete"
//	@Success		200			{object}	response.Response			"Photo deleted"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403			{object}	response.APIErrorResponse	"Not the listing's owner or an admin"
//	@Failure		404			{object}	response.APIErrorResponse	"Parking or photo not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{parking_id}/photos [delete]
func (h *ParkingPhotoHandler) DeleteParkingPhoto(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "DeleteParkingPhoto")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	role, _ := utils.GetUserRole(c.Request().Context())

	var req request.DeleteParkingPhoto
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	parkingID, _ := uuid.Parse(req.ParkingID)
	photoID, _ := uuid.Parse(req.PhotoID)

	if err := h.service.DeletePhoto(c.Request().Context(), userID, parkingID, photoID, role); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photo deleted", zap.String("parking_id", parkingID.String()), zap.String("photo_id", photoID.String()))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photo deleted", nil))
}

// GetParkingPhotoFile godoc
//
//	@Summary		Stream parking photo file
//	@Description	Streams the parking photo binary directly.
//	@Tags			Parking Photos
//	@Produce		octet-stream
//	@Security		parkly_access
//	@Param			photo_id	path		string					true	"Photo ID (UUID)"
//	@Success		200			{file}		binary					"Image binary"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		404			{object}	response.APIErrorResponse	"Photo not found"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parking-photos/{photo_id}/file [get]
func (h *ParkingPhotoHandler) GetParkingPhotoFile(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "GetParkingPhotoFile")

	var pp request.PhotoParam
	if err := c.Bind(&pp); err != nil {
		return badRequest(c, logging, err, "invalid photo_id")
	}
	if err := c.Validate(&pp); err != nil {
		return validationError(c, logging, err)
	}
	photoID, _ := uuid.Parse(pp.PhotoID)

	body, contentType, err := h.service.DownloadPhotoFile(c.Request().Context(), photoID)
	if err != nil {
		return handleError(c, err, logging)
	}
	defer body.Close()

	logging.Info("streaming parking photo file", zap.String("photo_id", pp.PhotoID))
	return c.Stream(http.StatusOK, contentType, body)
}

// BulkUploadParkingPhotos godoc
//
//	@Summary		Bulk upload parking photos
//	@Description	Uploads multiple photos at once for a parking listing. Files are provided as multipart/form-data under the "images" field.
//	@Tags			Parking Photos
//	@Accept			multipart/form-data
//	@Produce		json
//	@Security		parkly_access
//	@Param			parking_id	path		string					true	"Parking ID (UUID)"
//	@Param			images		formData	file					true	"Image files (jpg, jpeg, png, webp) — repeat field for multiple files"
//	@Success		201			{object}	response.Response		"Photos uploaded"
//	@Failure		400			{object}	response.APIErrorResponse	"Bad request"
//	@Failure		403			{object}	response.APIErrorResponse	"Not the listing's owner or an admin"
//	@Failure		404			{object}	response.APIErrorResponse	"Parking not found"
//	@Failure		422			{object}	response.APIErrorResponse	"Photo limit exceeded"
//	@Failure		500			{object}	response.APIErrorResponse	"Internal server error"
//	@Router			/parkings/{parking_id}/photos/bulk [post]
func (h *ParkingPhotoHandler) BulkUploadParkingPhotos(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "BulkUploadParkingPhotos")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	role, _ := utils.GetUserRole(c.Request().Context())

	var req request.BulkAddParkingPhotos
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid parking_id")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	parkingID, _ := uuid.Parse(req.ParkingID)

	if err := c.Request().ParseMultipartForm(32 << 20); err != nil {
		return badRequest(c, logging, err, "failed to parse multipart form")
	}

	fileHeaders := c.Request().MultipartForm.File["images"]
	if len(fileHeaders) == 0 {
		return badRequest(c, logging, fmt.Errorf("no images provided"), "at least one image is required")
	}

	inputs := make([]appdto.PhotoUploadInput, 0, len(fileHeaders))
	closers := make([]io.Closer, 0, len(fileHeaders))
	defer func() {
		for _, cl := range closers {
			_ = cl.Close()
		}
	}()

	for _, fh := range fileHeaders {
		src, err := fh.Open()
		if err != nil {
			return badRequest(c, logging, err, "failed to open uploaded file")
		}
		closers = append(closers, src)

		ct := fh.Header.Get("Content-Type")
		if ct == "" {
			return badRequest(c, logging, fmt.Errorf("missing content-type for %s", fh.Filename), "each file must include a Content-Type header")
		}
		inputs = append(inputs, appdto.PhotoUploadInput{ContentType: ct, Body: src})
	}

	photos, err := h.service.BulkUploadPhotos(c.Request().Context(), userID, parkingID, role, inputs)
	if err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photos bulk uploaded", zap.String("parking_id", parkingID.String()), zap.Int("count", len(photos)))
	return c.JSON(http.StatusCreated, response.NewOkResponse("parking photos uploaded", response.ParkingPhotosFromEntities(photos)))
}

func (h *ParkingPhotoHandler) ReorderParkingPhotos(c echo.Context) error {
	logging := loggerWithUsecase(h.l, "ReorderParkingPhotos")

	userID, ok := utils.GetUserID(c.Request().Context())
	if !ok {
		return unauthorized(c, logging)
	}

	role, _ := utils.GetUserRole(c.Request().Context())

	var req request.ReorderParkingPhotos
	if err := c.Bind(&req); err != nil {
		return badRequest(c, logging, err, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return validationError(c, logging, err)
	}
	parkingID, _ := uuid.Parse(req.ParkingID)

	photoIDs := make([]uuid.UUID, 0, len(req.PhotoIDs))
	for _, raw := range req.PhotoIDs {
		id, parseErr := uuid.Parse(raw)
		if parseErr != nil {
			return badRequest(c, logging, parseErr, "invalid photo_id: "+raw)
		}
		photoIDs = append(photoIDs, id)
	}

	if err := h.service.ReorderPhotos(c.Request().Context(), userID, parkingID, role, photoIDs); err != nil {
		return handleError(c, err, logging)
	}
	logging.Info("parking photos reordered", zap.String("parking_id", parkingID.String()), zap.Int("count", len(photoIDs)))
	return c.JSON(http.StatusOK, response.NewOkResponse("parking photos reordered", nil))
}
