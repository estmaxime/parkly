package handler

import (
	"context"
	"fmt"
	"io"
	"net/http"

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
